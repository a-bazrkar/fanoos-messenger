package repository

import (
	"context"

	"github.com/a-bazrkar/love-backend-go/internal/model"
	"github.com/a-bazrkar/love-backend-go/internal/packages/database"
	"gorm.io/gorm/clause"
)

type MemberDirect struct {
	db *database.DB
}

func NewMemberDirect(db *database.DB) *MemberDirect {
	return &MemberDirect{db: db}
}

func (r *MemberDirect) Create(ctx context.Context, row *model.DirectMember) error {
	return r.db.GORM(ctx).Omit(clause.Associations).Create(row).Error
}

func (r *MemberDirect) Get(ctx context.Context, memberID int64) (model.DirectMember, error) {
	var row model.DirectMember
	err := r.db.GORM(ctx).Where("member_id = ?", memberID).First(&row).Error
	return row, err
}

func (r *MemberDirect) SetClosed(ctx context.Context, memberID int64, closed bool) error {
	return r.db.GORM(ctx).Model(&model.DirectMember{}).Where("member_id = ?", memberID).
		Update("has_closed", closed).Error
}

func (r *MemberDirect) SetMuted(ctx context.Context, memberID int64, muted bool) error {
	return r.db.GORM(ctx).Model(&model.DirectMember{}).Where("member_id = ?", memberID).
		Update("has_muted", muted).Error
}
