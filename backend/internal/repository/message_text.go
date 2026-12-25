package repository

import (
	"context"
	"errors"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/id"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/timer"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/errs"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/model"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/database"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/errcore"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/repository/dbutil"
	"gorm.io/gorm"
)

// MessageText persists text message payloads.
type MessageText struct {
	db *database.DB
}

// NewMessageText constructs a MessageText repository.
func NewMessageText(db *database.DB) *MessageText {
	return &MessageText{db: db}
}

// Create inserts a text payload and returns the stored row.
func (r *MessageText) Create(ctx context.Context, row *model.MessageText) (model.MessageText, error) {
	return dbutil.CreateOne(ctx, r.db, row)
}

// Get loads the text payload for a message id.
func (r *MessageText) Get(ctx context.Context, messageID id.Message) (model.MessageText, error) {
	var text model.MessageText
	err := r.db.GORM(ctx).Where("message_id = ?", messageID).First(&text).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return model.MessageText{}, errcore.New(ctx, errs.MessageNotFoundKey)
		}
		return model.MessageText{}, dbutil.ClassifyError(ctx, err)
	}

	return text, nil
}

// GetByMessageIDs loads text payloads for the given message id.
func (r *MessageText) GetByMessageIDs(ctx context.Context, messageIDs []id.Message) ([]model.MessageText, error) {
	var texts []model.MessageText
	err := r.db.GORM(ctx).Where("message_id IN ?", messageIDs).Find(&texts).Error
	if err != nil {
		return nil, dbutil.ClassifyError(ctx, err)
	}

	return texts, nil
}

// Update edits a text message. It returns the not-found error when no text row matched.
func (r *MessageText) Update(ctx context.Context, messageID id.Message, content *string, editedAt timer.Millis) error {
	res := r.db.GORM(ctx).Model(&model.MessageText{}).Where("message_id = ?", messageID).Updates(map[string]any{
		"content":   content,
		"edited_at": editedAt,
	})
	if res.Error != nil {
		return dbutil.ClassifyError(ctx, res.Error)
	}
	if res.RowsAffected == 0 {
		return errcore.New(ctx, errs.MessageNotFoundKey)
	}
	return nil
}
