package repository

import (
	"context"
	"errors"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/id"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/errs"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/model"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/database"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/errcore"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/repository/dbutil"
	"gorm.io/gorm"
)

// MemberMessageDelete persists per-member message deletes.
type MemberMessageDelete struct {
	db *database.DB
}

// NewMemberMessageDelete constructs a MemberMessageDelete repository.
func NewMemberMessageDelete(db *database.DB) *MemberMessageDelete {
	return &MemberMessageDelete{db: db}
}

// Create inserts a per-member delete marker and returns the stored row.
func (r *MemberMessageDelete) Create(ctx context.Context, row *model.MemberMessageDelete) (model.MemberMessageDelete, error) {
	return dbutil.CreateOne(ctx, r.db, row)
}

// Get loads a per-member delete marker for a message and member.
func (r *MemberMessageDelete) Get(ctx context.Context, messageID id.Message, memberID id.Member) (model.MemberMessageDelete, error) {
	var deletion model.MemberMessageDelete
	err := r.db.GORM(ctx).
		Where("message_id = ? AND member_id = ?", messageID, memberID).
		First(&deletion).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return model.MemberMessageDelete{}, errcore.New(ctx, errs.MessageNotFoundKey)
		}
		return model.MemberMessageDelete{}, dbutil.ClassifyError(ctx, err)
	}

	return deletion, nil
}

// ListByMember lists delete markers for a member ordered by message id.
func (r *MemberMessageDelete) ListByMember(ctx context.Context, memberID id.Member) ([]model.MemberMessageDelete, error) {
	var deletions []model.MemberMessageDelete
	err := r.db.GORM(ctx).
		Where("member_id = ?", memberID).
		Order("message_id").
		Find(&deletions).Error
	if err != nil {
		return nil, dbutil.ClassifyError(ctx, err)
	}

	return deletions, nil
}

// ListByMemberAndMessageIDs lists delete markers for a member among given message id.
func (r *MemberMessageDelete) ListByMemberAndMessageIDs(ctx context.Context, memberID id.Member, messageIDs []id.Message) ([]model.MemberMessageDelete, error) {
	var deletions []model.MemberMessageDelete
	err := r.db.GORM(ctx).
		Where("member_id = ? AND message_id IN ?", memberID, messageIDs).
		Find(&deletions).Error
	if err != nil {
		return nil, dbutil.ClassifyError(ctx, err)
	}

	return deletions, nil
}

// Delete hard-deletes a per-member delete marker for a pair.
func (r *MemberMessageDelete) Delete(ctx context.Context, messageID id.Message, memberID id.Member) error {
	err := r.db.GORM(ctx).
		Where("message_id = ? AND member_id = ?", messageID, memberID).
		Delete(&model.MemberMessageDelete{}).Error
	if err != nil {
		return dbutil.ClassifyError(ctx, err)
	}

	return nil
}

// DeleteByMessage hard-deletes every per-member delete marker for a message.
func (r *MemberMessageDelete) DeleteByMessage(ctx context.Context, messageID id.Message) error {
	err := r.db.GORM(ctx).
		Where("message_id = ?", messageID).
		Delete(&model.MemberMessageDelete{}).Error
	if err != nil {
		return dbutil.ClassifyError(ctx, err)
	}

	return nil
}
