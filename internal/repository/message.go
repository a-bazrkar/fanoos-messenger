package repository

import (
	"context"

	"github.com/a-bazrkar/love-backend-go/internal/errs"
	"github.com/a-bazrkar/love-backend-go/internal/model"
	"github.com/a-bazrkar/love-backend-go/internal/packages/database"
)

type Message struct {
	db *database.DB
}

func NewMessage(db *database.DB) *Message {
	return &Message{db: db}
}

func (r *Message) Create(ctx context.Context, row *model.Message) (model.Message, error) {
	return createOne(ctx, r.db, row)
}

func (r *Message) GetByID(ctx context.Context, id int64) (model.Message, error) {
	var row model.Message
	err := r.db.GORM(ctx).Where("id = ?", id).First(&row).Error
	if err != nil {
		return model.Message{}, notFound(ctx, err, errs.MessageNotFoundKey)
	}
	return row, nil
}

func (r *Message) GetByIDs(ctx context.Context, ids []int64) ([]model.Message, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	var rows []model.Message
	err := r.db.GORM(ctx).Where("id IN ?", ids).Find(&rows).Error
	return rows, dbErr(ctx, err)
}

func (r *Message) GetByIdempotencyKey(ctx context.Context, senderID int64, key string) (model.Message, error) {
	var row model.Message
	err := r.db.GORM(ctx).
		Where("sender_id = ? AND idempotency_key = ?", senderID, key).
		First(&row).Error
	if err != nil {
		return model.Message{}, notFound(ctx, err, errs.MessageNotFoundKey)
	}
	return row, nil
}

func (r *Message) ListBefore(ctx context.Context, conversationID, beforeID, afterID int64, limit int) ([]model.Message, error) {
	q := r.db.GORM(ctx).Where("conversation_id = ?", conversationID)
	if beforeID > 0 {
		q = q.Where("id < ?", beforeID)
	}
	if afterID > 0 {
		q = q.Where("id > ?", afterID)
	}
	var rows []model.Message
	err := q.Order("id DESC").Limit(limit).Find(&rows).Error
	return rows, dbErr(ctx, err)
}

func (r *Message) ListAfter(ctx context.Context, conversationID, afterID int64, limit int) ([]model.Message, error) {
	var rows []model.Message
	err := r.db.GORM(ctx).
		Where("conversation_id = ? AND id > ?", conversationID, afterID).
		Order("id ASC").
		Limit(limit).
		Find(&rows).Error
	return rows, dbErr(ctx, err)
}

func (r *Message) ListUpdatedSince(ctx context.Context, conversationID, updatedAt, id int64, limit int) ([]model.Message, error) {
	var rows []model.Message
	err := r.db.GORM(ctx).
		Where(
			"conversation_id = ? AND (updated_at > ? OR (updated_at = ? AND id > ?))",
			conversationID, updatedAt, updatedAt, id,
		).
		Order("updated_at, id").
		Limit(limit).
		Find(&rows).Error
	return rows, dbErr(ctx, err)
}

func (r *Message) Latest(ctx context.Context, conversationID int64) (model.Message, error) {
	var row model.Message
	err := r.db.GORM(ctx).
		Where("conversation_id = ? AND deleted_at IS NULL", conversationID).
		Order("id DESC").
		Limit(1).
		Take(&row).Error
	if err != nil {
		return model.Message{}, notFound(ctx, err, errs.MessageNotFoundKey)
	}
	return row, nil
}

func (r *Message) CountAfter(ctx context.Context, conversationID, afterID int64) (int64, error) {
	var n int64
	err := r.db.GORM(ctx).Model(&model.Message{}).
		Where("conversation_id = ? AND deleted_at IS NULL AND id > ?", conversationID, afterID).
		Count(&n).Error
	return n, dbErr(ctx, err)
}

func (r *Message) ListBySender(ctx context.Context, senderID, beforeID int64, limit int) ([]model.Message, error) {
	q := r.db.GORM(ctx).Where("sender_id = ?", senderID)
	if beforeID > 0 {
		q = q.Where("id < ?", beforeID)
	}
	var rows []model.Message
	err := q.Order("id DESC").Limit(limit).Find(&rows).Error
	return rows, dbErr(ctx, err)
}

func (r *Message) UpdateTimestamp(ctx context.Context, id, updatedAt int64) error {
	err := r.db.GORM(ctx).Model(&model.Message{}).Where("id = ?", id).Update("updated_at", updatedAt).Error
	return dbErr(ctx, err)
}

func (r *Message) SoftDelete(ctx context.Context, id, deletedAt, updatedAt int64) error {
	err := r.db.GORM(ctx).Model(&model.Message{}).Where("id = ?", id).Updates(map[string]any{
		"deleted_at": deletedAt,
		"updated_at": updatedAt,
	}).Error
	return dbErr(ctx, err)
}

func (r *Message) Restore(ctx context.Context, id, updatedAt int64) error {
	err := r.db.GORM(ctx).Model(&model.Message{}).Where("id = ?", id).Updates(map[string]any{
		"deleted_at": nil,
		"updated_at": updatedAt,
	}).Error
	return dbErr(ctx, err)
}
