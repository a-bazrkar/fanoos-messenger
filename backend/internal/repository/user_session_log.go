package repository

import (
	"context"
	"errors"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/errs"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/constant"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/model"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/database"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/errcore"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/timer"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/repository/dbutil"
	"gorm.io/gorm"
)

// UserSessionLog persists session audit rows.
type UserSessionLog struct {
	db *database.DB
}

// NewUserSessionLog constructs a UserSessionLog repository.
func NewUserSessionLog(db *database.DB) *UserSessionLog {
	return &UserSessionLog{db: db}
}

// Create inserts a session log and returns the stored row.
func (r *UserSessionLog) Create(ctx context.Context, row *model.UserSessionLog) (model.UserSessionLog, error) {
	return dbutil.CreateOne(ctx, r.db, row)
}

// CreateMany inserts session logs and returns the stored rows.
func (r *UserSessionLog) CreateMany(ctx context.Context, rows []model.UserSessionLog) ([]model.UserSessionLog, error) {
	return dbutil.CreateMany(ctx, r.db, rows)
}

// GetRotateByHash loads the rotate log for a retired refresh hash.
func (r *UserSessionLog) GetRotateByHash(ctx context.Context, hash string) (model.UserSessionLog, error) {
	var row model.UserSessionLog
	err := r.db.GORM(ctx).
		Where("event = ? AND token_hash = ?", constant.SessionLogEventRotate, hash).
		First(&row).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return model.UserSessionLog{}, errcore.New(ctx, errs.SessionLogNotFoundKey)
		}
		return model.UserSessionLog{}, dbutil.ClassifyError(ctx, err)
	}
	return row, nil
}

// DeleteBefore deletes a batch of session logs older than cutoff.
func (r *UserSessionLog) DeleteBefore(ctx context.Context, cutoff timer.Millis, limit int) (int64, error) {
	res := r.db.GORM(ctx).Exec(`
		DELETE FROM user_session_logs
		WHERE id IN (
			SELECT id FROM user_session_logs
			WHERE created_at < ?
			LIMIT ?
		)`, cutoff, limit)
	if res.Error != nil {
		return 0, dbutil.ClassifyError(ctx, res.Error)
	}
	return res.RowsAffected, nil
}
