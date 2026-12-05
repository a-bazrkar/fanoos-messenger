package repository

import (
	"context"

	"github.com/a-bazrkar/love-backend-go/internal/model"
	"github.com/a-bazrkar/love-backend-go/internal/packages/database"
)

type MessageTextPin struct {
	db *database.DB
}

func NewMessageTextPin(db *database.DB) *MessageTextPin {
	return &MessageTextPin{db: db}
}

func (r *MessageTextPin) Create(ctx context.Context, row *model.MessageTextPin) (model.MessageTextPin, error) {
	return createOne(ctx, r.db, row)
}

func (r *MessageTextPin) Get(ctx context.Context, conversationID, textMessageID int64) (model.MessageTextPin, error) {
	var row model.MessageTextPin
	err := r.db.GORM(ctx).
		Where("conversation_id = ? AND message_text_id = ?", conversationID, textMessageID).
		First(&row).Error
	if err != nil {
		return model.MessageTextPin{}, dbErr(ctx, err)
	}
	return row, nil
}

func (r *MessageTextPin) ListByConversation(ctx context.Context, conversationID int64) ([]model.MessageTextPin, error) {
	var rows []model.MessageTextPin
	err := r.db.GORM(ctx).
		Where("conversation_id = ?", conversationID).
		Order("pinned_at, message_text_id").
		Find(&rows).Error
	return rows, dbErr(ctx, err)
}

func (r *MessageTextPin) Delete(ctx context.Context, conversationID, textMessageID int64) error {
	err := r.db.GORM(ctx).
		Where("conversation_id = ? AND message_text_id = ?", conversationID, textMessageID).
		Delete(&model.MessageTextPin{}).Error
	return dbErr(ctx, err)
}
