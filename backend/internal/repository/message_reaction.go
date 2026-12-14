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

// MessageReaction persists message reaction rows.
type MessageReaction struct {
	db *database.DB
}

// NewMessageReaction constructs a MessageReaction repository.
func NewMessageReaction(db *database.DB) *MessageReaction {
	return &MessageReaction{db: db}
}

// Create inserts a reaction and returns the stored row.
func (r *MessageReaction) Create(ctx context.Context, row *model.MessageReaction) (model.MessageReaction, error) {
	return dbutil.CreateOne(ctx, r.db, row)
}

// Get loads a reaction for a message, user, and emoji.
func (r *MessageReaction) Get(ctx context.Context, messageID ids.Message, userID ids.User, emoji string) (model.MessageReaction, error) {
	var reaction model.MessageReaction
	err := r.db.GORM(ctx).
		Where("message_id = ? AND user_id = ? AND emoji = ?", messageID, userID, emoji).
		First(&reaction).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return model.MessageReaction{}, errcore.New(ctx, errs.ReactionNotFoundKey)
		}
		return model.MessageReaction{}, dbutil.ClassifyError(ctx, err)
	}

	return reaction, nil
}

// ListByMessage lists all reactions on a message.
func (r *MessageReaction) ListByMessage(ctx context.Context, messageID ids.Message) ([]model.MessageReaction, error) {
	var reactions []model.MessageReaction
	err := r.db.GORM(ctx).Where("message_id = ?", messageID).Find(&reactions).Error
	if err != nil {
		return nil, dbutil.ClassifyError(ctx, err)
	}

	return reactions, nil
}

// ListByMessageIDs lists reactions for the given message ids.
func (r *MessageReaction) ListByMessageIDs(ctx context.Context, messageIDs []ids.Message) ([]model.MessageReaction, error) {
	var reactions []model.MessageReaction
	err := r.db.GORM(ctx).Where("message_id IN ?", messageIDs).Find(&reactions).Error
	if err != nil {
		return nil, dbutil.ClassifyError(ctx, err)
	}

	return reactions, nil
}

// Delete hard-deletes a reaction for a message, user, and emoji.
func (r *MessageReaction) Delete(ctx context.Context, messageID ids.Message, userID ids.User, emoji string) error {
	err := r.db.GORM(ctx).
		Where("message_id = ? AND user_id = ? AND emoji = ?", messageID, userID, emoji).
		Delete(&model.MessageReaction{}).Error
	if err != nil {
		return dbutil.ClassifyError(ctx, err)
	}

	return nil
}
