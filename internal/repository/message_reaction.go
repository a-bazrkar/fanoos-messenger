package repository

import (
	"context"

	"github.com/a-bazrkar/love-backend-go/internal/errs"
	"github.com/a-bazrkar/love-backend-go/internal/model"
	"github.com/a-bazrkar/love-backend-go/internal/packages/database"
)

type MessageReaction struct {
	db *database.DB
}

func NewMessageReaction(db *database.DB) *MessageReaction {
	return &MessageReaction{db: db}
}

func (r *MessageReaction) Create(ctx context.Context, row *model.MessageReaction) (model.MessageReaction, error) {
	return createOne(ctx, r.db, row)
}

func (r *MessageReaction) Get(ctx context.Context, messageID, userID int64, emoji string) (model.MessageReaction, error) {
	var row model.MessageReaction
	err := r.db.GORM(ctx).
		Where("message_id = ? AND user_id = ? AND emoji = ?", messageID, userID, emoji).
		First(&row).Error
	if err != nil {
		return model.MessageReaction{}, notFound(ctx, err, errs.ReactionNotFoundKey)
	}
	return row, nil
}

func (r *MessageReaction) ListByMessage(ctx context.Context, messageID int64) ([]model.MessageReaction, error) {
	var rows []model.MessageReaction
	err := r.db.GORM(ctx).Where("message_id = ?", messageID).Find(&rows).Error
	return rows, dbErr(ctx, err)
}

func (r *MessageReaction) ListByMessageIDs(ctx context.Context, messageIDs []int64) ([]model.MessageReaction, error) {
	if len(messageIDs) == 0 {
		return nil, nil
	}
	var rows []model.MessageReaction
	err := r.db.GORM(ctx).Where("message_id IN ?", messageIDs).Find(&rows).Error
	return rows, dbErr(ctx, err)
}

func (r *MessageReaction) Delete(ctx context.Context, messageID, userID int64, emoji string) error {
	err := r.db.GORM(ctx).
		Where("message_id = ? AND user_id = ? AND emoji = ?", messageID, userID, emoji).
		Delete(&model.MessageReaction{}).Error
	return dbErr(ctx, err)
}
