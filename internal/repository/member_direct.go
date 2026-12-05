package repository

import (
	"context"

	"github.com/a-bazrkar/love-backend-go/internal/errs"
	"github.com/a-bazrkar/love-backend-go/internal/model"
	"github.com/a-bazrkar/love-backend-go/internal/packages/database"
)

type MemberDirect struct {
	db *database.DB
}

func NewMemberDirect(db *database.DB) *MemberDirect {
	return &MemberDirect{db: db}
}

func (r *MemberDirect) Create(ctx context.Context, row *model.MemberDirect) (model.MemberDirect, error) {
	return createOne(ctx, r.db, row)
}

func (r *MemberDirect) Get(ctx context.Context, memberID int64) (model.MemberDirect, error) {
	var row model.MemberDirect
	err := r.db.GORM(ctx).Where("member_id = ?", memberID).First(&row).Error
	if err != nil {
		return model.MemberDirect{}, notFound(ctx, err, errs.MemberNotFoundKey)
	}
	return row, nil
}

func (r *MemberDirect) ListByMemberIDs(ctx context.Context, memberIDs []int64) ([]model.MemberDirect, error) {
	if len(memberIDs) == 0 {
		return nil, nil
	}
	var rows []model.MemberDirect
	err := r.db.GORM(ctx).Where("member_id IN ?", memberIDs).Find(&rows).Error
	return rows, dbErr(ctx, err)
}

func (r *MemberDirect) SetClosed(ctx context.Context, memberID int64, closed bool) error {
	err := r.db.GORM(ctx).Model(&model.MemberDirect{}).Where("member_id = ?", memberID).
		Update("is_closed", closed).Error
	return dbErr(ctx, err)
}

func (r *MemberDirect) SetMuted(ctx context.Context, memberID int64, muted bool) error {
	err := r.db.GORM(ctx).Model(&model.MemberDirect{}).Where("member_id = ?", memberID).
		Update("is_muted", muted).Error
	return dbErr(ctx, err)
}
