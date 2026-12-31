package repository

import (
	"context"
	"errors"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/domain"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/errs"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/id"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/model"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/database"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/errcore"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/repository/dbutil"
	"gorm.io/gorm"
)

// UserSessionToken persists live refresh-token rows.
type UserSessionToken struct {
	db *database.DB
}

// NewUserSessionToken constructs a UserSessionToken repository.
func NewUserSessionToken(db *database.DB) *UserSessionToken {
	return &UserSessionToken{db: db}
}

// Create inserts a session token and returns the stored row.
func (r *UserSessionToken) Create(ctx context.Context, row *model.UserSessionToken) (model.UserSessionToken, error) {
	return dbutil.CreateOne(ctx, r.db, row)
}

// Get loads the token for a session.
func (r *UserSessionToken) Get(ctx context.Context, sessionID id.Session) (model.UserSessionToken, error) {
	var token model.UserSessionToken
	err := r.db.GORM(ctx).Where("session_id = ?", sessionID).First(&token).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return model.UserSessionToken{}, errcore.New(ctx, errs.SessionTokenNotFoundKey)
		}
		return model.UserSessionToken{}, dbutil.ClassifyError(ctx, err)
	}
	return token, nil
}

// GetBySessionIDs loads tokens for the given session ids.
func (r *UserSessionToken) GetBySessionIDs(ctx context.Context, sessionIDs []id.Session) ([]model.UserSessionToken, error) {
	var tokens []model.UserSessionToken
	err := r.db.GORM(ctx).Where("session_id IN ?", sessionIDs).Find(&tokens).Error
	if err != nil {
		return nil, dbutil.ClassifyError(ctx, err)
	}
	return tokens, nil
}

// GetByRefreshTokenHash loads a token by its current refresh hash.
func (r *UserSessionToken) GetByRefreshTokenHash(ctx context.Context, hash string) (model.UserSessionToken, error) {
	var token model.UserSessionToken
	err := r.db.GORM(ctx).Where("refresh_token_hash = ?", hash).First(&token).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return model.UserSessionToken{}, errcore.New(ctx, errs.SessionTokenNotFoundKey)
		}
		return model.UserSessionToken{}, dbutil.ClassifyError(ctx, err)
	}
	return token, nil
}

// TODO: REVISE LATER
// Rotate replaces the current refresh hash when the old hash still matches a live session.
func (r *UserSessionToken) Rotate(ctx context.Context, rotation domain.SessionTokenRotation) error {
	res := r.db.GORM(ctx).Exec(`
		UPDATE user_session_tokens
		SET refresh_token_hash = ?, expires_at = ?, rotated_at = ?
		WHERE session_id = ? AND refresh_token_hash = ?
		  AND EXISTS (
			SELECT 1 FROM user_sessions s
			WHERE s.id = user_session_tokens.session_id AND s.revoked_at IS NULL
		  )`,
		rotation.NewHash, rotation.ExpiresAt, rotation.RotatedAt, rotation.SessionID, rotation.OldHash)
	if res.Error != nil {
		return dbutil.ClassifyError(ctx, res.Error)
	}
	if res.RowsAffected == 0 {
		return errcore.New(ctx, errs.AuthInvalidTokenKey)
	}
	return nil
}
