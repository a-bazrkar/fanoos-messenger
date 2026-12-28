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

// GetByHash loads a current, unexpired refresh token by hash.
func (r *UserRefreshToken) GetByHash(ctx context.Context, tokenHash string, now timer.Millis) (model.UserRefreshToken, error) {
	var token model.UserRefreshToken
	err := r.db.GORM(ctx).
		Where("token_hash = ? AND rotated_at IS NULL AND expires_at > ?", tokenHash, now).
		First(&token).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return model.UserRefreshToken{}, errcore.New(ctx, errs.RefreshTokenNotFoundKey)
		}
		return model.UserRefreshToken{}, dbutil.ClassifyError(ctx, err)
	}

	return token, nil
}

// GetByHashWithRotate loads a refresh token by hash, including a rotated or expired row.
func (r *UserRefreshToken) GetByHashWithRotate(ctx context.Context, tokenHash string) (model.UserRefreshToken, error) {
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

// GetActiveBySession loads the current unexpired token for a session.
func (r *UserRefreshToken) GetActiveBySession(ctx context.Context, sessionID id.Session, now timer.Millis) (model.UserRefreshToken, error) {
	var token model.UserRefreshToken
	err := r.db.GORM(ctx).
		Where("session_id = ? AND rotated_at IS NULL AND expires_at > ?", sessionID, now).
		First(&token).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return model.UserRefreshToken{}, errcore.New(ctx, errs.RefreshTokenNotFoundKey)
		}
		return model.UserRefreshToken{}, dbutil.ClassifyError(ctx, err)
	}

	return token, nil
}

// ListActiveBySession lists current unexpired tokens for a session, newest first.
func (r *UserRefreshToken) ListActiveBySession(ctx context.Context, sessionID id.Session, now timer.Millis) ([]model.UserRefreshToken, error) {
	var tokens []model.UserRefreshToken
	err := r.db.GORM(ctx).
		Where("session_id = ? AND rotated_at IS NULL AND expires_at > ?", sessionID, now).
		Order("id DESC").
		Find(&tokens).Error
	if err != nil {
		return nil, dbutil.ClassifyError(ctx, err)
	}

	return tokens, nil
}

// ListActiveByUser lists current unexpired tokens for a user, newest first.
func (r *UserRefreshToken) ListActiveByUser(ctx context.Context, userID id.User, now timer.Millis) ([]model.UserRefreshToken, error) {
	var tokens []model.UserRefreshToken
	err := r.db.GORM(ctx).
		Preload("Session").
		Where("user_id = ? AND rotated_at IS NULL AND expires_at > ?", userID, now).
		Order("id DESC").
		Find(&tokens).Error
	if err != nil {
		return nil, dbutil.ClassifyError(ctx, err)
	}
	return tokens, nil
}

// CountActiveByUser counts current unexpired tokens for a user.
func (r *UserRefreshToken) CountActiveByUser(ctx context.Context, userID id.User, now timer.Millis) (int64, error) {
	var count int64
	err := r.db.GORM(ctx).Model(&model.UserRefreshToken{}).
		Where("user_id = ? AND rotated_at IS NULL AND expires_at > ?", userID, now).
		Count(&count).Error
	if err != nil {
		return 0, dbutil.ClassifyError(ctx, err)
	}
	return count, nil
}

// GetByID loads a current, unexpired refresh token by primary key.
func (r *UserRefreshToken) GetByID(ctx context.Context, tokenID id.RefreshToken, now timer.Millis) (model.UserRefreshToken, error) {
	var token model.UserRefreshToken
	err := r.db.GORM(ctx).
		Where("id = ? AND rotated_at IS NULL AND expires_at > ?", tokenID, now).
		First(&token).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return model.UserRefreshToken{}, errcore.New(ctx, errs.RefreshTokenNotFoundKey)
		}
		return model.UserRefreshToken{}, dbutil.ClassifyError(ctx, err)
	}

	return token, nil
}

// GetByIDWithRotate loads a refresh token by primary key, including a rotated or expired row.
func (r *UserRefreshToken) GetByIDWithRotate(ctx context.Context, tokenID id.RefreshToken) (model.UserRefreshToken, error) {
	var token model.UserRefreshToken
	err := r.db.GORM(ctx).Where("id = ?", tokenID).First(&token).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return model.UserRefreshToken{}, errcore.New(ctx, errs.RefreshTokenNotFoundKey)
		}
		return model.UserRefreshToken{}, dbutil.ClassifyError(ctx, err)
	}

	return token, nil
}

// ListByUser lists current unexpired refresh tokens for a user, newest first.
func (r *UserRefreshToken) ListByUser(ctx context.Context, userID id.User, now timer.Millis) ([]model.UserRefreshToken, error) {
	var tokens []model.UserRefreshToken
	err := r.db.GORM(ctx).
		Where("user_id = ? AND rotated_at IS NULL AND expires_at > ?", userID, now).
		Order("id DESC").
		Find(&tokens).Error
	if err != nil {
		return nil, dbutil.ClassifyError(ctx, err)
	}

	return tokens, nil
}

// Rotate marks a live token rotated. Zero rows returns the invalid-token error.
func (r *UserRefreshToken) Rotate(ctx context.Context, tokenID id.RefreshToken, oldHash string, now timer.Millis) error {
	res := r.db.GORM(ctx).Model(&model.UserRefreshToken{}).
		Where("id = ? AND token_hash = ? AND rotated_at IS NULL AND expires_at > ?", tokenID, oldHash, now).
		Update("rotated_at", now)
	if res.Error != nil {
		return dbutil.ClassifyError(ctx, res.Error)
	}
	if res.RowsAffected == 0 {
		return errcore.New(ctx, errs.AuthInvalidTokenKey)
	}
	return nil
}

// RotateLiveBySession marks the session's unrotated token rotated.
func (r *UserRefreshToken) RotateLiveBySession(ctx context.Context, sessionID id.Session, now timer.Millis) error {
	err := r.db.GORM(ctx).Model(&model.UserRefreshToken{}).
		Where("session_id = ? AND rotated_at IS NULL", sessionID).
		Update("rotated_at", now).Error
	if err != nil {
		return dbutil.ClassifyError(ctx, err)
	}
	return nil
}

// UpdateExpiresAt updates expires_at and returns the stored token.
func (r *UserRefreshToken) UpdateExpiresAt(ctx context.Context, tokenID id.RefreshToken, expiresAt timer.Millis) (model.UserRefreshToken, error) {
	var token model.UserRefreshToken
	res := r.db.GORM(ctx).Model(&token).
		Clauses(clause.Returning{}).
		Where("id = ? AND rotated_at IS NULL", tokenID).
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

// ListUnrotated lists current tokens ordered by expiry.
func (r *UserRefreshToken) ListUnrotated(ctx context.Context, limit int) ([]model.UserRefreshToken, error) {
	var tokens []model.UserRefreshToken
	err := r.db.GORM(ctx).
		Where("rotated_at IS NULL").
		Order("expires_at, id").
		Limit(limit).
		Find(&tokens).Error
	if err != nil {
		return nil, dbutil.ClassifyError(ctx, err)
	}

	return tokens, nil
}

// ListActive lists current unexpired tokens ordered by expiry.
func (r *UserRefreshToken) ListActive(ctx context.Context, now timer.Millis, limit int) ([]model.UserRefreshToken, error) {
	var tokens []model.UserRefreshToken
	err := r.db.GORM(ctx).
		Where("rotated_at IS NULL AND expires_at > ?", now).
		Order("expires_at, id").
		Limit(limit).
		Find(&tokens).Error
	if err != nil {
		return nil, dbutil.ClassifyError(ctx, err)
	}

	return tokens, nil
}
