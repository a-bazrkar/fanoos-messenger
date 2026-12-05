package repository

import (
	"context"

	"github.com/a-bazrkar/love-backend-go/internal/model"
	"github.com/a-bazrkar/love-backend-go/internal/packages/database"
)

type MemberGroup struct {
	db *database.DB
}

func NewMemberGroup(db *database.DB) *MemberGroup {
	return &MemberGroup{db: db}
}

func (r *MemberGroup) Create(ctx context.Context, row *model.GroupMember) (model.GroupMember, error) {
	return createOne(ctx, r.db, row)
}

func (r *MemberGroup) CreateMany(ctx context.Context, rows []model.GroupMember) ([]model.GroupMember, error) {
	return createMany(ctx, r.db, rows)
}

func (r *MemberGroup) Get(ctx context.Context, memberID int64) (model.GroupMember, error) {
	var row model.GroupMember
	err := r.db.GORM(ctx).Where("member_id = ?", memberID).First(&row).Error
	if err != nil {
		return model.GroupMember{}, dbErr(ctx, err)
	}
	return row, nil
}

func (r *MemberGroup) ListByMemberIDs(ctx context.Context, memberIDs []int64) ([]model.GroupMember, error) {
	if len(memberIDs) == 0 {
		return nil, nil
	}
	var rows []model.GroupMember
	err := r.db.GORM(ctx).Where("member_id IN ?", memberIDs).Find(&rows).Error
	return rows, dbErr(ctx, err)
}

func (r *MemberGroup) SetRole(ctx context.Context, memberID int64, role string) error {
	err := r.db.GORM(ctx).Model(&model.GroupMember{}).Where("member_id = ?", memberID).
		Update("role", role).Error
	return dbErr(ctx, err)
}

func (r *MemberGroup) SetNotification(ctx context.Context, memberID int64, level string) error {
	err := r.db.GORM(ctx).Model(&model.GroupMember{}).Where("member_id = ?", memberID).
		Update("notification_level", level).Error
	return dbErr(ctx, err)
}

func (r *MemberGroup) SetNotificationsMutedUntil(ctx context.Context, memberID int64, until *int64) error {
	err := r.db.GORM(ctx).Model(&model.GroupMember{}).Where("member_id = ?", memberID).
		Update("notifications_muted_until", until).Error
	return dbErr(ctx, err)
}

func (r *MemberGroup) SetLeft(ctx context.Context, memberID int64, leftAt *int64, reason *string) error {
	err := r.db.GORM(ctx).Model(&model.GroupMember{}).Where("member_id = ?", memberID).
		Updates(map[string]any{
			"left_at":     leftAt,
			"left_reason": reason,
		}).Error
	return dbErr(ctx, err)
}

func (r *MemberGroup) SetMemberMuted(ctx context.Context, memberID int64, muted bool, until *int64) error {
	if !muted {
		until = nil
	}
	err := r.db.GORM(ctx).Model(&model.GroupMember{}).Where("member_id = ?", memberID).
		Updates(map[string]any{
			"is_member_muted":    muted,
			"member_muted_until": until,
		}).Error
	return dbErr(ctx, err)
}
