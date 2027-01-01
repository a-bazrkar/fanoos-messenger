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

// UserPresence persists user presence rows.
type UserPresence struct {
	db *database.DB
}

// NewUserPresence constructs a UserPresence repository.
func NewUserPresence(db *database.DB) *UserPresence {
	return &UserPresence{db: db}
}

// Create inserts a presence row and returns the stored row.
func (r *UserPresence) Create(ctx context.Context, row *model.UserPresence) (model.UserPresence, error) {
	return dbutil.CreateOne(ctx, r.db, row)
}

// Get loads presence by user id.
func (r *UserPresence) Get(ctx context.Context, userID id.User) (model.UserPresence, error) {
	var presence model.UserPresence
	err := r.db.GORM(ctx).Where("user_id = ?", userID).First(&presence).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return model.UserPresence{}, errcore.New(ctx, errs.UserNotFoundKey)
		}
		return model.UserPresence{}, dbutil.ClassifyError(ctx, err)
	}
	return presence, nil
}

// GetByUserIDs loads presence rows for the given user ids.
func (r *UserPresence) GetByUserIDs(ctx context.Context, userIDs []id.User) ([]model.UserPresence, error) {
	if len(userIDs) == 0 {
		return nil, nil
	}
	var rows []model.UserPresence
	err := r.db.GORM(ctx).Where("user_id IN ?", userIDs).Find(&rows).Error
	if err != nil {
		return nil, dbutil.ClassifyError(ctx, err)
	}
	return rows, nil
}

// UpdateLastSeen writes last_seen_at and returns the stored row.
func (r *UserPresence) UpdateLastSeen(ctx context.Context, userID id.User, lastSeenAt timer.Millis) (model.UserPresence, error) {
	var presence model.UserPresence
	res := r.db.GORM(ctx).Model(&presence).
		Clauses(clause.Returning{}).
		Where("user_id = ?", userID).
		Update("last_seen_at", lastSeenAt)
	if res.Error != nil {
		return model.UserPresence{}, dbutil.ClassifyError(ctx, res.Error)
	}
	if res.RowsAffected == 0 {
		return model.UserPresence{}, errcore.New(ctx, errs.UserNotFoundKey)
	}
	return presence, nil
}
