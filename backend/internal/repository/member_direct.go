package repository

import (
	"context"
	"errors"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/ids"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/errs"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/model"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/database"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/errcore"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/repository/dbutil"
	"gorm.io/gorm"
)

// MemberDirect persists direct-chat membership metadata.
type MemberDirect struct {
	db *database.DB
}

// NewMemberDirect constructs a MemberDirect repository.
func NewMemberDirect(db *database.DB) *MemberDirect {
	return &MemberDirect{db: db}
}

// Create inserts direct membership metadata and returns the stored row.
func (r *MemberDirect) Create(ctx context.Context, row *model.MemberDirect) (model.MemberDirect, error) {
	return dbutil.CreateOne(ctx, r.db, row)
}

// Get loads direct membership metadata by member id.
func (r *MemberDirect) Get(ctx context.Context, memberID ids.Member) (model.MemberDirect, error) {
	var memberDirect model.MemberDirect
	err := r.db.GORM(ctx).Where("member_id = ?", memberID).First(&memberDirect).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return model.MemberDirect{}, errcore.New(ctx, errs.MemberNotFoundKey)
		}
		return model.MemberDirect{}, dbutil.ClassifyError(ctx, err)
	}

	return memberDirect, nil
}

// ListByMemberIDs lists direct membership rows for the given member ids.
func (r *MemberDirect) ListByMemberIDs(ctx context.Context, memberIDs []ids.Member) ([]model.MemberDirect, error) {
	var memberDirects []model.MemberDirect
	err := r.db.GORM(ctx).Where("member_id IN ?", memberIDs).Find(&memberDirects).Error
	if err != nil {
		return nil, dbutil.ClassifyError(ctx, err)
	}

	return memberDirects, nil
}

// SetClosed updates closed state and returns the reloaded row.
func (r *MemberDirect) SetClosed(ctx context.Context, memberID ids.Member, closed bool) (model.MemberDirect, error) {
	err := r.db.GORM(ctx).Model(&model.MemberDirect{}).Where("member_id = ?", memberID).
		Update("is_closed", closed).Error
	if err != nil {
		return model.MemberDirect{}, dbutil.ClassifyError(ctx, err)
	}
	return r.Get(ctx, memberID)
}

// SetMuted updates muted state and returns the reloaded row.
func (r *MemberDirect) SetMuted(ctx context.Context, memberID ids.Member, muted bool) (model.MemberDirect, error) {
	err := r.db.GORM(ctx).Model(&model.MemberDirect{}).Where("member_id = ?", memberID).
		Update("is_muted", muted).Error
	if err != nil {
		return model.MemberDirect{}, dbutil.ClassifyError(ctx, err)
	}
	return r.Get(ctx, memberID)
}
