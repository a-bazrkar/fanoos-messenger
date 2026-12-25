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

// UserDevice persists user device rows.
type UserDevice struct {
	db *database.DB
}

// NewUserDevice constructs a UserDevice repository.
func NewUserDevice(db *database.DB) *UserDevice {
	return &UserDevice{db: db}
}

// Create inserts a device and returns the stored row.
func (r *UserDevice) Create(ctx context.Context, row *model.UserDevice) (model.UserDevice, error) {
	return dbutil.CreateOne(ctx, r.db, row)
}

// Upsert creates the device, or refreshes it if this user already has the key.
// A nil name keeps the stored one. The returned row is the stored device.
func (r *UserDevice) Upsert(ctx context.Context, row *model.UserDevice) (model.UserDevice, error) {
	err := r.db.GORM(ctx).Omit(clause.Associations).Clauses(
		clause.OnConflict{
			Columns: []clause.Column{{Name: "user_id"}, {Name: "device_key"}},
			DoUpdates: clause.Assignments(map[string]any{
				"name":         gorm.Expr("COALESCE(excluded.name, user_devices.name)"),
				"user_agent":   gorm.Expr("excluded.user_agent"),
				"last_seen_at": gorm.Expr("excluded.last_seen_at"),
			}),
		},
		clause.Returning{},
	).Create(row).Error
	if err != nil {
		return model.UserDevice{}, dbutil.ClassifyError(ctx, err)
	}
	return *row, nil
}

// GetByID loads a device by primary key.
func (r *UserDevice) GetByID(ctx context.Context, id id.Device) (model.UserDevice, error) {
	var device model.UserDevice
	err := r.db.GORM(ctx).Where("id = ?", id).First(&device).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return model.UserDevice{}, errcore.New(ctx, errs.DeviceNotFoundKey)
		}
		return model.UserDevice{}, dbutil.ClassifyError(ctx, err)
	}
	return device, nil
}

// GetByDeviceKey loads a device by user and device key.
func (r *UserDevice) GetByDeviceKey(ctx context.Context, userID id.User, deviceKey string) (model.UserDevice, error) {
	var device model.UserDevice
	err := r.db.GORM(ctx).
		Where("user_id = ? AND device_key = ?", userID, deviceKey).
		First(&device).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return model.UserDevice{}, errcore.New(ctx, errs.DeviceNotFoundKey)
		}
		return model.UserDevice{}, dbutil.ClassifyError(ctx, err)
	}
	return device, nil
}

// Update writes name, user agent, and last seen for a device.
func (r *UserDevice) Update(ctx context.Context, deviceID id.Device, name, userAgent *string, lastSeenAt timer.Millis) error {
	res := r.db.GORM(ctx).Model(&model.UserDevice{}).Where("id = ?", deviceID).Updates(map[string]any{
		"name":         name,
		"user_agent":   userAgent,
		"last_seen_at": lastSeenAt,
	})
	if res.Error != nil {
		return dbutil.ClassifyError(ctx, res.Error)
	}
	if res.RowsAffected == 0 {
		return errcore.New(ctx, errs.DeviceNotFoundKey)
	}
	return nil
}

// ListActiveByUser lists devices that still have an unrevoked, unexpired token, newest seen first.
func (r *UserDevice) ListActiveByUser(ctx context.Context, userID id.User, now timer.Millis) ([]model.UserDevice, error) {
	hasActiveToken := r.db.GORM(ctx).
		Model(&model.UserRefreshToken{}).
		Select("1").
		Where("user_refresh_tokens.device_id = user_devices.id").
		Where("user_refresh_tokens.revoked_at IS NULL").
		Where("user_refresh_tokens.expires_at > ?", now)

	var devices []model.UserDevice
	err := r.db.GORM(ctx).
		Where("user_id = ?", userID).
		Where("EXISTS (?)", hasActiveToken).
		Order("last_seen_at DESC").
		Find(&devices).Error
	if err != nil {
		return nil, dbutil.ClassifyError(ctx, err)
	}
	return devices, nil
}
