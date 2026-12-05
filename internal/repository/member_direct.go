package repository

import (
	"context"

	"github.com/a-bazrkar/love-backend-go/internal/model"
	"github.com/a-bazrkar/love-backend-go/internal/packages/database"
)

type MemberDirect struct {
	db *database.DB
}

func NewMemberDirect(db *database.DB) *MemberDirect {
	return &MemberDirect{db: db}
}

func (r *MemberDirect) Create(ctx context.Context, row *model.DirectMember) (model.DirectMember, error) {
	return createOne(ctx, r.db, row)
}

func (r *MemberDirect) Get(ctx context.Context, memberID int64) (model.DirectMember, error) {
	var row model.DirectMember
	err := r.db.GORM(ctx).Where("member_id = ?", memberID).First(&row).Error
	if err != nil {
		return model.DirectMember{}, dbErr(ctx, err)
	}
	return row, nil
}

func (r *MemberDirect) ListByMemberIDs(ctx context.Context, memberIDs []int64) ([]model.DirectMember, error) {
	if len(memberIDs) == 0 {
		return nil, nil
	}
	var rows []model.DirectMember
	err := r.db.GORM(ctx).Where("member_id IN ?", memberIDs).Find(&rows).Error
	return rows, dbErr(ctx, err)
}

func (r *MemberDirect) SetClosed(ctx context.Context, memberID int64, closed bool) error {
	err := r.db.GORM(ctx).Model(&model.DirectMember{}).Where("member_id = ?", memberID).
		Update("has_closed", closed).Error
	return dbErr(ctx, err)
}

func (r *MemberDirect) SetMuted(ctx context.Context, memberID int64, muted bool) error {
	err := r.db.GORM(ctx).Model(&model.DirectMember{}).Where("member_id = ?", memberID).
		Update("has_muted", muted).Error
	return dbErr(ctx, err)
}
