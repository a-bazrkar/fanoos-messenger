package repository

import (
	"context"

	"github.com/a-bazrkar/love-backend-go/internal/model"
	"github.com/a-bazrkar/love-backend-go/internal/packages/database"
)

type MessageTextAttachment struct {
	db *database.DB
}

func NewMessageTextAttachment(db *database.DB) *MessageTextAttachment {
	return &MessageTextAttachment{db: db}
}

func (r *MessageTextAttachment) Create(ctx context.Context, row *model.MessageTextAttachment) (model.MessageTextAttachment, error) {
	return createOne(ctx, r.db, row)
}

func (r *MessageTextAttachment) CreateMany(ctx context.Context, rows []model.MessageTextAttachment) ([]model.MessageTextAttachment, error) {
	return createMany(ctx, r.db, rows)
}

func (r *MessageTextAttachment) ListByTextMessage(ctx context.Context, textMessageID int64) ([]model.MessageTextAttachment, error) {
	var rows []model.MessageTextAttachment
	err := r.db.GORM(ctx).Where("message_text_id = ?", textMessageID).Order("position").Find(&rows).Error
	return rows, dbErr(ctx, err)
}

func (r *MessageTextAttachment) ListByTextMessageIDs(ctx context.Context, textMessageIDs []int64) ([]model.MessageTextAttachment, error) {
	if len(textMessageIDs) == 0 {
		return nil, nil
	}
	var rows []model.MessageTextAttachment
	err := r.db.GORM(ctx).Where("message_text_id IN ?", textMessageIDs).Find(&rows).Error
	return rows, dbErr(ctx, err)
}

func (r *MessageTextAttachment) ListByFile(ctx context.Context, fileID int64) ([]model.MessageTextAttachment, error) {
	var rows []model.MessageTextAttachment
	err := r.db.GORM(ctx).Where("file_id = ?", fileID).Find(&rows).Error
	return rows, dbErr(ctx, err)
}

func (r *MessageTextAttachment) Delete(ctx context.Context, textMessageID, fileID int64) error {
	err := r.db.GORM(ctx).
		Where("message_text_id = ? AND file_id = ?", textMessageID, fileID).
		Delete(&model.MessageTextAttachment{}).Error
	return dbErr(ctx, err)
}

func (r *MessageTextAttachment) DeleteByMessage(ctx context.Context, textMessageID int64) error {
	err := r.db.GORM(ctx).Where("message_text_id = ?", textMessageID).Delete(&model.MessageTextAttachment{}).Error
	return dbErr(ctx, err)
}
