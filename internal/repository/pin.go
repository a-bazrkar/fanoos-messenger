package repository

import (
	"context"

	"github.com/a-bazrkar/love-backend-go/internal/model"
	"github.com/a-bazrkar/love-backend-go/internal/packages/database"
)

type Pin struct {
	db *database.DB
}

func NewPin(db *database.DB) *Pin {
	return &Pin{db: db}
}

func (r *Pin) Create(ctx context.Context, row *model.PinnedMessage) (model.PinnedMessage, error) {
	return createOne(ctx, r.db, row)
}

func (r *Pin) Get(ctx context.Context, conversationID, messageID int64) (model.PinnedMessage, error) {
	var row model.PinnedMessage
	err := r.db.GORM(ctx).
		Where("conversation_id = ? AND message_id = ?", conversationID, messageID).
		First(&row).Error
	if err != nil {
		return model.PinnedMessage{}, dbErr(ctx, err)
	}
	return row, nil
}

func (r *Pin) ListByConversation(ctx context.Context, conversationID int64) ([]model.PinnedMessage, error) {
	var rows []model.PinnedMessage
	err := r.db.GORM(ctx).
		Where("conversation_id = ?", conversationID).
		Order("pinned_at, message_id").
		Find(&rows).Error
	return rows, dbErr(ctx, err)
}

func (r *Pin) Delete(ctx context.Context, conversationID, messageID int64) error {
	err := r.db.GORM(ctx).
		Where("conversation_id = ? AND message_id = ?", conversationID, messageID).
		Delete(&model.PinnedMessage{}).Error
	return dbErr(ctx, err)
}
