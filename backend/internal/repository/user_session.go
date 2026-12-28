package repository

import (
	"context"
	"errors"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/domain"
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
func (r *UserSession) GetByID(ctx context.Context, sessionID id.Session) (model.UserSession, error) {
	var session model.UserSession
	err := r.db.GORM(ctx).Where("id = ?", sessionID).First(&session).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return model.UserSession{}, errcore.New(ctx, errs.SessionNotFoundKey)
		}
		return model.UserSession{}, dbutil.ClassifyError(ctx, err)
	}
	return session, nil
}

// GetByRefreshHash loads a session by its current refresh hash.
func (r *UserSession) GetByRefreshHash(ctx context.Context, hash string) (model.UserSession, error) {
	var session model.UserSession
	err := r.db.GORM(ctx).Where("refresh_hash = ?", hash).First(&session).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return model.UserSession{}, errcore.New(ctx, errs.SessionNotFoundKey)
		}
		return model.UserSession{}, dbutil.ClassifyError(ctx, err)
	}
	return session, nil
}

// GetActiveByInstallationKey loads the active session for a user installation.
func (r *UserSession) GetActiveByInstallationKey(ctx context.Context, userID id.User, installationKey string, now timer.Millis) (model.UserSession, error) {
	var session model.UserSession
	err := r.db.GORM(ctx).
		Where("user_id = ? AND installation_key = ? AND revoked_at IS NULL AND expires_at > ?", userID, installationKey, now).
		First(&session).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return model.UserSession{}, errcore.New(ctx, errs.SessionNotFoundKey)
		}
		return model.UserSession{}, dbutil.ClassifyError(ctx, err)
	}
	return session, nil
}

// GetUnrevokedByInstallationKey loads the unrevoked session for a user installation, including an expired row.
func (r *UserSession) GetUnrevokedByInstallationKey(ctx context.Context, userID id.User, installationKey string) (model.UserSession, error) {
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

// ListActiveByUser lists sessions that are unrevoked and unexpired, newest seen first.
func (r *UserSession) ListActiveByUser(ctx context.Context, userID id.User, now timer.Millis) ([]model.UserSession, error) {
	var sessions []model.UserSession
	err := r.db.GORM(ctx).
		Where("user_id = ? AND revoked_at IS NULL AND expires_at > ?", userID, now).
		Order("last_seen_at DESC").
		Find(&sessions).Error
	if err != nil {
		return nil, dbutil.ClassifyError(ctx, err)
	}
	return sessions, nil
}

// CountActiveByUser counts sessions that are unrevoked and unexpired.
func (r *UserSession) CountActiveByUser(ctx context.Context, userID id.User, now timer.Millis) (int64, error) {
	var count int64
	err := r.db.GORM(ctx).Model(&model.UserSession{}).
		Where("user_id = ? AND revoked_at IS NULL AND expires_at > ?", userID, now).
		Count(&count).Error
	if err != nil {
		return 0, dbutil.ClassifyError(ctx, err)
	}
	return count, nil
}

// ListRevokedSince lists sessions revoked at or after since.
func (r *UserSession) ListRevokedSince(ctx context.Context, since timer.Millis) ([]model.UserSession, error) {
	var sessions []model.UserSession
	err := r.db.GORM(ctx).
		Where("revoked_at IS NOT NULL AND revoked_at >= ?", since).
		Find(&sessions).Error
	if err != nil {
		return nil, dbutil.ClassifyError(ctx, err)
	}
	return sessions, nil
}

// RotateRefresh replaces the current refresh hash when the old hash still matches.
func (r *UserSession) RotateRefresh(ctx context.Context, rotation domain.SessionRotation) error {
	values := map[string]any{
		"refresh_hash": rotation.NewHash,
		"expires_at":   rotation.ExpiresAt,
		"rotated_at":   rotation.RotatedAt,
		"last_seen_at": rotation.LastSeenAt,
	}
	if rotation.UserAgent != nil {
		values["user_agent"] = rotation.UserAgent
	}
	if rotation.SetIP {
		values["ip"] = rotation.IP
	}
	if rotation.SetCountry {
		values["country"] = rotation.Country
	}
	if rotation.SetCity {
		values["city"] = rotation.City
	}
	res := r.db.GORM(ctx).Model(&model.UserSession{}).
		Where("id = ? AND refresh_hash = ? AND revoked_at IS NULL", rotation.SessionID, rotation.OldHash).
		Updates(values)
	if res.Error != nil {
		return dbutil.ClassifyError(ctx, res.Error)
	}
	if res.RowsAffected == 0 {
		return errcore.New(ctx, errs.AuthInvalidTokenKey)
	}
	return nil
}

// DeleteExpired deletes a batch of revoked or expired sessions older than cutoff.
func (r *UserSession) DeleteExpired(ctx context.Context, cutoff, now timer.Millis, limit int) (int64, error) {
	res := r.db.GORM(ctx).Exec(`
		DELETE FROM user_sessions
		WHERE id IN (
			SELECT id FROM user_sessions
			WHERE coalesce(revoked_at, expires_at) < ?
			  AND (revoked_at IS NOT NULL OR expires_at <= ?)
			LIMIT ?
		)`, cutoff, now, limit)
	if res.Error != nil {
		return 0, dbutil.ClassifyError(ctx, res.Error)
	}
	return res.RowsAffected, nil
}

// Revoke revokes a user's active session and returns the revoked ids.
func (r *UserSession) Revoke(ctx context.Context, userID id.User, sessionID id.Session, at timer.Millis) ([]id.Session, error) {
	var row model.UserSession
	res := r.db.GORM(ctx).Model(&row).
		Clauses(clause.Returning{Columns: []clause.Column{{Name: "id"}}}).
		Where("id = ? AND user_id = ? AND revoked_at IS NULL", sessionID, userID).
		Update("revoked_at", at)
	if res.Error != nil {
		return nil, dbutil.ClassifyError(ctx, res.Error)
	}
	if res.RowsAffected == 0 {
		return nil, nil
	}
	return []id.Session{row.ID}, nil
}

// RevokeOthersByUser revokes every active session for a user except keepID and returns the revoked ids.
func (r *UserSession) RevokeOthersByUser(ctx context.Context, userID id.User, keepID id.Session, at timer.Millis) ([]id.Session, error) {
	var rows []model.UserSession
	res := r.db.GORM(ctx).Model(&rows).
		Clauses(clause.Returning{Columns: []clause.Column{{Name: "id"}}}).
		Where("user_id = ? AND id <> ? AND revoked_at IS NULL", userID, keepID).
		Update("revoked_at", at)
	if res.Error != nil {
		return nil, dbutil.ClassifyError(ctx, res.Error)
	}
	return sessionIDs(rows), nil
}

// RevokeAllByUser revokes every active session for a user and returns the revoked ids.
func (r *UserSession) RevokeAllByUser(ctx context.Context, userID id.User, at timer.Millis) ([]id.Session, error) {
	var rows []model.UserSession
	res := r.db.GORM(ctx).Model(&rows).
		Clauses(clause.Returning{Columns: []clause.Column{{Name: "id"}}}).
		Where("user_id = ? AND revoked_at IS NULL", userID).
		Update("revoked_at", at)
	if res.Error != nil {
		return nil, dbutil.ClassifyError(ctx, res.Error)
	}
	return sessionIDs(rows), nil
}

func sessionIDs(rows []model.UserSession) []id.Session {
	ids := make([]id.Session, len(rows))
	for i, row := range rows {
		ids[i] = row.ID
	}
	return ids
}
