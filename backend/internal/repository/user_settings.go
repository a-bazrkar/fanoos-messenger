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

// UserSettings persists user settings rows.
type UserSettings struct {
	db *database.DB
}

// NewUserSettings constructs a UserSettings repository.
func NewUserSettings(db *database.DB) *UserSettings {
	return &UserSettings{db: db}
}

// Create inserts settings and returns the stored row.
func (r *UserSettings) Create(ctx context.Context, row *model.UserSettings) (model.UserSettings, error) {
	return dbutil.CreateOne(ctx, r.db, row)
}

// Get loads settings by user id.
func (r *UserSettings) Get(ctx context.Context, userID id.User) (model.UserSettings, error) {
	var settings model.UserSettings
	err := r.db.GORM(ctx).Where("user_id = ?", userID).First(&settings).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return model.UserSettings{}, errcore.New(ctx, errs.UserNotFoundKey)
		}
		return model.UserSettings{}, dbutil.ClassifyError(ctx, err)
	}
	return settings, nil
}

// GetByUserIDs loads settings for the given user ids.
func (r *UserSettings) GetByUserIDs(ctx context.Context, userIDs []id.User) ([]model.UserSettings, error) {
	if len(userIDs) == 0 {
		return nil, nil
	}
	var rows []model.UserSettings
	err := r.db.GORM(ctx).Where("user_id IN ?", userIDs).Find(&rows).Error
	if err != nil {
		return nil, dbutil.ClassifyError(ctx, err)
	}
	return rows, nil
}

// Update writes the given settings fields and returns the stored row.
func (r *UserSettings) Update(ctx context.Context, userID id.User, values map[string]any, updatedAt timer.Millis) (model.UserSettings, error) {
	if values == nil {
		values = map[string]any{}
	}
	values["updated_at"] = updatedAt
	var settings model.UserSettings
	res := r.db.GORM(ctx).Model(&settings).
		Clauses(clause.Returning{}).
		Where("user_id = ?", userID).
		Updates(values)
	if res.Error != nil {
		return model.UserSettings{}, dbutil.ClassifyError(ctx, res.Error)
	}
	if res.RowsAffected == 0 {
		return model.UserSettings{}, errcore.New(ctx, errs.UserNotFoundKey)
	}
	return settings, nil
}
