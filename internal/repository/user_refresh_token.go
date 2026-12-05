package repository

import (
	"context"

	"github.com/a-bazrkar/love-backend-go/internal/model"
	"github.com/a-bazrkar/love-backend-go/internal/packages/database"
)

type UserRefreshToken struct {
	db *database.DB
}

func NewUserRefreshToken(db *database.DB) *UserRefreshToken {
	return &UserRefreshToken{db: db}
}

func (r *UserRefreshToken) Create(ctx context.Context, row *model.UserRefreshToken) (model.UserRefreshToken, error) {
	return createOne(ctx, r.db, row)
}

func (r *UserRefreshToken) GetByHash(ctx context.Context, tokenHash string) (model.UserRefreshToken, error) {
	var row model.UserRefreshToken
	err := r.db.GORM(ctx).Where("token_hash = ?", tokenHash).First(&row).Error
	if err != nil {
		return model.UserRefreshToken{}, dbErr(ctx, err)
	}
	return row, nil
}

func (r *UserRefreshToken) GetByID(ctx context.Context, id int64) (model.UserRefreshToken, error) {
	var row model.UserRefreshToken
	err := r.db.GORM(ctx).Where("id = ?", id).First(&row).Error
	if err != nil {
		return model.UserRefreshToken{}, dbErr(ctx, err)
	}
	return row, nil
}

func (r *UserRefreshToken) ListByUser(ctx context.Context, userID int64) ([]model.UserRefreshToken, error) {
	var rows []model.UserRefreshToken
	err := r.db.GORM(ctx).Where("user_id = ?", userID).Order("id DESC").Find(&rows).Error
	return rows, dbErr(ctx, err)
}

func (r *UserRefreshToken) Revoke(ctx context.Context, id, revokedAt int64) error {
	err := r.db.GORM(ctx).Model(&model.UserRefreshToken{}).Where("id = ?", id).Update("revoked_at", revokedAt).Error
	return dbErr(ctx, err)
}

func (r *UserRefreshToken) RevokeAllByUser(ctx context.Context, userID, revokedAt int64) error {
	err := r.db.GORM(ctx).Model(&model.UserRefreshToken{}).
		Where("user_id = ? AND revoked_at IS NULL", userID).
		Update("revoked_at", revokedAt).Error
	return dbErr(ctx, err)
}

func (r *UserRefreshToken) UpdateExpiresAt(ctx context.Context, id, expiresAt int64) error {
	err := r.db.GORM(ctx).Model(&model.UserRefreshToken{}).Where("id = ?", id).Update("expires_at", expiresAt).Error
	return dbErr(ctx, err)
}

func (r *UserRefreshToken) DeleteExpired(ctx context.Context, now int64) error {
	err := r.db.GORM(ctx).Where("expires_at <= ?", now).Delete(&model.UserRefreshToken{}).Error
	return dbErr(ctx, err)
}

func (r *UserRefreshToken) ListExpired(ctx context.Context, now int64, limit int) ([]model.UserRefreshToken, error) {
	var rows []model.UserRefreshToken
	err := r.db.GORM(ctx).
		Where("expires_at <= ?", now).
		Order("expires_at, id").
		Limit(limit).
		Find(&rows).Error
	return rows, dbErr(ctx, err)
}

func (r *UserRefreshToken) ListUnrevoked(ctx context.Context, limit int) ([]model.UserRefreshToken, error) {
	var rows []model.UserRefreshToken
	err := r.db.GORM(ctx).
		Where("revoked_at IS NULL").
		Order("expires_at, id").
		Limit(limit).
		Find(&rows).Error
	return rows, dbErr(ctx, err)
}

func (r *UserRefreshToken) ListActive(ctx context.Context, now int64, limit int) ([]model.UserRefreshToken, error) {
	var rows []model.UserRefreshToken
	err := r.db.GORM(ctx).
		Where("revoked_at IS NULL AND expires_at > ?", now).
		Order("expires_at, id").
		Limit(limit).
		Find(&rows).Error
	return rows, dbErr(ctx, err)
}
