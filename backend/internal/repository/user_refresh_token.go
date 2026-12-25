package repository

import (
	"context"
	"errors"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/id"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/timer"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/errs"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/model"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/database"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/errcore"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/repository/dbutil"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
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

// GetByHash loads a usable refresh token by hash.
func (r *UserRefreshToken) GetByHash(ctx context.Context, tokenHash string, now timer.Millis) (model.UserRefreshToken, error) {
	var token model.UserRefreshToken
	err := r.db.GORM(ctx).
		Where("token_hash = ? AND revoked_at IS NULL AND expires_at > ?", tokenHash, now).
		First(&token).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return model.UserRefreshToken{}, errcore.New(ctx, errs.RefreshTokenNotFoundKey)
		}
		return model.UserRefreshToken{}, dbutil.ClassifyError(ctx, err)
	}

	return token, nil
}

// GetByHashWithRevoked loads a refresh token by hash, including a revoked or expired row.
func (r *UserRefreshToken) GetByHashWithRevoked(ctx context.Context, tokenHash string) (model.UserRefreshToken, error) {
	var token model.UserRefreshToken
	err := r.db.GORM(ctx).Where("token_hash = ?", tokenHash).First(&token).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return model.UserRefreshToken{}, errcore.New(ctx, errs.RefreshTokenNotFoundKey)
		}
		return model.UserRefreshToken{}, dbutil.ClassifyError(ctx, err)
	}

	return token, nil
}

// GetByPreviousHash loads a refresh token by previous hash, including a revoked or expired row.
func (r *UserRefreshToken) GetByPreviousHash(ctx context.Context, previousHash string) (model.UserRefreshToken, error) {
	var token model.UserRefreshToken
	err := r.db.GORM(ctx).Where("previous_token_hash = ?", previousHash).First(&token).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return model.UserRefreshToken{}, errcore.New(ctx, errs.RefreshTokenNotFoundKey)
		}
		return model.UserRefreshToken{}, dbutil.ClassifyError(ctx, err)
	}

	return token, nil
}

// GetActiveByDevice loads the newest unrevoked, not-yet-expired token for a device.
func (r *UserRefreshToken) GetActiveByDevice(ctx context.Context, deviceID id.Device, now timer.Millis) (model.UserRefreshToken, error) {
	var token model.UserRefreshToken
	err := r.db.GORM(ctx).
		Where("device_id = ? AND revoked_at IS NULL AND expires_at > ?", deviceID, now).
		Order("id DESC").
		First(&token).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return model.UserRefreshToken{}, errcore.New(ctx, errs.RefreshTokenNotFoundKey)
		}
		return model.UserRefreshToken{}, dbutil.ClassifyError(ctx, err)
	}

	return token, nil
}

// ListActiveByDevice lists unrevoked, not-yet-expired tokens for a device, newest first.
func (r *UserRefreshToken) ListActiveByDevice(ctx context.Context, deviceID id.Device, now timer.Millis) ([]model.UserRefreshToken, error) {
	var tokens []model.UserRefreshToken
	err := r.db.GORM(ctx).
		Where("device_id = ? AND revoked_at IS NULL AND expires_at > ?", deviceID, now).
		Order("id DESC").
		Find(&tokens).Error
	if err != nil {
		return nil, dbutil.ClassifyError(ctx, err)
	}

	return tokens, nil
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

// CountActiveDevicesByUser counts distinct devices that still have an unrevoked, not-yet-expired token.
func (r *UserRefreshToken) CountActiveDevicesByUser(ctx context.Context, userID id.User, now timer.Millis) (int64, error) {
	var count int64
	err := r.db.GORM(ctx).Model(&model.UserRefreshToken{}).
		Where("user_id = ? AND revoked_at IS NULL AND expires_at > ?", userID, now).
		Distinct("device_id").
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
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return model.UserRefreshToken{}, errcore.New(ctx, errs.RefreshTokenNotFoundKey)
		}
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

// GetByID loads a usable refresh token by primary key.
func (r *UserRefreshToken) GetByID(ctx context.Context, id id.RefreshToken, now timer.Millis) (model.UserRefreshToken, error) {
	var token model.UserRefreshToken
	err := r.db.GORM(ctx).
		Where("id = ? AND revoked_at IS NULL AND expires_at > ?", id, now).
		First(&token).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return model.UserRefreshToken{}, errcore.New(ctx, errs.RefreshTokenNotFoundKey)
		}
		return model.UserRefreshToken{}, dbutil.ClassifyError(ctx, err)
	}

	return token, nil
}

// GetByIDWithRevoked loads a refresh token by primary key, including a revoked or expired row.
func (r *UserRefreshToken) GetByIDWithRevoked(ctx context.Context, id id.RefreshToken) (model.UserRefreshToken, error) {
	var token model.UserRefreshToken
	err := r.db.GORM(ctx).Where("id = ?", id).First(&token).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return model.UserRefreshToken{}, errcore.New(ctx, errs.RefreshTokenNotFoundKey)
		}
		return model.UserRefreshToken{}, dbutil.ClassifyError(ctx, err)
	}

	return token, nil
}

// ListByUser lists usable refresh tokens for a user, newest first.
func (r *UserRefreshToken) ListByUser(ctx context.Context, userID id.User, now timer.Millis) ([]model.UserRefreshToken, error) {
	var tokens []model.UserRefreshToken
	err := r.db.GORM(ctx).
		Where("user_id = ? AND revoked_at IS NULL AND expires_at > ?", userID, now).
		Order("id DESC").
		Find(&tokens).Error
	if err != nil {
		return nil, dbutil.ClassifyError(ctx, err)
	}

	return tokens, nil
}

// Revoke marks a usable refresh token revoked. It returns the not-found error when no unrevoked row matched.
func (r *UserRefreshToken) Revoke(ctx context.Context, tokenID id.RefreshToken, at timer.Millis) error {
	res := r.db.GORM(ctx).Model(&model.UserRefreshToken{}).
		Where("id = ? AND revoked_at IS NULL", tokenID).
		Update("revoked_at", at)
	if res.Error != nil {
		return dbutil.ClassifyError(ctx, res.Error)
	}
	if res.RowsAffected == 0 {
		return errcore.New(ctx, errs.RefreshTokenNotFoundKey)
	}
	return nil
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

// Rotate replaces a live token hash and expiry, storing the previous hash.
// Zero rows returns the invalid-token error.
func (r *UserRefreshToken) Rotate(ctx context.Context, tokenID id.RefreshToken, oldHash, newHash string, expiresAt, now timer.Millis) error {
	res := r.db.GORM(ctx).Model(&model.UserRefreshToken{}).
		Where("id = ? AND token_hash = ? AND revoked_at IS NULL AND expires_at > ?", tokenID, oldHash, now).
		Updates(map[string]any{
			"previous_token_hash": clause.Expr{SQL: "token_hash"},
			"token_hash":          newHash,
			"expires_at":          expiresAt,
		})
	if res.Error != nil {
		return dbutil.ClassifyError(ctx, res.Error)
	}
	if res.RowsAffected == 0 {
		return errcore.New(ctx, errs.AuthInvalidTokenKey)
	}
	return nil
}

// UpdateExpiresAt updates expires_at and returns the stored token.
func (r *UserRefreshToken) UpdateExpiresAt(ctx context.Context, tokenID id.RefreshToken, expiresAt timer.Millis) (model.UserRefreshToken, error) {
	var token model.UserRefreshToken
	res := r.db.GORM(ctx).Model(&token).
		Clauses(clause.Returning{}).
		Where("id = ? AND revoked_at IS NULL", tokenID).
		Update("expires_at", expiresAt)
	if res.Error != nil {
		return model.UserRefreshToken{}, dbutil.ClassifyError(ctx, res.Error)
	}
	if res.RowsAffected == 0 {
		return model.UserRefreshToken{}, errcore.New(ctx, errs.RefreshTokenNotFoundKey)
	}
	return token, nil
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
