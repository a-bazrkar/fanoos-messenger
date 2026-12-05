package repository

import (
	"context"

	"github.com/a-bazrkar/love-backend-go/internal/model"
	"github.com/a-bazrkar/love-backend-go/internal/packages/database"
)

type MessageTextMention struct {
	db *database.DB
}

func NewMessageTextMention(db *database.DB) *MessageTextMention {
	return &MessageTextMention{db: db}
}

func (r *MessageTextMention) CreateMany(ctx context.Context, rows []model.MessageTextMention) ([]model.MessageTextMention, error) {
	return createMany(ctx, r.db, rows)
}

func (r *MessageTextMention) ListByTextMessage(ctx context.Context, textMessageID int64) ([]model.MessageTextMention, error) {
	var rows []model.MessageTextMention
	err := r.db.GORM(ctx).Where("message_text_id = ?", textMessageID).Find(&rows).Error
	return rows, dbErr(ctx, err)
}

func (r *MessageTextMention) ListByTextMessageIDs(ctx context.Context, textMessageIDs []int64) ([]model.MessageTextMention, error) {
	if len(textMessageIDs) == 0 {
		return nil, nil
	}
	var rows []model.MessageTextMention
	err := r.db.GORM(ctx).Where("message_text_id IN ?", textMessageIDs).Find(&rows).Error
	return rows, dbErr(ctx, err)
}

func (r *MessageTextMention) ListByUser(ctx context.Context, userID, beforeTextMessageID int64, limit int) ([]model.MessageTextMention, error) {
	q := r.db.GORM(ctx).Where("user_id = ?", userID)
	if beforeTextMessageID > 0 {
		q = q.Where("message_text_id < ?", beforeTextMessageID)
	}
	var rows []model.MessageTextMention
	err := q.Order("message_text_id DESC").Limit(limit).Find(&rows).Error
	return rows, dbErr(ctx, err)
}

func (r *MessageTextMention) DeleteByMessage(ctx context.Context, textMessageID int64) error {
	err := r.db.GORM(ctx).Where("message_text_id = ?", textMessageID).Delete(&model.MessageTextMention{}).Error
	return dbErr(ctx, err)
}
