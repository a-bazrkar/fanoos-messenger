package repository

import (
	"context"

	"github.com/a-bazrkar/love-backend-go/internal/model"
	"github.com/a-bazrkar/love-backend-go/internal/packages/database"
	"gorm.io/gorm/clause"
)

type MemberGroup struct {
	db *database.DB
}

func NewMemberGroup(db *database.DB) *MemberGroup {
	return &MemberGroup{db: db}
}

func (r *MemberGroup) Create(ctx context.Context, row *model.GroupMember) error {
	return r.db.GORM(ctx).Omit(clause.Associations).Create(row).Error
}

func (r *MemberGroup) Get(ctx context.Context, memberID int64) (model.GroupMember, error) {
	var row model.GroupMember
	err := r.db.GORM(ctx).Where("member_id = ?", memberID).First(&row).Error
	return row, err
}

func (r *MemberGroup) SetRole(ctx context.Context, memberID int64, role string) error {
	return r.db.GORM(ctx).Model(&model.GroupMember{}).Where("member_id = ?", memberID).
		Update("role", role).Error
}

func (r *MemberGroup) SetNotification(ctx context.Context, memberID int64, level string) error {
	return r.db.GORM(ctx).Model(&model.GroupMember{}).Where("member_id = ?", memberID).
		Update("notification_level", level).Error
}

func (r *MemberGroup) SetNotificationsMutedUntil(ctx context.Context, memberID int64, until *int64) error {
	return r.db.GORM(ctx).Model(&model.GroupMember{}).Where("member_id = ?", memberID).
		Update("notifications_muted_until", until).Error
}

func (r *MemberGroup) SetLeft(ctx context.Context, memberID int64, leftAt *int64, reason *string) error {
	return r.db.GORM(ctx).Model(&model.GroupMember{}).Where("member_id = ?", memberID).
		Updates(map[string]any{
			"left_at":     leftAt,
			"left_reason": reason,
		}).Error
}

func (r *MemberGroup) SetMemberMuted(ctx context.Context, memberID int64, muted bool, until *int64) error {
	if !muted {
		until = nil
	}
	return r.db.GORM(ctx).Model(&model.GroupMember{}).Where("member_id = ?", memberID).
		Updates(map[string]any{
			"is_member_muted":    muted,
			"member_muted_until": until,
		}).Error
}
