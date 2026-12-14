package repository

import (
	"context"
	"errors"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/ids"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/timer"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/constant"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/errs"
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
func (r *UserFriendship) GetByID(ctx context.Context, id ids.Friendship) (model.UserFriendship, error) {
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
func (r *UserFriendship) GetPair(ctx context.Context, userID, otherID ids.User) (model.UserFriendship, error) {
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
func (r *UserFriendship) ListByUser(ctx context.Context, userID ids.User) ([]model.UserFriendship, error) {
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

// Accept marks a directed request as accepted and returns the reloaded friendship.
func (r *UserFriendship) Accept(ctx context.Context, requesterID, addresseeID ids.User, updatedAt timer.Millis) (model.UserFriendship, error) {
	err := r.db.GORM(ctx).Model(&model.UserFriendship{}).
		Where("requester_id = ? AND addressee_id = ?", requesterID, addresseeID).
		Updates(map[string]any{
			"status":     string(constant.FriendStatusAccepted),
			"updated_at": updatedAt,
		}).Error
	if err != nil {
		return model.UserFriendship{}, dbutil.ClassifyError(ctx, err)
	}
	return r.GetPair(ctx, requesterID, addresseeID)
}

// DeletePair hard-deletes the friendship row in either direction between two users.
func (r *UserFriendship) DeletePair(ctx context.Context, userID, otherID ids.User) error {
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

// ListMutualFriendIDs intersects accepted friend sets for two users.
func (r *UserFriendship) ListMutualFriendIDs(ctx context.Context, userID, otherID ids.User) ([]ids.User, error) {
	var friendIDs []ids.User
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
