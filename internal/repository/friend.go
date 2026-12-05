package repository

import (
	"context"

	"github.com/a-bazrkar/love-backend-go/internal/constant"
	"github.com/a-bazrkar/love-backend-go/internal/model"
	"github.com/a-bazrkar/love-backend-go/internal/packages/database"
)

type Friendship struct {
	db *database.DB
}

func NewFriendship(db *database.DB) *Friendship {
	return &Friendship{db: db}
}

func (r *Friendship) Create(ctx context.Context, row *model.Friendship) (model.Friendship, error) {
	return createOne(ctx, r.db, row)
}

func (r *Friendship) GetByID(ctx context.Context, id int64) (model.Friendship, error) {
	var row model.Friendship
	err := r.db.GORM(ctx).Where("id = ?", id).First(&row).Error
	if err != nil {
		return model.Friendship{}, dbErr(ctx, err)
	}
	return row, nil
}

func (r *Friendship) GetPair(ctx context.Context, userID, otherID int64) (model.Friendship, error) {
	var row model.Friendship
	err := r.db.GORM(ctx).
		Where(
			"(requester_id = ? AND addressee_id = ?) OR (requester_id = ? AND addressee_id = ?)",
			userID, otherID, otherID, userID,
		).
		First(&row).Error
	if err != nil {
		return model.Friendship{}, dbErr(ctx, err)
	}
	return row, nil
}

func (r *Friendship) ListByUser(ctx context.Context, userID int64) ([]model.Friendship, error) {
	var rows []model.Friendship
	err := r.db.GORM(ctx).
		Where("requester_id = ? OR addressee_id = ?", userID, userID).
		Order("updated_at DESC, id DESC").
		Find(&rows).Error
	return rows, dbErr(ctx, err)
}

func (r *Friendship) Accept(ctx context.Context, requesterID, addresseeID, updatedAt int64) error {
	err := r.db.GORM(ctx).Model(&model.Friendship{}).
		Where("requester_id = ? AND addressee_id = ?", requesterID, addresseeID).
		Updates(map[string]any{
			"status":     string(constant.FriendStatusAccepted),
			"updated_at": updatedAt,
		}).Error
	return dbErr(ctx, err)
}

func (r *Friendship) DeletePair(ctx context.Context, userID, otherID int64) error {
	err := r.db.GORM(ctx).
		Where(
			"(requester_id = ? AND addressee_id = ?) OR (requester_id = ? AND addressee_id = ?)",
			userID, otherID, otherID, userID,
		).
		Delete(&model.Friendship{}).Error
	return dbErr(ctx, err)
}

func (r *Friendship) ListMutualFriendIDs(ctx context.Context, userID, otherID int64) ([]int64, error) {
	if userID == otherID {
		return nil, nil
	}
	var ids []int64
	err := r.db.GORM(ctx).Raw(`
		SELECT a.friend_id
		FROM (
			SELECT CASE WHEN requester_id = ? THEN addressee_id ELSE requester_id END AS friend_id
			FROM friendships
			WHERE status = 'accepted' AND (requester_id = ? OR addressee_id = ?)
		) AS a
		INNER JOIN (
			SELECT CASE WHEN requester_id = ? THEN addressee_id ELSE requester_id END AS friend_id
			FROM friendships
			WHERE status = 'accepted' AND (requester_id = ? OR addressee_id = ?)
		) AS b ON b.friend_id = a.friend_id
		ORDER BY a.friend_id
	`, userID, userID, userID, otherID, otherID, otherID).Pluck("friend_id", &ids).Error
	if err != nil {
		return nil, dbErr(ctx, err)
	}
	return ids, nil
}
