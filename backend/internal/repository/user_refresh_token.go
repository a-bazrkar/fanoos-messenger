package repository

import (
	"context"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/id"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/timer"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/model"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/database"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/repository/dbutil"
)

// UserRefreshToken persists refresh token rows.
type UserRefreshToken struct {
	db *database.DB
}

// NewUserRefreshToken constructs a UserRefreshToken repository.
func NewUserRefreshToken(db *database.DB) *UserRefreshToken {
	return &UserRefreshToken{db: db}
}

// Create inserts a refresh token and returns the stored row.
func (r *UserRefreshToken) Create(ctx context.Context, row *model.UserRefreshToken) (model.UserRefreshToken, error) {
	return dbutil.CreateOne(ctx, r.db, row)
}

// GetByHash loads a refresh token by hash.
func (r *UserRefreshToken) GetByHash(ctx context.Context, tokenHash string) (model.UserRefreshToken, error) {
	var token model.UserRefreshToken
	err := r.db.GORM(ctx).Where("token_hash = ?", tokenHash).First(&token).Error
	if err != nil {
		return model.UserRefreshToken{}, dbutil.ClassifyError(ctx, err)
	}

	return token, nil
}

// ListActiveByUser lists unrevoked, not-yet-expired tokens for a user, newest first.
func (r *UserRefreshToken) ListActiveByUser(ctx context.Context, userID id.User, now timer.Millis) ([]model.UserRefreshToken, error) {
	var tokens []model.UserRefreshToken
	err := r.db.GORM(ctx).
		Preload("Device").
		Where("user_id = ? AND revoked_at IS NULL AND expires_at > ?", userID, now).
		Order("id DESC").
		Find(&tokens).Error
	if err != nil {
		return nil, dbutil.ClassifyError(ctx, err)
	}
	return tokens, nil
}

// CountActiveByUser counts unrevoked, not-yet-expired tokens for a user.
func (r *UserRefreshToken) CountActiveByUser(ctx context.Context, userID id.User, now timer.Millis) (int64, error) {
	var count int64
	err := r.db.GORM(ctx).Model(&model.UserRefreshToken{}).
		Where("user_id = ? AND revoked_at IS NULL AND expires_at > ?", userID, now).
		Count(&count).Error
	if err != nil {
		return 0, dbutil.ClassifyError(ctx, err)
	}
	return count, nil
}

// OldestActiveByUser loads the oldest unrevoked, not-yet-expired token for a user.
func (r *UserRefreshToken) OldestActiveByUser(ctx context.Context, userID id.User, now timer.Millis) (model.UserRefreshToken, error) {
	var token model.UserRefreshToken
	err := r.db.GORM(ctx).
		Where("user_id = ? AND revoked_at IS NULL AND expires_at > ?", userID, now).
		Order("id ASC").
		First(&token).Error
	if err != nil {
		return model.UserRefreshToken{}, dbutil.ClassifyError(ctx, err)
	}
	return token, nil
}

// RevokeOthersByUser revokes every still-active token for a user except keepID.
func (r *UserRefreshToken) RevokeOthersByUser(ctx context.Context, userID id.User, keepID id.RefreshToken, revokedAt timer.Millis) error {
	err := r.db.GORM(ctx).Model(&model.UserRefreshToken{}).
		Where("user_id = ? AND id <> ? AND revoked_at IS NULL", userID, keepID).
		Update("revoked_at", revokedAt).Error
	if err != nil {
		return dbutil.ClassifyError(ctx, err)
	}
	return nil
}

// GetByID loads a refresh token by primary key.
func (r *UserRefreshToken) GetByID(ctx context.Context, id id.RefreshToken) (model.UserRefreshToken, error) {
	var token model.UserRefreshToken
	err := r.db.GORM(ctx).Where("id = ?", id).First(&token).Error
	if err != nil {
		return model.UserRefreshToken{}, dbutil.ClassifyError(ctx, err)
	}

	return token, nil
}

// ListByUser lists refresh tokens for a user, newest first.
func (r *UserRefreshToken) ListByUser(ctx context.Context, userID id.User) ([]model.UserRefreshToken, error) {
	var tokens []model.UserRefreshToken
	err := r.db.GORM(ctx).Where("user_id = ?", userID).Order("id DESC").Find(&tokens).Error
	if err != nil {
		return nil, dbutil.ClassifyError(ctx, err)
	}

	return tokens, nil
}

// Revoke sets revoked_at and returns the reloaded token.
func (r *UserRefreshToken) Revoke(ctx context.Context, id id.RefreshToken, revokedAt timer.Millis) (model.UserRefreshToken, error) {
	err := r.db.GORM(ctx).Model(&model.UserRefreshToken{}).Where("id = ?", id).Update("revoked_at", revokedAt).Error
	if err != nil {
		return model.UserRefreshToken{}, dbutil.ClassifyError(ctx, err)
	}
	return r.GetByID(ctx, id)
}

// RevokeByDevice revokes every still-active token for a device.
func (r *UserRefreshToken) RevokeByDevice(ctx context.Context, deviceID id.Device, revokedAt timer.Millis) error {
	err := r.db.GORM(ctx).Model(&model.UserRefreshToken{}).
		Where("device_id = ? AND revoked_at IS NULL", deviceID).
		Update("revoked_at", revokedAt).Error
	if err != nil {
		return dbutil.ClassifyError(ctx, err)
	}
	return nil
}

// RevokeAllByUser revokes every still-active token for a user.
func (r *UserRefreshToken) RevokeAllByUser(ctx context.Context, userID id.User, revokedAt timer.Millis) error {
	err := r.db.GORM(ctx).Model(&model.UserRefreshToken{}).
		Where("user_id = ? AND revoked_at IS NULL", userID).
		Update("revoked_at", revokedAt).Error
	if err != nil {
		return dbutil.ClassifyError(ctx, err)
	}

	return nil
}

// UpdateExpiresAt updates expires_at and returns the reloaded token.
func (r *UserRefreshToken) UpdateExpiresAt(ctx context.Context, id id.RefreshToken, expiresAt timer.Millis) (model.UserRefreshToken, error) {
	err := r.db.GORM(ctx).Model(&model.UserRefreshToken{}).Where("id = ?", id).Update("expires_at", expiresAt).Error
	if err != nil {
		return model.UserRefreshToken{}, dbutil.ClassifyError(ctx, err)
	}
	return r.GetByID(ctx, id)
}

// DeleteExpired hard-deletes tokens whose expires_at is at or before now.
func (r *UserRefreshToken) DeleteExpired(ctx context.Context, now timer.Millis) error {
	err := r.db.GORM(ctx).Where("expires_at <= ?", now).Delete(&model.UserRefreshToken{}).Error
	if err != nil {
		return dbutil.ClassifyError(ctx, err)
	}

	return nil
}

// ListExpired lists expired tokens for cleanup, oldest first.
func (r *UserRefreshToken) ListExpired(ctx context.Context, now timer.Millis, limit int) ([]model.UserRefreshToken, error) {
	var tokens []model.UserRefreshToken
	err := r.db.GORM(ctx).
		Where("expires_at <= ?", now).
		Order("expires_at, id").
		Limit(limit).
		Find(&tokens).Error
	if err != nil {
		return nil, dbutil.ClassifyError(ctx, err)
	}

	return tokens, nil
}

// ListUnrevoked lists unrevoked tokens ordered by expiry.
func (r *UserRefreshToken) ListUnrevoked(ctx context.Context, limit int) ([]model.UserRefreshToken, error) {
	var tokens []model.UserRefreshToken
	err := r.db.GORM(ctx).
		Where("revoked_at IS NULL").
		Order("expires_at, id").
		Limit(limit).
		Find(&tokens).Error
	if err != nil {
		return nil, dbutil.ClassifyError(ctx, err)
	}

	return tokens, nil
}

// ListActive lists unrevoked, not-yet-expired tokens ordered by expiry.
func (r *UserRefreshToken) ListActive(ctx context.Context, now timer.Millis, limit int) ([]model.UserRefreshToken, error) {
	var tokens []model.UserRefreshToken
	err := r.db.GORM(ctx).
		Where("revoked_at IS NULL AND expires_at > ?", now).
		Order("expires_at, id").
		Limit(limit).
		Find(&tokens).Error
	if err != nil {
		return nil, dbutil.ClassifyError(ctx, err)
	}

	return tokens, nil
}
