package repository

import (
	"context"

	"github.com/a-bazrkar/love-backend-go/internal/model"
	"github.com/a-bazrkar/love-backend-go/internal/packages/database"
)

type Reaction struct {
	db *database.DB
}

func NewReaction(db *database.DB) *Reaction {
	return &Reaction{db: db}
}

func (r *Reaction) Create(ctx context.Context, row *model.Reaction) (model.Reaction, error) {
	return createOne(ctx, r.db, row)
}

func (r *Reaction) Get(ctx context.Context, messageID, userID int64, emoji string) (model.Reaction, error) {
	var row model.Reaction
	err := r.db.GORM(ctx).
		Where("message_id = ? AND user_id = ? AND emoji = ?", messageID, userID, emoji).
		First(&row).Error
	if err != nil {
		return model.Reaction{}, dbErr(ctx, err)
	}
	return row, nil
}

func (r *Reaction) ListByMessage(ctx context.Context, messageID int64) ([]model.Reaction, error) {
	var rows []model.Reaction
	err := r.db.GORM(ctx).Where("message_id = ?", messageID).Find(&rows).Error
	return rows, dbErr(ctx, err)
}

func (r *Reaction) ListByMessageIDs(ctx context.Context, messageIDs []int64) ([]model.Reaction, error) {
	if len(messageIDs) == 0 {
		return nil, nil
	}
	var rows []model.Reaction
	err := r.db.GORM(ctx).Where("message_id IN ?", messageIDs).Find(&rows).Error
	return rows, dbErr(ctx, err)
}

func (r *Reaction) Delete(ctx context.Context, messageID, userID int64, emoji string) error {
	err := r.db.GORM(ctx).
		Where("message_id = ? AND user_id = ? AND emoji = ?", messageID, userID, emoji).
		Delete(&model.Reaction{}).Error
	return dbErr(ctx, err)
}
