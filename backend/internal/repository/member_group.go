package repository

import (
	"context"
	"errors"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/id"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/timer"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/errs"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/constant"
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

// ActiveAdminUserIDs lists user ids of active owners and admins in a group, ordered by user id.
func (r *MemberGroup) ActiveAdminUserIDs(ctx context.Context, conv id.Conversation) ([]id.User, error) {
	var userIDs []id.User
	err := r.db.GORM(ctx).Model(&model.Member{}).
		Joins("JOIN member_groups g ON g.member_id = members.id").
		Where("members.conversation_id = ? AND g.left_at IS NULL AND g.role IN ?", conv, []constant.MemberRole{
			constant.MemberRoleOwner,
			constant.MemberRoleAdmin,
		}).
		Order("members.user_id").
		Pluck("members.user_id", &userIDs).Error
	if err != nil {
		return nil, dbutil.ClassifyError(ctx, err)
	}
	return userIDs, nil
}

// Get loads active group membership metadata by member id.
func (r *MemberGroup) Get(ctx context.Context, memberID id.Member) (model.MemberGroup, error) {
	var memberGroup model.MemberGroup
	err := r.db.
		GORM(ctx).
		Where("member_id = ? AND left_at IS NULL", memberID).
		First(&memberGroup).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return model.MemberGroup{}, errcore.New(ctx, errs.MemberNotFoundKey)
		}
		return model.MemberGroup{}, dbutil.ClassifyError(ctx, err)
	}

	return memberGroup, nil
}

// GetWithLeft loads group membership metadata by member id, including a member who left.
func (r *MemberGroup) GetWithLeft(ctx context.Context, memberID id.Member) (model.MemberGroup, error) {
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

// ListByMemberIDs lists active group membership rows for the given member id.
func (r *MemberGroup) ListByMemberIDs(ctx context.Context, memberIDs []id.Member) ([]model.MemberGroup, error) {
	var memberGroups []model.MemberGroup
	err := r.db.GORM(ctx).Where("member_id IN ? AND left_at IS NULL", memberIDs).Find(&memberGroups).Error
	if err != nil {
		return nil, dbutil.ClassifyError(ctx, err)
	}

	return memberGroups, nil
}

// SetRole updates a group member's role. It returns the not-found error when no active row matched.
func (r *MemberGroup) SetRole(ctx context.Context, memberID id.Member, role constant.MemberRole) error {
	res := r.db.GORM(ctx).Model(&model.MemberGroup{}).
		Where("member_id = ? AND left_at IS NULL", memberID).
		Update("role", role)
	if res.Error != nil {
		return dbutil.ClassifyError(ctx, res.Error)
	}
	if res.RowsAffected == 0 {
		return errcore.New(ctx, errs.MemberNotFoundKey)
	}
	return nil
}

// SetNotification updates a group member's notification level. It returns the not-found error when no active row matched.
func (r *MemberGroup) SetNotification(ctx context.Context, memberID id.Member, level constant.NotificationLevel) error {
	res := r.db.GORM(ctx).Model(&model.MemberGroup{}).
		Where("member_id = ? AND left_at IS NULL", memberID).
		Update("notification_level", level)
	if res.Error != nil {
		return dbutil.ClassifyError(ctx, res.Error)
	}
	if res.RowsAffected == 0 {
		return errcore.New(ctx, errs.MemberNotFoundKey)
	}
	return nil
}

// SetNotificationsMutedUntil updates mute-until. It returns the not-found error when no active row matched.
func (r *MemberGroup) SetNotificationsMutedUntil(ctx context.Context, memberID id.Member, until *timer.Millis) error {
	res := r.db.GORM(ctx).Model(&model.MemberGroup{}).
		Where("member_id = ? AND left_at IS NULL", memberID).
		Update("notifications_muted_until", until)
	if res.Error != nil {
		return dbutil.ClassifyError(ctx, res.Error)
	}
	if res.RowsAffected == 0 {
		return errcore.New(ctx, errs.MemberNotFoundKey)
	}
	return nil
}

// MarkLeft marks an active group member as left. It returns the not-found error when no active row matched.
func (r *MemberGroup) MarkLeft(ctx context.Context, memberID id.Member, at timer.Millis, reason constant.LeftReason) error {
	res := r.db.GORM(ctx).Model(&model.MemberGroup{}).
		Where("member_id = ? AND left_at IS NULL", memberID).
		Updates(map[string]any{
			"left_at":     at,
			"left_reason": reason,
		})
	if res.Error != nil {
		return dbutil.ClassifyError(ctx, res.Error)
	}
	if res.RowsAffected == 0 {
		return errcore.New(ctx, errs.MemberNotFoundKey)
	}
	return nil
}

// MarkRejoined clears leave state on a member who left. It returns the not-found error when no left row matched.
func (r *MemberGroup) MarkRejoined(ctx context.Context, memberID id.Member) error {
	res := r.db.GORM(ctx).Model(&model.MemberGroup{}).
		Where("member_id = ? AND left_at IS NOT NULL", memberID).
		Updates(map[string]any{
			"left_at":     nil,
			"left_reason": nil,
		})
	if res.Error != nil {
		return dbutil.ClassifyError(ctx, res.Error)
	}
	if res.RowsAffected == 0 {
		return errcore.New(ctx, errs.MemberNotFoundKey)
	}
	return nil
}

// MarkSilenced silences an active group member. until == nil means indefinitely.
// It also replaces an existing or expired silence.
func (r *MemberGroup) MarkSilenced(ctx context.Context, memberID id.Member, until *timer.Millis) error {
	res := r.db.GORM(ctx).Model(&model.MemberGroup{}).
		Where("member_id = ? AND left_at IS NULL", memberID).
		Updates(map[string]any{
			"is_silenced":    1,
			"silenced_until": until,
		})
	if res.Error != nil {
		return dbutil.ClassifyError(ctx, res.Error)
	}
	if res.RowsAffected == 0 {
		return errcore.New(ctx, errs.MemberNotFoundKey)
	}
	return nil
}

// MarkUnsilenced clears silence on an active group member. It returns the not-found error when no active row matched.
func (r *MemberGroup) MarkUnsilenced(ctx context.Context, memberID id.Member) error {
	res := r.db.GORM(ctx).Model(&model.MemberGroup{}).
		Where("member_id = ? AND left_at IS NULL", memberID).
		Updates(map[string]any{
			"is_silenced":    false,
			"silenced_until": nil,
		})
	if res.Error != nil {
		return dbutil.ClassifyError(ctx, res.Error)
	}
	if res.RowsAffected == 0 {
		return errcore.New(ctx, errs.MemberNotFoundKey)
	}
	return nil
}
