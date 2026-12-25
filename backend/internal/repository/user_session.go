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
)

// UserSession persists user session rows.
type UserSession struct {
	db *database.DB
}

// NewUserSession constructs a UserSession repository.
func NewUserSession(db *database.DB) *UserSession {
	return &UserSession{db: db}
}

// Create inserts a session and returns the stored row.
func (r *UserSession) Create(ctx context.Context, row *model.UserSession) (model.UserSession, error) {
	return dbutil.CreateOne(ctx, r.db, row)
}

// GetByID loads a session by primary key, including a revoked row.
func (r *UserSession) GetByID(ctx context.Context, id id.Session) (model.UserSession, error) {
	var session model.UserSession
	err := r.db.GORM(ctx).Where("id = ?", id).First(&session).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return model.UserSession{}, errcore.New(ctx, errs.SessionNotFoundKey)
		}
		return model.UserSession{}, dbutil.ClassifyError(ctx, err)
	}
	return session, nil
}

// GetActiveByInstallationKey loads the active session for a user installation.
func (r *UserSession) GetActiveByInstallationKey(ctx context.Context, userID id.User, installationKey string) (model.UserSession, error) {
	var session model.UserSession
	err := r.db.GORM(ctx).
		Where("user_id = ? AND installation_key = ? AND revoked_at IS NULL", userID, installationKey).
		First(&session).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return model.UserSession{}, errcore.New(ctx, errs.SessionNotFoundKey)
		}
		return model.UserSession{}, dbutil.ClassifyError(ctx, err)
	}
	return session, nil
}

// Update writes name, user agent, and last seen for an active session.
func (r *UserSession) Update(ctx context.Context, sessionID id.Session, name, userAgent *string, lastSeenAt timer.Millis) error {
	res := r.db.GORM(ctx).Model(&model.UserSession{}).
		Where("id = ? AND revoked_at IS NULL", sessionID).
		Updates(map[string]any{
			"name":         name,
			"user_agent":   userAgent,
			"last_seen_at": lastSeenAt,
		})
	if res.Error != nil {
		return dbutil.ClassifyError(ctx, res.Error)
	}
	if res.RowsAffected == 0 {
		return errcore.New(ctx, errs.SessionNotFoundKey)
	}
	return nil
}

// ListActiveByUser lists sessions that have not been revoked, newest seen first.
func (r *UserSession) ListActiveByUser(ctx context.Context, userID id.User) ([]model.UserSession, error) {
	var sessions []model.UserSession
	err := r.db.GORM(ctx).
		Where("user_id = ? AND revoked_at IS NULL", userID).
		Order("last_seen_at DESC").
		Find(&sessions).Error
	if err != nil {
		return nil, dbutil.ClassifyError(ctx, err)
	}
	return sessions, nil
}

// CountActiveByUser counts sessions that have not been revoked.
func (r *UserSession) CountActiveByUser(ctx context.Context, userID id.User) (int64, error) {
	var count int64
	err := r.db.GORM(ctx).Model(&model.UserSession{}).
		Where("user_id = ? AND revoked_at IS NULL", userID).
		Count(&count).Error
	if err != nil {
		return 0, dbutil.ClassifyError(ctx, err)
	}
	return count, nil
}

// Revoke marks an active session revoked. Zero rows returns the not-found error.
func (r *UserSession) Revoke(ctx context.Context, sessionID id.Session, at timer.Millis) error {
	res := r.db.GORM(ctx).Model(&model.UserSession{}).
		Where("id = ? AND revoked_at IS NULL", sessionID).
		Update("revoked_at", at)
	if res.Error != nil {
		return dbutil.ClassifyError(ctx, res.Error)
	}
	if res.RowsAffected == 0 {
		return errcore.New(ctx, errs.SessionNotFoundKey)
	}
	return nil
}

// RevokeOthersByUser revokes every active session for a user except keepID.
func (r *UserSession) RevokeOthersByUser(ctx context.Context, userID id.User, keepID id.Session, at timer.Millis) error {
	err := r.db.GORM(ctx).Model(&model.UserSession{}).
		Where("user_id = ? AND id <> ? AND revoked_at IS NULL", userID, keepID).
		Update("revoked_at", at).Error
	if err != nil {
		return dbutil.ClassifyError(ctx, err)
	}
	return nil
}

// RevokeAllByUser revokes every active session for a user.
func (r *UserSession) RevokeAllByUser(ctx context.Context, userID id.User, at timer.Millis) error {
	err := r.db.GORM(ctx).Model(&model.UserSession{}).
		Where("user_id = ? AND revoked_at IS NULL", userID).
		Update("revoked_at", at).Error
	if err != nil {
		return dbutil.ClassifyError(ctx, err)
	}
	return nil
}
