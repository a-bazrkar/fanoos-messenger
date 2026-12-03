package repository

import (
	"context"

	"github.com/a-bazrkar/love-backend-go/internal/model"
	"github.com/a-bazrkar/love-backend-go/internal/packages/database"
	"gorm.io/gorm/clause"
)

type MessageSystem struct {
	db *database.DB
}

func NewMessageSystem(db *database.DB) *MessageSystem {
	return &MessageSystem{db: db}
}

func (r *MessageSystem) Create(ctx context.Context, row *model.SystemMessage) error {
	return r.db.GORM(ctx).Omit(clause.Associations).Create(row).Error
}

func (r *MessageSystem) Get(ctx context.Context, messageID int64) (model.SystemMessage, error) {
	var row model.SystemMessage
	err := r.db.GORM(ctx).Where("message_id = ?", messageID).First(&row).Error
	return row, err
}
