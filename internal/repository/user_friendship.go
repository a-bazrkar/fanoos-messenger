package repository

import (
	"context"

	"github.com/a-bazrkar/love-backend-go/internal/constant"
	"github.com/a-bazrkar/love-backend-go/internal/errs"
	"github.com/a-bazrkar/love-backend-go/internal/model"
	"github.com/a-bazrkar/love-backend-go/internal/packages/database"
)

type UserFriendship struct {
	db *database.DB
}

func NewUserFriendship(db *database.DB) *UserFriendship {
	return &UserFriendship{db: db}
}

func (r *UserFriendship) Create(ctx context.Context, row *model.UserFriendship) (model.UserFriendship, error) {
	return createOne(ctx, r.db, row)
}

func (r *UserFriendship) GetByID(ctx context.Context, id int64) (model.UserFriendship, error) {
	var row model.UserFriendship
	err := r.db.GORM(ctx).Where("id = ?", id).First(&row).Error
	if err != nil {
		return model.UserFriendship{}, notFound(ctx, err, errs.FriendNotFoundKey)
	}
	return row, nil
}

func (r *UserFriendship) GetPair(ctx context.Context, userID, otherID int64) (model.UserFriendship, error) {
	var row model.UserFriendship
	err := r.db.GORM(ctx).
		Where(
			"(requester_id = ? AND addressee_id = ?) OR (requester_id = ? AND addressee_id = ?)",
			userID, otherID, otherID, userID,
		).
		First(&row).Error
	if err != nil {
		return model.UserFriendship{}, notFound(ctx, err, errs.FriendNotFoundKey)
	}
	return row, nil
}

func (r *UserFriendship) ListByUser(ctx context.Context, userID int64) ([]model.UserFriendship, error) {
	var rows []model.UserFriendship
	err := r.db.GORM(ctx).
		Where("requester_id = ? OR addressee_id = ?", userID, userID).
		Order("updated_at DESC, id DESC").
		Find(&rows).Error
	return rows, dbErr(ctx, err)
}

func (r *UserFriendship) Accept(ctx context.Context, requesterID, addresseeID, updatedAt int64) error {
	err := r.db.GORM(ctx).Model(&model.UserFriendship{}).
		Where("requester_id = ? AND addressee_id = ?", requesterID, addresseeID).
		Updates(map[string]any{
			"status":     string(constant.FriendStatusAccepted),
			"updated_at": updatedAt,
		}).Error
	return dbErr(ctx, err)
}

func (r *UserFriendship) DeletePair(ctx context.Context, userID, otherID int64) error {
	err := r.db.GORM(ctx).
		Where(
			"(requester_id = ? AND addressee_id = ?) OR (requester_id = ? AND addressee_id = ?)",
			userID, otherID, otherID, userID,
		).
		Delete(&model.UserFriendship{}).Error
	return dbErr(ctx, err)
}

func (r *UserFriendship) ListMutualFriendIDs(ctx context.Context, userID, otherID int64) ([]int64, error) {
	if userID == otherID {
		return nil, nil
	}
	var ids []int64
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
	`, userID, userID, userID, otherID, otherID, otherID).Pluck("friend_id", &ids).Error
	if err != nil {
		return nil, dbErr(ctx, err)
	}
	return ids, nil
}
