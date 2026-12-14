package repository

import (
	"context"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/ids"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/model"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/database"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/repository/dbutil"
)

// MessageTextMention persists text message mentions.
type MessageTextMention struct {
	db *database.DB
}

// NewMessageTextMention constructs a MessageTextMention repository.
func NewMessageTextMention(db *database.DB) *MessageTextMention {
	return &MessageTextMention{db: db}
}

// CreateMany inserts mention rows and returns the stored rows.
func (r *MessageTextMention) CreateMany(ctx context.Context, rows []model.MessageTextMention) ([]model.MessageTextMention, error) {
	return dbutil.CreateMany(ctx, r.db, rows)
}

// ListByTextMessage lists mentions for a text message.
func (r *MessageTextMention) ListByTextMessage(ctx context.Context, textMessageID ids.Message) ([]model.MessageTextMention, error) {
	var mentions []model.MessageTextMention
	err := r.db.GORM(ctx).Where("message_text_id = ?", textMessageID).Find(&mentions).Error
	if err != nil {
		return nil, dbutil.ClassifyError(ctx, err)
	}

	return mentions, nil
}

// ListByTextMessageIDs lists mentions for the given text message ids.
func (r *MessageTextMention) ListByTextMessageIDs(ctx context.Context, textMessageIDs []ids.Message) ([]model.MessageTextMention, error) {
	var mentions []model.MessageTextMention
	err := r.db.GORM(ctx).Where("message_text_id IN ?", textMessageIDs).Find(&mentions).Error
	if err != nil {
		return nil, dbutil.ClassifyError(ctx, err)
	}

	return mentions, nil
}

// ListByUser lists the newest mentions for a user.
func (r *MessageTextMention) ListByUser(ctx context.Context, userID ids.User, limit int) ([]model.MessageTextMention, error) {
	var mentions []model.MessageTextMention
	err := r.db.GORM(ctx).
		Where("user_id = ?", userID).
		Order("message_text_id DESC").
		Limit(limit).
		Find(&mentions).Error
	if err != nil {
		return nil, dbutil.ClassifyError(ctx, err)
	}

	return mentions, nil
}

// ListByUserBefore lists mentions for a user with message_text_id less than beforeTextMessageID.
func (r *MessageTextMention) ListByUserBefore(ctx context.Context, userID ids.User, beforeTextMessageID ids.Message, limit int) ([]model.MessageTextMention, error) {
	var mentions []model.MessageTextMention
	err := r.db.GORM(ctx).
		Where("user_id = ? AND message_text_id < ?", userID, beforeTextMessageID).
		Order("message_text_id DESC").
		Limit(limit).
		Find(&mentions).Error
	if err != nil {
		return nil, dbutil.ClassifyError(ctx, err)
	}

	return mentions, nil
}

// DeleteByMessage deletes every mention for a text message.
func (r *MessageTextMention) DeleteByMessage(ctx context.Context, textMessageID ids.Message) error {
	err := r.db.GORM(ctx).Where("message_text_id = ?", textMessageID).Delete(&model.MessageTextMention{}).Error
	if err != nil {
		return dbutil.ClassifyError(ctx, err)
	}

	return nil
}
