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

// MessageTextPin persists pinned text messages.
type MessageTextPin struct {
	db *database.DB
}

// NewMessageTextPin constructs a MessageTextPin repository.
func NewMessageTextPin(db *database.DB) *MessageTextPin {
	return &MessageTextPin{db: db}
}

// Create inserts a pin and returns the stored row.
func (r *MessageTextPin) Create(ctx context.Context, row *model.MessageTextPin) (model.MessageTextPin, error) {
	return dbutil.CreateOne(ctx, r.db, row)
}

// Get loads a pin for a conversation and text message.
func (r *MessageTextPin) Get(ctx context.Context, conversationID id.Conversation, textMessageID id.Message) (model.MessageTextPin, error) {
	var pin model.MessageTextPin
	err := r.db.GORM(ctx).
		Where("conversation_id = ? AND message_text_id = ?", conversationID, textMessageID).
		First(&pin).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return model.MessageTextPin{}, errcore.New(ctx, errs.MessageNotFoundKey)
		}
		return model.MessageTextPin{}, dbutil.ClassifyError(ctx, err)
	}

	return pin, nil
}

// ListByConversation lists pins in a conversation ordered by pin time.
func (r *MessageTextPin) ListByConversation(ctx context.Context, conversationID id.Conversation) ([]model.MessageTextPin, error) {
	var pins []model.MessageTextPin
	err := r.db.GORM(ctx).
		Where("conversation_id = ?", conversationID).
		Order("pinned_at, message_text_id").
		Find(&pins).Error
	if err != nil {
		return nil, dbutil.ClassifyError(ctx, err)
	}

	return pins, nil
}

// Delete hard-deletes a pin for a conversation and text message.
func (r *MessageTextPin) Delete(ctx context.Context, conversationID id.Conversation, textMessageID id.Message) error {
	err := r.db.GORM(ctx).
		Where("conversation_id = ? AND message_text_id = ?", conversationID, textMessageID).
		Delete(&model.MessageTextPin{}).Error
	if err != nil {
		return dbutil.ClassifyError(ctx, err)
	}

	return nil
}
