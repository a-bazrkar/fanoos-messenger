package repository

import (
	"context"

	"github.com/a-bazrkar/love-backend-go/internal/model"
	"github.com/a-bazrkar/love-backend-go/internal/packages/database"
)

type MessageSystem struct {
	db *database.DB
}

func NewMessageSystem(db *database.DB) *MessageSystem {
	return &MessageSystem{db: db}
}

func (r *MessageSystem) Create(ctx context.Context, row *model.SystemMessage) (model.SystemMessage, error) {
	return createOne(ctx, r.db, row)
}

func (r *MessageSystem) Get(ctx context.Context, messageID int64) (model.SystemMessage, error) {
	var row model.SystemMessage
	err := r.db.GORM(ctx).Where("message_id = ?", messageID).First(&row).Error
	if err != nil {
		return model.SystemMessage{}, dbErr(ctx, err)
	}
	return row, nil
}

func (r *MessageSystem) GetByMessageIDs(ctx context.Context, messageIDs []int64) ([]model.SystemMessage, error) {
	if len(messageIDs) == 0 {
		return nil, nil
	}
	var rows []model.SystemMessage
	err := r.db.GORM(ctx).Where("message_id IN ?", messageIDs).Find(&rows).Error
	return rows, dbErr(ctx, err)
}
