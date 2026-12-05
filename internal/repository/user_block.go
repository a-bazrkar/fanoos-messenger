package repository

import (
	"context"

	"github.com/a-bazrkar/love-backend-go/internal/errs"
	"github.com/a-bazrkar/love-backend-go/internal/model"
	"github.com/a-bazrkar/love-backend-go/internal/packages/database"
)

type UserBlock struct {
	db *database.DB
}

func NewUserBlock(db *database.DB) *UserBlock {
	return &UserBlock{db: db}
}

func (r *UserBlock) Create(ctx context.Context, row *model.UserBlock) (model.UserBlock, error) {
	return createOne(ctx, r.db, row)
}

func (r *UserBlock) Get(ctx context.Context, blockerID, blockedID int64) (model.UserBlock, error) {
	var row model.UserBlock
	err := r.db.GORM(ctx).
		Where("blocker_id = ? AND blocked_id = ?", blockerID, blockedID).
		First(&row).Error
	if err != nil {
		return model.UserBlock{}, notFound(ctx, err, errs.BlockNotFoundKey)
	}
	return row, nil
}

func (r *UserBlock) ListByBlocker(ctx context.Context, blockerID int64) ([]model.UserBlock, error) {
	var rows []model.UserBlock
	err := r.db.GORM(ctx).Where("blocker_id = ?", blockerID).Order("blocked_at DESC").Find(&rows).Error
	return rows, dbErr(ctx, err)
}

func (r *UserBlock) ListByBlocked(ctx context.Context, blockedID int64) ([]model.UserBlock, error) {
	var rows []model.UserBlock
	err := r.db.GORM(ctx).Where("blocked_id = ?", blockedID).Find(&rows).Error
	return rows, dbErr(ctx, err)
}

func (r *UserBlock) ListBetween(ctx context.Context, userID, otherID int64) ([]model.UserBlock, error) {
	var rows []model.UserBlock
	err := r.db.GORM(ctx).
		Where(
			"(blocker_id = ? AND blocked_id = ?) OR (blocker_id = ? AND blocked_id = ?)",
			userID, otherID, otherID, userID,
		).
		Find(&rows).Error
	return rows, dbErr(ctx, err)
}

func (r *UserBlock) Delete(ctx context.Context, blockerID, blockedID int64) error {
	err := r.db.GORM(ctx).
		Where("blocker_id = ? AND blocked_id = ?", blockerID, blockedID).
		Delete(&model.UserBlock{}).Error
	return dbErr(ctx, err)
}

func (r *UserBlock) DeleteAllByUser(ctx context.Context, userID int64) error {
	err := r.db.GORM(ctx).
		Where("blocker_id = ? OR blocked_id = ?", userID, userID).
		Delete(&model.UserBlock{}).Error
	return dbErr(ctx, err)
}
