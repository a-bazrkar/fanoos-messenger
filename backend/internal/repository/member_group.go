package repository

import (
	"context"
	"errors"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/ids"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/timer"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/constant"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/errs"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/model"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/database"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/errcore"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/repository/dbutil"
	"gorm.io/gorm"
)

// MemberGroup persists group membership metadata.
type MemberGroup struct {
	db *database.DB
}

// NewMemberGroup constructs a MemberGroup repository.
func NewMemberGroup(db *database.DB) *MemberGroup {
	return &MemberGroup{db: db}
}

// Create inserts group membership metadata and returns the stored row.
func (r *MemberGroup) Create(ctx context.Context, row *model.MemberGroup) (model.MemberGroup, error) {
	return dbutil.CreateOne(ctx, r.db, row)
}

// CreateMany inserts group membership rows and returns the stored rows.
func (r *MemberGroup) CreateMany(ctx context.Context, rows []model.MemberGroup) ([]model.MemberGroup, error) {
	return dbutil.CreateMany(ctx, r.db, rows)
}

// Get loads group membership metadata by member id.
func (r *MemberGroup) Get(ctx context.Context, memberID ids.Member) (model.MemberGroup, error) {
	var memberGroup model.MemberGroup
	err := r.db.
		GORM(ctx).
		Where("member_id = ?", memberID).
		First(&memberGroup).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return model.MemberGroup{}, errcore.New(ctx, errs.MemberNotFoundKey)
		}
		return model.MemberGroup{}, dbutil.ClassifyError(ctx, err)
	}

	return memberGroup, nil
}

// ListByMemberIDs lists group membership rows for the given member ids.
func (r *MemberGroup) ListByMemberIDs(ctx context.Context, memberIDs []ids.Member) ([]model.MemberGroup, error) {
	var memberGroups []model.MemberGroup
	err := r.db.GORM(ctx).Where("member_id IN ?", memberIDs).Find(&memberGroups).Error
	if err != nil {
		return nil, dbutil.ClassifyError(ctx, err)
	}

	return memberGroups, nil
}

// SetRole updates a group member's role and returns the reloaded row.
func (r *MemberGroup) SetRole(ctx context.Context, memberID ids.Member, role constant.MemberRole) (model.MemberGroup, error) {
	err := r.db.GORM(ctx).Model(&model.MemberGroup{}).Where("member_id = ?", memberID).
		Update("role", role).Error
	if err != nil {
		return model.MemberGroup{}, dbutil.ClassifyError(ctx, err)
	}
	return r.Get(ctx, memberID)
}

// SetNotification updates a group member's notification level and returns the reloaded row.
func (r *MemberGroup) SetNotification(ctx context.Context, memberID ids.Member, level constant.NotificationLevel) (model.MemberGroup, error) {
	err := r.db.GORM(ctx).Model(&model.MemberGroup{}).Where("member_id = ?", memberID).
		Update("notification_level", level).Error
	if err != nil {
		return model.MemberGroup{}, dbutil.ClassifyError(ctx, err)
	}
	return r.Get(ctx, memberID)
}

// SetNotificationsMutedUntil updates mute-until and returns the reloaded row.
func (r *MemberGroup) SetNotificationsMutedUntil(ctx context.Context, memberID ids.Member, until *timer.Millis) (model.MemberGroup, error) {
	err := r.db.GORM(ctx).Model(&model.MemberGroup{}).Where("member_id = ?", memberID).
		Update("notifications_muted_until", until).Error
	if err != nil {
		return model.MemberGroup{}, dbutil.ClassifyError(ctx, err)
	}
	return r.Get(ctx, memberID)
}

// SetLeft updates leave timestamp/reason and returns the reloaded row.
func (r *MemberGroup) SetLeft(ctx context.Context, memberID ids.Member, leftAt *timer.Millis, reason *constant.LeftReason) (model.MemberGroup, error) {
	err := r.db.GORM(ctx).Model(&model.MemberGroup{}).Where("member_id = ?", memberID).
		Updates(map[string]any{
			"left_at":     leftAt,
			"left_reason": reason,
		}).Error
	if err != nil {
		return model.MemberGroup{}, dbutil.ClassifyError(ctx, err)
	}
	return r.Get(ctx, memberID)
}

// SetMemberMuted updates silence state and returns the reloaded row.
func (r *MemberGroup) SetMemberMuted(ctx context.Context, memberID ids.Member, muted bool, until *timer.Millis) (model.MemberGroup, error) {
	err := r.db.GORM(ctx).Model(&model.MemberGroup{}).Where("member_id = ?", memberID).
		Updates(map[string]any{
			"is_silenced":    muted,
			"silenced_until": until,
		}).Error
	if err != nil {
		return model.MemberGroup{}, dbutil.ClassifyError(ctx, err)
	}
	return r.Get(ctx, memberID)
}
