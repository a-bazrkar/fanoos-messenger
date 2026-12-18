package repository

import (
	"context"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/ids"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/model"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/database"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/repository/dbutil"
)

// MessageAttachment persists message attachments.
type MessageAttachment struct {
	db *database.DB
}

// NewMessageAttachment constructs a MessageAttachment repository.
func NewMessageAttachment(db *database.DB) *MessageAttachment {
	return &MessageAttachment{db: db}
}

// Create inserts an attachment and returns the stored row.
func (r *MessageAttachment) Create(ctx context.Context, row *model.MessageAttachment) (model.MessageAttachment, error) {
	return dbutil.CreateOne(ctx, r.db, row)
}

// CreateMany inserts attachments and returns the stored rows.
func (r *MessageAttachment) CreateMany(ctx context.Context, rows []model.MessageAttachment) ([]model.MessageAttachment, error) {
	return dbutil.CreateMany(ctx, r.db, rows)
}

// ListByMessage lists attachments for a message ordered by position.
func (r *MessageAttachment) ListByMessage(ctx context.Context, messageID ids.Message) ([]model.MessageAttachment, error) {
	var attachments []model.MessageAttachment
	err := r.db.GORM(ctx).Where("message_id = ?", messageID).Order("position").Find(&attachments).Error
	if err != nil {
		return nil, dbutil.ClassifyError(ctx, err)
	}

	return attachments, nil
}

// ListByMessageIDs lists attachments for the given message ids.
func (r *MessageAttachment) ListByMessageIDs(ctx context.Context, messageIDs []ids.Message) ([]model.MessageAttachment, error) {
	var attachments []model.MessageAttachment
	err := r.db.GORM(ctx).Where("message_id IN ?", messageIDs).Find(&attachments).Error
	if err != nil {
		return nil, dbutil.ClassifyError(ctx, err)
	}

	return attachments, nil
}

// ListByFile lists attachment rows that reference a file.
func (r *MessageAttachment) ListByFile(ctx context.Context, fileID ids.File) ([]model.MessageAttachment, error) {
	var attachments []model.MessageAttachment
	err := r.db.GORM(ctx).Where("file_id = ?", fileID).Find(&attachments).Error
	if err != nil {
		return nil, dbutil.ClassifyError(ctx, err)
	}

	return attachments, nil
}

// Delete hard-deletes the attachment linking a message and file.
func (r *MessageAttachment) Delete(ctx context.Context, messageID ids.Message, fileID ids.File) error {
	err := r.db.GORM(ctx).
		Where("message_id = ? AND file_id = ?", messageID, fileID).
		Delete(&model.MessageAttachment{}).Error
	if err != nil {
		return dbutil.ClassifyError(ctx, err)
	}

	return nil
}

// DeleteByMessage hard-deletes every attachment for a message.
func (r *MessageAttachment) DeleteByMessage(ctx context.Context, messageID ids.Message) error {
	err := r.db.GORM(ctx).Where("message_id = ?", messageID).Delete(&model.MessageAttachment{}).Error
	if err != nil {
		return dbutil.ClassifyError(ctx, err)
	}

	return nil
}
