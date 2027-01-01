package repository

import (
	"context"
	"errors"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/id"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/errs"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/model"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/database"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/errcore"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/repository/dbutil"
	"gorm.io/gorm"
)

// UserBlock persists user block rows.
type UserBlock struct {
	db *database.DB
}

// NewUserBlock constructs a UserBlock repository.
func NewUserBlock(db *database.DB) *UserBlock {
	return &UserBlock{db: db}
}

// Create inserts a block and returns the stored row.
func (r *UserBlock) Create(ctx context.Context, row *model.UserBlock) (model.UserBlock, error) {
	return dbutil.CreateOne(ctx, r.db, row)
}

// Get loads a block for a blocker/blocked pair.
func (r *UserBlock) Get(ctx context.Context, blockerID, blockedID id.User) (model.UserBlock, error) {
	var block model.UserBlock
	err := r.db.GORM(ctx).
		Where("blocker_id = ? AND blocked_id = ?", blockerID, blockedID).
		First(&block).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return model.UserBlock{}, errcore.New(ctx, errs.BlockNotFoundKey)
		}
		return model.UserBlock{}, dbutil.ClassifyError(ctx, err)
	}

	return block, nil
}

// ListByBlocker lists blocks created by a user, newest first.
func (r *UserBlock) ListByBlocker(ctx context.Context, blockerID id.User) ([]model.UserBlock, error) {
	var blocks []model.UserBlock
	err := r.db.GORM(ctx).Where("blocker_id = ?", blockerID).Order("blocked_at DESC").Find(&blocks).Error
	if err != nil {
		return nil, dbutil.ClassifyError(ctx, err)
	}

	return blocks, nil
}

// ListByBlocked lists blocks targeting a user.
func (r *UserBlock) ListByBlocked(ctx context.Context, blockedID id.User) ([]model.UserBlock, error) {
	var blocks []model.UserBlock
	err := r.db.GORM(ctx).Where("blocked_id = ?", blockedID).Find(&blocks).Error
	if err != nil {
		return nil, dbutil.ClassifyError(ctx, err)
	}

	return blocks, nil
}

// ListBetween lists blocks in either direction between two users.
func (r *UserBlock) ListBetween(ctx context.Context, userID, otherID id.User) ([]model.UserBlock, error) {
	var blocks []model.UserBlock
	err := r.db.GORM(ctx).
		Where(
			"(blocker_id = ? AND blocked_id = ?) OR (blocker_id = ? AND blocked_id = ?)",
			userID, otherID, otherID, userID,
		).
		Find(&blocks).Error
	if err != nil {
		return nil, dbutil.ClassifyError(ctx, err)
	}

	return blocks, nil
}

// ListBlockedUserIDs lists every user id blocked in either direction with userID.
func (r *UserBlock) ListBlockedUserIDs(ctx context.Context, userID id.User) ([]id.User, error) {
	var userIDs []id.User
	err := r.db.GORM(ctx).Raw(`
		SELECT blocked_id AS id FROM user_blocks WHERE blocker_id = ?
		UNION
		SELECT blocker_id AS id FROM user_blocks WHERE blocked_id = ?
	`, userID, userID).Pluck("id", &userIDs).Error
	if err != nil {
		return nil, dbutil.ClassifyError(ctx, err)
	}

	return userIDs, nil
}

// Delete hard-deletes a block for a blocker/blocked pair.
func (r *UserBlock) Delete(ctx context.Context, blockerID, blockedID id.User) error {
	err := r.db.GORM(ctx).
		Where("blocker_id = ? AND blocked_id = ?", blockerID, blockedID).
		Delete(&model.UserBlock{}).Error
	if err != nil {
		return dbutil.ClassifyError(ctx, err)
	}

	return nil
}

// DeleteAllByUser hard-deletes every block involving a user as either side.
func (r *UserBlock) DeleteAllByUser(ctx context.Context, userID id.User) error {
	err := r.db.GORM(ctx).
		Where("blocker_id = ? OR blocked_id = ?", userID, userID).
		Delete(&model.UserBlock{}).Error
	if err != nil {
		return dbutil.ClassifyError(ctx, err)
	}

	return nil
}
