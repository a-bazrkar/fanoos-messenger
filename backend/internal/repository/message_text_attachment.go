package repository

import (
	"context"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/ids"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/model"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/database"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/repository/dbutil"
)

// MessageTextAttachment persists text message attachments.
type MessageTextAttachment struct {
	db *database.DB
}

// NewMessageTextAttachment constructs a MessageTextAttachment repository.
func NewMessageTextAttachment(db *database.DB) *MessageTextAttachment {
	return &MessageTextAttachment{db: db}
}

// Create inserts an attachment and returns the stored row.
func (r *MessageTextAttachment) Create(ctx context.Context, row *model.MessageTextAttachment) (model.MessageTextAttachment, error) {
	return dbutil.CreateOne(ctx, r.db, row)
}

// CreateMany inserts attachments and returns the stored rows.
func (r *MessageTextAttachment) CreateMany(ctx context.Context, rows []model.MessageTextAttachment) ([]model.MessageTextAttachment, error) {
	return dbutil.CreateMany(ctx, r.db, rows)
}

// ListByTextMessage lists attachments for a text message ordered by position.
func (r *MessageTextAttachment) ListByTextMessage(ctx context.Context, textMessageID ids.Message) ([]model.MessageTextAttachment, error) {
	var attachments []model.MessageTextAttachment
	err := r.db.GORM(ctx).Where("message_text_id = ?", textMessageID).Order("position").Find(&attachments).Error
	if err != nil {
		return nil, dbutil.ClassifyError(ctx, err)
	}

	return attachments, nil
}

// ListByTextMessageIDs lists attachments for the given text message ids.
func (r *MessageTextAttachment) ListByTextMessageIDs(ctx context.Context, textMessageIDs []ids.Message) ([]model.MessageTextAttachment, error) {
	var attachments []model.MessageTextAttachment
	err := r.db.GORM(ctx).Where("message_text_id IN ?", textMessageIDs).Find(&attachments).Error
	if err != nil {
		return nil, dbutil.ClassifyError(ctx, err)
	}

	return attachments, nil
}

// ListByFile lists attachment rows that reference a file.
func (r *MessageTextAttachment) ListByFile(ctx context.Context, fileID ids.File) ([]model.MessageTextAttachment, error) {
	var attachments []model.MessageTextAttachment
	err := r.db.GORM(ctx).Where("file_id = ?", fileID).Find(&attachments).Error
	if err != nil {
		return nil, dbutil.ClassifyError(ctx, err)
	}

	return attachments, nil
}

// Delete hard-deletes the attachment linking a text message and file.
func (r *MessageTextAttachment) Delete(ctx context.Context, textMessageID ids.Message, fileID ids.File) error {
	err := r.db.GORM(ctx).
		Where("message_text_id = ? AND file_id = ?", textMessageID, fileID).
		Delete(&model.MessageTextAttachment{}).Error
	if err != nil {
		return dbutil.ClassifyError(ctx, err)
	}

	return nil
}

// DeleteByMessage hard-deletes every attachment for a text message.
func (r *MessageTextAttachment) DeleteByMessage(ctx context.Context, textMessageID ids.Message) error {
	err := r.db.GORM(ctx).Where("message_text_id = ?", textMessageID).Delete(&model.MessageTextAttachment{}).Error
	if err != nil {
		return dbutil.ClassifyError(ctx, err)
	}

	return nil
}
