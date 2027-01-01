package repository

import (
	"context"
	"errors"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/id"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/timer"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/errs"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/constant"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/model"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/database"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/errcore"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/repository/dbutil"
	"gorm.io/gorm"
)

// UserFriendship persists friendship rows.
type UserFriendship struct {
	db *database.DB
}

// NewUserFriendship constructs a UserFriendship repository.
func NewUserFriendship(db *database.DB) *UserFriendship {
	return &UserFriendship{db: db}
}

// Create inserts a friendship and returns the stored row.
func (r *UserFriendship) Create(ctx context.Context, row *model.UserFriendship) (model.UserFriendship, error) {
	return dbutil.CreateOne(ctx, r.db, row)
}

// GetByID loads a friendship by primary key.
func (r *UserFriendship) GetByID(ctx context.Context, id id.Friendship) (model.UserFriendship, error) {
	var friendship model.UserFriendship
	err := r.db.GORM(ctx).Where("id = ?", id).First(&friendship).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return model.UserFriendship{}, errcore.New(ctx, errs.FriendNotFoundKey)
		}
		return model.UserFriendship{}, dbutil.ClassifyError(ctx, err)
	}

	return friendship, nil
}

// GetPair loads a friendship in either requester/addressee direction.
func (r *UserFriendship) GetPair(ctx context.Context, userID, otherID id.User) (model.UserFriendship, error) {
	var friendship model.UserFriendship
	err := r.db.GORM(ctx).
		Where(
			"(requester_id = ? AND addressee_id = ?) OR (requester_id = ? AND addressee_id = ?)",
			userID, otherID, otherID, userID,
		).
		First(&friendship).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return model.UserFriendship{}, errcore.New(ctx, errs.FriendNotFoundKey)
		}
		return model.UserFriendship{}, dbutil.ClassifyError(ctx, err)
	}

	return friendship, nil
}

// ListByUser lists friendships involving a user, newest first.
func (r *UserFriendship) ListByUser(ctx context.Context, userID id.User) ([]model.UserFriendship, error) {
	var friendships []model.UserFriendship
	err := r.db.GORM(ctx).
		Where("requester_id = ? OR addressee_id = ?", userID, userID).
		Order("updated_at DESC, id DESC").
		Find(&friendships).Error
	if err != nil {
		return nil, dbutil.ClassifyError(ctx, err)
	}

	return friendships, nil
}

// Accept marks a pending directed request as accepted. It returns the not-found error when no pending row matched.
func (r *UserFriendship) Accept(ctx context.Context, requesterID, addresseeID id.User, at timer.Millis) error {
	res := r.db.GORM(ctx).Model(&model.UserFriendship{}).
		Where("requester_id = ? AND addressee_id = ? AND status = ?", requesterID, addresseeID, constant.FriendshipStatusPending).
		Updates(map[string]any{
			"status":     constant.FriendshipStatusAccepted,
			"updated_at": at,
		})
	if res.Error != nil {
		return dbutil.ClassifyError(ctx, res.Error)
	}
	if res.RowsAffected == 0 {
		return errcore.New(ctx, errs.FriendNotFoundKey)
	}
	return nil
}

// DeletePair hard-deletes the friendship row in either direction between two users.
func (r *UserFriendship) DeletePair(ctx context.Context, userID, otherID id.User) error {
	err := r.db.GORM(ctx).
		Where(
			"(requester_id = ? AND addressee_id = ?) OR (requester_id = ? AND addressee_id = ?)",
			userID, otherID, otherID, userID,
		).
		Delete(&model.UserFriendship{}).Error
	if err != nil {
		return dbutil.ClassifyError(ctx, err)
	}

	return nil
}

// ListAcceptedFriendIDs returns all accepted friend user ids for userID.
func (r *UserFriendship) ListAcceptedFriendIDs(ctx context.Context, userID id.User) ([]id.User, error) {
	var friendIDs []id.User
	err := r.db.GORM(ctx).Raw(`
		SELECT addressee_id AS id FROM user_friendships WHERE status = ? AND requester_id = ?
		UNION
		SELECT requester_id AS id FROM user_friendships WHERE status = ? AND addressee_id = ?
	`, constant.FriendshipStatusAccepted, userID, constant.FriendshipStatusAccepted, userID).Pluck("id", &friendIDs).Error
	if err != nil {
		return nil, dbutil.ClassifyError(ctx, err)
	}
	return friendIDs, nil
}

// ListMutualFriendIDs intersects accepted friend sets for two users.
func (r *UserFriendship) ListMutualFriendIDs(ctx context.Context, userID, otherID id.User) ([]id.User, error) {
	var friendIDs []id.User
	err := r.db.GORM(ctx).Raw(`
		SELECT a.friend_id
		FROM (
			SELECT CASE WHEN requester_id = ? THEN addressee_id ELSE requester_id END AS friend_id
			FROM user_friendships
			WHERE status = 'accepted' AND (requester_id = ? OR addressee_id = ?)
		) AS a
		INNER JOIN (
			SELECT CASE WHEN requester_id = ? THEN addressee_id ELSE requester_id END AS friend_id
			FROM user_friendships
			WHERE status = 'accepted' AND (requester_id = ? OR addressee_id = ?)
		) AS b ON b.friend_id = a.friend_id
		ORDER BY a.friend_id
	`, userID, userID, userID, otherID, otherID, otherID).Pluck("friend_id", &friendIDs).Error
	if err != nil {
		return nil, dbutil.ClassifyError(ctx, err)
	}

	return friendIDs, nil
}
