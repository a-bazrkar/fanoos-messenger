package repository

import (
	"context"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/ids"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/model"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/database"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/repository/dbutil"
)

// MessageTextMemberDelete persists per-member text message deletes.
type MessageTextMemberDelete struct {
	db *database.DB
}

// NewMessageTextMemberDelete constructs a MessageTextMemberDelete repository.
func NewMessageTextMemberDelete(db *database.DB) *MessageTextMemberDelete {
	return &MessageTextMemberDelete{db: db}
}

// Create inserts a per-member delete marker and returns the stored row.
func (r *MessageTextMemberDelete) Create(ctx context.Context, row *model.MessageTextMemberDelete) (model.MessageTextMemberDelete, error) {
	return dbutil.CreateOne(ctx, r.db, row)
}

// Get loads a per-member delete marker for a text message and member.
func (r *MessageTextMemberDelete) Get(ctx context.Context, messageTextID ids.Message, memberID ids.Member) (model.MessageTextMemberDelete, error) {
	var deletion model.MessageTextMemberDelete
	err := r.db.GORM(ctx).
		Where("message_text_id = ? AND member_id = ?", messageTextID, memberID).
		First(&deletion).Error
	if err != nil {
		return model.MessageTextMemberDelete{}, dbutil.ClassifyError(ctx, err)
	}

	return deletion, nil
}

// ListByMember lists delete markers for a member ordered by text message id.
func (r *MessageTextMemberDelete) ListByMember(ctx context.Context, memberID ids.Member) ([]model.MessageTextMemberDelete, error) {
	var deletions []model.MessageTextMemberDelete
	err := r.db.GORM(ctx).
		Where("member_id = ?", memberID).
		Order("message_text_id").
		Find(&deletions).Error
	if err != nil {
		return nil, dbutil.ClassifyError(ctx, err)
	}

	return deletions, nil
}

// ListByMemberAndMessageTextIDs lists delete markers for a member among given text message ids.
func (r *MessageTextMemberDelete) ListByMemberAndMessageTextIDs(ctx context.Context, memberID ids.Member, messageTextIDs []ids.Message) ([]model.MessageTextMemberDelete, error) {
	var deletions []model.MessageTextMemberDelete
	err := r.db.GORM(ctx).
		Where("member_id = ? AND message_text_id IN ?", memberID, messageTextIDs).
		Find(&deletions).Error
	if err != nil {
		return nil, dbutil.ClassifyError(ctx, err)
	}

	return deletions, nil
}

// Delete hard-deletes a per-member delete marker for a pair.
func (r *MessageTextMemberDelete) Delete(ctx context.Context, messageTextID ids.Message, memberID ids.Member) error {
	err := r.db.GORM(ctx).
		Where("message_text_id = ? AND member_id = ?", messageTextID, memberID).
		Delete(&model.MessageTextMemberDelete{}).Error
	if err != nil {
		return dbutil.ClassifyError(ctx, err)
	}

	return nil
}

// DeleteByMessage hard-deletes every per-member delete marker for a text message.
func (r *MessageTextMemberDelete) DeleteByMessage(ctx context.Context, messageTextID ids.Message) error {
	err := r.db.GORM(ctx).
		Where("message_text_id = ?", messageTextID).
		Delete(&model.MessageTextMemberDelete{}).Error
	if err != nil {
		return dbutil.ClassifyError(ctx, err)
	}

	return nil
}
