package repository

import (
	"context"

	"github.com/a-bazrkar/love-backend-go/internal/constant"
	"github.com/a-bazrkar/love-backend-go/internal/model"
	"github.com/a-bazrkar/love-backend-go/internal/packages/database"
	"gorm.io/gorm/clause"
)

type Friendship struct {
	db *database.DB
}

func NewFriendship(db *database.DB) *Friendship {
	return &Friendship{db: db}
}

func (r *Friendship) Create(ctx context.Context, row *model.Friendship) error {
	return r.db.GORM(ctx).Omit(clause.Associations).Create(row).Error
}

func (r *Friendship) GetByID(ctx context.Context, id int64) (model.Friendship, error) {
	var row model.Friendship
	err := r.db.GORM(ctx).Where("id = ?", id).First(&row).Error
	return row, err
}

func (r *Friendship) Get(ctx context.Context, requesterID, addresseeID int64) (model.Friendship, error) {
	var row model.Friendship
	err := r.db.GORM(ctx).
		Where("requester_id = ? AND addressee_id = ?", requesterID, addresseeID).
		First(&row).Error
	return row, err
}

func (r *Friendship) GetPair(ctx context.Context, userID, otherID int64) (model.Friendship, error) {
	var row model.Friendship
	err := r.db.GORM(ctx).
		Where(
			"(requester_id = ? AND addressee_id = ?) OR (requester_id = ? AND addressee_id = ?)",
			userID, otherID, otherID, userID,
		).
		First(&row).Error
	return row, err
}

func (r *Friendship) ListByRequester(ctx context.Context, requesterID int64) ([]model.Friendship, error) {
	var rows []model.Friendship
	err := r.db.GORM(ctx).Where("requester_id = ?", requesterID).Find(&rows).Error
	return rows, err
}

func (r *Friendship) ListByAddressee(ctx context.Context, addresseeID int64) ([]model.Friendship, error) {
	var rows []model.Friendship
	err := r.db.GORM(ctx).Where("addressee_id = ?", addresseeID).Find(&rows).Error
	return rows, err
}

func (r *Friendship) Accept(ctx context.Context, requesterID, addresseeID, updatedAt int64) error {
	return r.db.GORM(ctx).Model(&model.Friendship{}).
		Where("requester_id = ? AND addressee_id = ?", requesterID, addresseeID).
		Updates(map[string]any{
			"status":     string(constant.FriendStatusAccepted),
			"updated_at": updatedAt,
		}).Error
}

func (r *Friendship) Delete(ctx context.Context, requesterID, addresseeID int64) error {
	return r.db.GORM(ctx).
		Where("requester_id = ? AND addressee_id = ?", requesterID, addresseeID).
		Delete(&model.Friendship{}).Error
}
