package repository

import (
	"context"
	"errors"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/domain"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/id"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/timer"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/errs"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/constant"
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

// GetActiveBySessionKey loads the active session for a user session key.
func (r *UserSession) GetActiveBySessionKey(ctx context.Context, userID id.User, sessionKey string, now timer.Millis) (model.UserSession, error) {
	var session model.UserSession
	err := r.db.GORM(ctx).
		Joins("INNER JOIN user_session_tokens ON user_session_tokens.session_id = user_sessions.id").
		Where("user_sessions.user_id = ? AND user_sessions.session_key = ? AND user_sessions.revoked_at IS NULL AND user_session_tokens.expires_at > ?", userID, sessionKey, now).
		First(&session).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return model.UserSession{}, errcore.New(ctx, errs.SessionNotFoundKey)
		}
		return model.UserSession{}, dbutil.ClassifyError(ctx, err)
	}
	return session, nil
}

// GetUnrevokedBySessionKey loads the unrevoked session for a user session key, including an expired row.
func (r *UserSession) GetUnrevokedBySessionKey(ctx context.Context, userID id.User, sessionKey string) (model.UserSession, error) {
	var session model.UserSession
	err := r.db.GORM(ctx).
		Where("user_id = ? AND session_key = ? AND revoked_at IS NULL", userID, sessionKey).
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
		Joins("INNER JOIN user_session_tokens ON user_session_tokens.session_id = user_sessions.id").
		Where("user_sessions.user_id = ? AND user_sessions.revoked_at IS NULL AND user_session_tokens.expires_at > ?", userID, now).
		Order("user_sessions.last_seen_at DESC").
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
		Joins("INNER JOIN user_session_tokens ON user_session_tokens.session_id = user_sessions.id").
		Where("user_sessions.user_id = ? AND user_sessions.revoked_at IS NULL AND user_session_tokens.expires_at > ?", userID, now).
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

// UpdateActivity updates last-seen and optional location fields on a live session.
func (r *UserSession) UpdateActivity(ctx context.Context, activity domain.SessionActivity) error {

	values := map[string]any{
		"last_seen_at": activity.LastSeenAt,
	}
	if activity.UserAgent != nil {
		values["user_agent"] = activity.UserAgent
	}
	if activity.SetIP {
		values["ip"] = activity.IP
	}
	if activity.SetCountry {
		values["country"] = activity.Country
	}
	if activity.SetCity {
		values["city"] = activity.City
	}

	res := r.db.GORM(ctx).Model(&model.UserSession{}).
		Where("id = ? AND revoked_at IS NULL", activity.SessionID).
		Updates(values)

	if res.Error != nil {
		return dbutil.ClassifyError(ctx, res.Error)
	}

	if res.RowsAffected == 0 {
		return errcore.New(ctx, errs.AuthInvalidTokenKey)
	}

	return nil
}

// ListExpiredUnlogged lists unrevoked sessions whose refresh token has expired and that have no expire log yet.
func (r *UserSession) ListExpiredUnlogged(ctx context.Context, now timer.Millis, limit int) ([]domain.ExpiredSession, error) {
	var rows []struct {
		ID        id.Session   `gorm:"column:id"`
		UserID    id.User      `gorm:"column:user_id"`
		IP        *string      `gorm:"column:ip"`
		Country   *string      `gorm:"column:country"`
		City      *string      `gorm:"column:city"`
		UserAgent *string      `gorm:"column:user_agent"`
		TokenHash string       `gorm:"column:refresh_token_hash"`
		ExpiresAt timer.Millis `gorm:"column:expires_at"`
	}
	err := r.db.GORM(ctx).Table("user_sessions AS s").
		Select("s.id, s.user_id, s.ip, s.country, s.city, s.user_agent, t.refresh_token_hash, t.expires_at").
		Joins("INNER JOIN user_session_tokens t ON t.session_id = s.id").
		Where("s.revoked_at IS NULL AND t.expires_at <= ? AND NOT EXISTS (SELECT 1 FROM user_session_logs l WHERE l.session_id = s.id AND l.event = ?)", now, constant.SessionLogEventExpire).
		Limit(limit).
		Find(&rows).Error
	if err != nil {
		return nil, dbutil.ClassifyError(ctx, err)
	}
	out := make([]domain.ExpiredSession, len(rows))
	for i, row := range rows {
		out[i] = domain.ExpiredSession{
			Session: model.UserSession{
				ID: row.ID, UserID: row.UserID, IP: row.IP, Country: row.Country, City: row.City, UserAgent: row.UserAgent,
			},
			TokenHash: row.TokenHash,
			ExpiresAt: row.ExpiresAt,
		}
	}
	return out, nil
}

// DeleteExpired deletes a batch of revoked or expired sessions older than cutoff.
func (r *UserSession) DeleteExpired(ctx context.Context, cutoff, now timer.Millis, limit int) (int64, error) {
	res := r.db.GORM(ctx).Exec(`
		DELETE FROM user_session_tokens
		WHERE session_id IN (
			SELECT s.id FROM user_sessions s
			INNER JOIN user_session_tokens t ON t.session_id = s.id
			WHERE coalesce(s.revoked_at, t.expires_at) < ?
			  AND (s.revoked_at IS NOT NULL OR t.expires_at <= ?)
			LIMIT ?
		)`, cutoff, now, limit)
	if res.Error != nil {
		return 0, dbutil.ClassifyError(ctx, res.Error)
	}
	res = r.db.GORM(ctx).Exec(`
		DELETE FROM user_sessions
		WHERE id IN (
			SELECT id FROM user_sessions
			WHERE NOT EXISTS (
				SELECT 1 FROM user_session_tokens t WHERE t.session_id = user_sessions.id
			)
			LIMIT ?
		)`, limit)
	if res.Error != nil {
		return 0, dbutil.ClassifyError(ctx, res.Error)
	}
	return res.RowsAffected, nil
}

// Revoke revokes one active session. ok is false when the session was already revoked or missing.
func (r *UserSession) Revoke(ctx context.Context, userID id.User, sessionID id.Session, at timer.Millis) (bool, error) {
	res := r.db.GORM(ctx).Model(&model.UserSession{}).
		Where("id = ? AND user_id = ? AND revoked_at IS NULL", sessionID, userID).
		Update("revoked_at", at)
	if res.Error != nil {
		return false, dbutil.ClassifyError(ctx, res.Error)
	}
	return res.RowsAffected > 0, nil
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
