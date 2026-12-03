package repository

import (
	"context"

	"github.com/a-bazrkar/love-backend-go/internal/model"
	"github.com/a-bazrkar/love-backend-go/internal/packages/database"
	"gorm.io/gorm/clause"
)

type MessageText struct {
	db *database.DB
}

func NewMessageText(db *database.DB) *MessageText {
	return &MessageText{db: db}
}

func (r *MessageText) Create(ctx context.Context, row *model.TextMessage) error {
	return r.db.GORM(ctx).Omit(clause.Associations).Create(row).Error
}

func (r *MessageText) Get(ctx context.Context, messageID int64) (model.TextMessage, error) {
	var row model.TextMessage
	err := r.db.GORM(ctx).Where("message_id = ?", messageID).First(&row).Error
	return row, err
}

func (r *MessageText) Update(ctx context.Context, messageID int64, content *string, editedAt int64) error {
	return r.db.GORM(ctx).Model(&model.TextMessage{}).Where("message_id = ?", messageID).Updates(map[string]any{
		"content":   content,
		"edited_at": editedAt,
	}).Error
}
