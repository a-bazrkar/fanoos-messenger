package repository

import (
	"context"

	"github.com/a-bazrkar/love-backend-go/internal/errs"
	"github.com/a-bazrkar/love-backend-go/internal/model"
	"github.com/a-bazrkar/love-backend-go/internal/packages/database"
)

type MessageText struct {
	db *database.DB
}

func NewMessageText(db *database.DB) *MessageText {
	return &MessageText{db: db}
}

func (r *MessageText) Create(ctx context.Context, row *model.MessageText) (model.MessageText, error) {
	return createOne(ctx, r.db, row)
}

func (r *MessageText) Get(ctx context.Context, messageID int64) (model.MessageText, error) {
	var row model.MessageText
	err := r.db.GORM(ctx).Where("message_id = ?", messageID).First(&row).Error
	if err != nil {
		return model.MessageText{}, notFound(ctx, err, errs.MessageNotFoundKey)
	}
	return row, nil
}

func (r *MessageText) GetByMessageIDs(ctx context.Context, messageIDs []int64) ([]model.MessageText, error) {
	if len(messageIDs) == 0 {
		return nil, nil
	}
	var rows []model.MessageText
	err := r.db.GORM(ctx).Where("message_id IN ?", messageIDs).Find(&rows).Error
	return rows, dbErr(ctx, err)
}

func (r *MessageText) Update(ctx context.Context, messageID int64, content *string, editedAt int64) error {
	err := r.db.GORM(ctx).Model(&model.MessageText{}).Where("message_id = ?", messageID).Updates(map[string]any{
		"content":   content,
		"edited_at": editedAt,
	}).Error
	return dbErr(ctx, err)
}
