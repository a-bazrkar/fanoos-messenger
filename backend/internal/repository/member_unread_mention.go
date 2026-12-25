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

// MemberUnreadMention persists per-member unread mention rows.
type MemberUnreadMention struct {
	db *database.DB
}

// NewMemberUnreadMention constructs a MemberUnreadMention repository.
func NewMemberUnreadMention(db *database.DB) *MemberUnreadMention {
	return &MemberUnreadMention{db: db}
}

// Create inserts an unread mention and returns the stored row.
func (r *MemberUnreadMention) Create(ctx context.Context, row *model.MemberUnreadMention) (model.MemberUnreadMention, error) {
	return dbutil.CreateOne(ctx, r.db, row)
}

// CreateMany inserts unread mentions and returns the stored rows.
func (r *MemberUnreadMention) CreateMany(ctx context.Context, rows []model.MemberUnreadMention) ([]model.MemberUnreadMention, error) {
	return dbutil.CreateMany(ctx, r.db, rows)
}

// Get loads an unread mention for a member and message.
func (r *MemberUnreadMention) Get(ctx context.Context, memberID id.Member, messageID id.Message) (model.MemberUnreadMention, error) {
	var mention model.MemberUnreadMention
	err := r.db.GORM(ctx).
		Where("member_id = ? AND message_id = ?", memberID, messageID).
		First(&mention).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return model.MemberUnreadMention{}, errcore.New(ctx, errs.MessageNotFoundKey)
		}
		return model.MemberUnreadMention{}, dbutil.ClassifyError(ctx, err)
	}

	return mention, nil
}

// ListByMember lists unread mentions for a member ordered by message id.
func (r *MemberUnreadMention) ListByMember(ctx context.Context, memberID id.Member) ([]model.MemberUnreadMention, error) {
	var mentions []model.MemberUnreadMention
	err := r.db.GORM(ctx).
		Where("member_id = ?", memberID).
		Order("message_id").
		Find(&mentions).Error
	if err != nil {
		return nil, dbutil.ClassifyError(ctx, err)
	}

	return mentions, nil
}

// ListByMemberAndMessageIDs lists unread mentions for a member among given message id.
func (r *MemberUnreadMention) ListByMemberAndMessageIDs(ctx context.Context, memberID id.Member, messageIDs []id.Message) ([]model.MemberUnreadMention, error) {
	var mentions []model.MemberUnreadMention
	err := r.db.GORM(ctx).
		Where("member_id = ? AND message_id IN ?", memberID, messageIDs).
		Find(&mentions).Error
	if err != nil {
		return nil, dbutil.ClassifyError(ctx, err)
	}

	return mentions, nil
}

// Delete hard-deletes an unread mention for a member and message.
func (r *MemberUnreadMention) Delete(ctx context.Context, memberID id.Member, messageID id.Message) error {
	err := r.db.GORM(ctx).
		Where("member_id = ? AND message_id = ?", memberID, messageID).
		Delete(&model.MemberUnreadMention{}).Error
	if err != nil {
		return dbutil.ClassifyError(ctx, err)
	}

	return nil
}

// DeleteByMember hard-deletes every unread mention for a member.
func (r *MemberUnreadMention) DeleteByMember(ctx context.Context, memberID id.Member) error {
	err := r.db.GORM(ctx).
		Where("member_id = ?", memberID).
		Delete(&model.MemberUnreadMention{}).Error
	if err != nil {
		return dbutil.ClassifyError(ctx, err)
	}

	return nil
}

// DeleteByMessage hard-deletes every unread mention for a message.
func (r *MemberUnreadMention) DeleteByMessage(ctx context.Context, messageID id.Message) error {
	err := r.db.GORM(ctx).
		Where("message_id = ?", messageID).
		Delete(&model.MemberUnreadMention{}).Error
	if err != nil {
		return dbutil.ClassifyError(ctx, err)
	}

	return nil
}
