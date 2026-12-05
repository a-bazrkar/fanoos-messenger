package repository

import (
	"context"

	"github.com/a-bazrkar/love-backend-go/internal/model"
	"github.com/a-bazrkar/love-backend-go/internal/packages/database"
)

type Attachment struct {
	db *database.DB
}

func NewAttachment(db *database.DB) *Attachment {
	return &Attachment{db: db}
}

func (r *Attachment) Create(ctx context.Context, row *model.Attachment) (model.Attachment, error) {
	return createOne(ctx, r.db, row)
}

func (r *Attachment) CreateMany(ctx context.Context, rows []model.Attachment) ([]model.Attachment, error) {
	return createMany(ctx, r.db, rows)
}

func (r *Attachment) ListByTextMessage(ctx context.Context, textMessageID int64) ([]model.Attachment, error) {
	var rows []model.Attachment
	err := r.db.GORM(ctx).Where("text_message_id = ?", textMessageID).Order("position").Find(&rows).Error
	return rows, dbErr(ctx, err)
}

func (r *Attachment) ListByTextMessageIDs(ctx context.Context, textMessageIDs []int64) ([]model.Attachment, error) {
	if len(textMessageIDs) == 0 {
		return nil, nil
	}
	var rows []model.Attachment
	err := r.db.GORM(ctx).Where("text_message_id IN ?", textMessageIDs).Find(&rows).Error
	return rows, dbErr(ctx, err)
}

func (r *Attachment) ListByFile(ctx context.Context, fileID int64) ([]model.Attachment, error) {
	var rows []model.Attachment
	err := r.db.GORM(ctx).Where("file_id = ?", fileID).Find(&rows).Error
	return rows, dbErr(ctx, err)
}

func (r *Attachment) Delete(ctx context.Context, textMessageID, fileID int64) error {
	err := r.db.GORM(ctx).
		Where("text_message_id = ? AND file_id = ?", textMessageID, fileID).
		Delete(&model.Attachment{}).Error
	return dbErr(ctx, err)
}

func (r *Attachment) DeleteByMessage(ctx context.Context, textMessageID int64) error {
	err := r.db.GORM(ctx).Where("text_message_id = ?", textMessageID).Delete(&model.Attachment{}).Error
	return dbErr(ctx, err)
}
