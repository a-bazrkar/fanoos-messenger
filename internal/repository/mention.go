package repository

import (
	"context"

	"github.com/a-bazrkar/love-backend-go/internal/model"
	"github.com/a-bazrkar/love-backend-go/internal/packages/database"
)

type Mention struct {
	db *database.DB
}

func NewMention(db *database.DB) *Mention {
	return &Mention{db: db}
}

func (r *Mention) CreateMany(ctx context.Context, rows []model.MessageMention) ([]model.MessageMention, error) {
	return createMany(ctx, r.db, rows)
}

func (r *Mention) ListByMessage(ctx context.Context, messageID int64) ([]model.MessageMention, error) {
	var rows []model.MessageMention
	err := r.db.GORM(ctx).Where("message_id = ?", messageID).Find(&rows).Error
	return rows, dbErr(ctx, err)
}

func (r *Mention) ListByMessageIDs(ctx context.Context, messageIDs []int64) ([]model.MessageMention, error) {
	if len(messageIDs) == 0 {
		return nil, nil
	}
	var rows []model.MessageMention
	err := r.db.GORM(ctx).Where("message_id IN ?", messageIDs).Find(&rows).Error
	return rows, dbErr(ctx, err)
}

func (r *Mention) ListByUser(ctx context.Context, userID, beforeMessageID int64, limit int) ([]model.MessageMention, error) {
	q := r.db.GORM(ctx).Where("user_id = ?", userID)
	if beforeMessageID > 0 {
		q = q.Where("message_id < ?", beforeMessageID)
	}
	var rows []model.MessageMention
	err := q.Order("message_id DESC").Limit(limit).Find(&rows).Error
	return rows, dbErr(ctx, err)
}

func (r *Mention) DeleteByMessage(ctx context.Context, messageID int64) error {
	err := r.db.GORM(ctx).Where("message_id = ?", messageID).Delete(&model.MessageMention{}).Error
	return dbErr(ctx, err)
}
