package repository

import (
	"context"
	"errors"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/ids"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/errs"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/model"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/database"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/errcore"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/repository/dbutil"
	"gorm.io/gorm"
)

// MessageSystem persists system message payloads.
type MessageSystem struct {
	db *database.DB
}

// NewMessageSystem constructs a MessageSystem repository.
func NewMessageSystem(db *database.DB) *MessageSystem {
	return &MessageSystem{db: db}
}

// Create inserts a system payload and returns the stored row.
func (r *MessageSystem) Create(ctx context.Context, row *model.MessageSystem) (model.MessageSystem, error) {
	return dbutil.CreateOne(ctx, r.db, row)
}

// Get loads the system payload for a message id.
func (r *MessageSystem) Get(ctx context.Context, messageID ids.Message) (model.MessageSystem, error) {
	var system model.MessageSystem
	err := r.db.GORM(ctx).Where("message_id = ?", messageID).First(&system).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return model.MessageSystem{}, errcore.New(ctx, errs.MessageNotFoundKey)
		}
		return model.MessageSystem{}, dbutil.ClassifyError(ctx, err)
	}

	return system, nil
}

// GetByMessageIDs loads system payloads for the given message ids.
func (r *MessageSystem) GetByMessageIDs(ctx context.Context, messageIDs []ids.Message) ([]model.MessageSystem, error) {
	var systems []model.MessageSystem
	err := r.db.GORM(ctx).Where("message_id IN ?", messageIDs).Find(&systems).Error
	if err != nil {
		return nil, dbutil.ClassifyError(ctx, err)
	}

	return systems, nil
}
