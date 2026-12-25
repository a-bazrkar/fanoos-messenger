package repository

import (
	"context"
	"errors"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/id"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/errs"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/model"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/database"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/errcore"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/repository/dbutil"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// MessageReaction persists message reaction rows.
type MessageReaction struct {
	db *database.DB
}

// NewMessageReaction constructs a MessageReaction repository.
func NewMessageReaction(db *database.DB) *MessageReaction {
	return &MessageReaction{db: db}
}

// Upsert inserts a reaction or updates emoji and created_at on a unique-pair conflict.
// GORM writes the stored id onto reaction.
func (r *MessageReaction) Upsert(ctx context.Context, reaction *model.MessageReaction) error {

	err := r.db.GORM(ctx).Omit(clause.Associations).Clauses(
		clause.OnConflict{
			Columns:   []clause.Column{{Name: "message_id"}, {Name: "user_id"}},
			DoUpdates: clause.AssignmentColumns([]string{"emoji", "created_at"}),
		},
		clause.Returning{Columns: []clause.Column{{Name: "id"}}},
	).Create(reaction).Error

	if err != nil {
		return dbutil.ClassifyError(ctx, err)
	}
	return nil
}

// Get loads the user's reaction on a message.
func (r *MessageReaction) Get(ctx context.Context, messageID id.Message, userID id.User) (model.MessageReaction, error) {
	var reaction model.MessageReaction
	err := r.db.GORM(ctx).
		Where("message_id = ? AND user_id = ?", messageID, userID).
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
func (r *MessageReaction) ListByMessage(ctx context.Context, messageID id.Message) ([]model.MessageReaction, error) {
	var reactions []model.MessageReaction
	err := r.db.GORM(ctx).Where("message_id = ?", messageID).Find(&reactions).Error
	if err != nil {
		return nil, dbutil.ClassifyError(ctx, err)
	}

	return reactions, nil
}

// ListByMessageIDs lists reactions for the given message id.
func (r *MessageReaction) ListByMessageIDs(ctx context.Context, messageIDs []id.Message) ([]model.MessageReaction, error) {
	var reactions []model.MessageReaction
	err := r.db.GORM(ctx).Where("message_id IN ?", messageIDs).Find(&reactions).Error
	if err != nil {
		return nil, dbutil.ClassifyError(ctx, err)
	}

	return reactions, nil
}

// Delete hard-deletes the user's reaction on a message.
func (r *MessageReaction) Delete(ctx context.Context, messageID id.Message, userID id.User) error {
	err := r.db.GORM(ctx).
		Where("message_id = ? AND user_id = ?", messageID, userID).
		Delete(&model.MessageReaction{}).Error
	if err != nil {
		return dbutil.ClassifyError(ctx, err)
	}
	return nil
}
