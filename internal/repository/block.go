package repository

import (
	"context"

	"github.com/a-bazrkar/love-backend-go/internal/model"
	"github.com/a-bazrkar/love-backend-go/internal/packages/database"
)

type Block struct {
	db *database.DB
}

func NewBlock(db *database.DB) *Block {
	return &Block{db: db}
}

func (r *Block) Create(ctx context.Context, row *model.Block) (model.Block, error) {
	return createOne(ctx, r.db, row)
}

func (r *Block) Get(ctx context.Context, blockerID, blockedID int64) (model.Block, error) {
	var row model.Block
	err := r.db.GORM(ctx).
		Where("blocker_id = ? AND blocked_id = ?", blockerID, blockedID).
		First(&row).Error
	if err != nil {
		return model.Block{}, dbErr(ctx, err)
	}
	return row, nil
}

func (r *Block) ListByBlocker(ctx context.Context, blockerID int64) ([]model.Block, error) {
	var rows []model.Block
	err := r.db.GORM(ctx).Where("blocker_id = ?", blockerID).Order("blocked_at DESC").Find(&rows).Error
	return rows, dbErr(ctx, err)
}

func (r *Block) ListByBlocked(ctx context.Context, blockedID int64) ([]model.Block, error) {
	var rows []model.Block
	err := r.db.GORM(ctx).Where("blocked_id = ?", blockedID).Find(&rows).Error
	return rows, dbErr(ctx, err)
}

func (r *Block) ListBetween(ctx context.Context, userID, otherID int64) ([]model.Block, error) {
	var rows []model.Block
	err := r.db.GORM(ctx).
		Where(
			"(blocker_id = ? AND blocked_id = ?) OR (blocker_id = ? AND blocked_id = ?)",
			userID, otherID, otherID, userID,
		).
		Find(&rows).Error
	return rows, dbErr(ctx, err)
}

func (r *Block) Delete(ctx context.Context, blockerID, blockedID int64) error {
	err := r.db.GORM(ctx).
		Where("blocker_id = ? AND blocked_id = ?", blockerID, blockedID).
		Delete(&model.Block{}).Error
	return dbErr(ctx, err)
}

func (r *Block) DeleteAllByUser(ctx context.Context, userID int64) error {
	err := r.db.GORM(ctx).
		Where("blocker_id = ? OR blocked_id = ?", userID, userID).
		Delete(&model.Block{}).Error
	return dbErr(ctx, err)
}
