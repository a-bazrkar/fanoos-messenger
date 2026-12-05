package repository

import (
	"context"

	"github.com/a-bazrkar/love-backend-go/internal/constant"
	"github.com/a-bazrkar/love-backend-go/internal/errs"
	"github.com/a-bazrkar/love-backend-go/internal/model"
	"github.com/a-bazrkar/love-backend-go/internal/packages/database"
)

type Conversation struct {
	db *database.DB
}

func NewConversation(db *database.DB) *Conversation {
	return &Conversation{db: db}
}

func (r *Conversation) Create(ctx context.Context, row *model.Conversation) (model.Conversation, error) {
	return createOne(ctx, r.db, row)
}

func (r *Conversation) GetByID(ctx context.Context, id int64) (model.Conversation, error) {
	var row model.Conversation
	err := r.db.GORM(ctx).Where("id = ?", id).First(&row).Error
	if err != nil {
		return model.Conversation{}, notFound(ctx, err, errs.ConversationNotFoundKey)
	}
	return row, nil
}

func (r *Conversation) GetByIDs(ctx context.Context, ids []int64) ([]model.Conversation, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	var rows []model.Conversation
	err := r.db.GORM(ctx).Where("id IN ?", ids).Find(&rows).Error
	return rows, dbErr(ctx, err)
}

func (r *Conversation) GetSelf(ctx context.Context, createdBy int64) (model.Conversation, error) {
	var row model.Conversation
	err := r.db.GORM(ctx).
		Where("type = ? AND created_by = ? AND deleted_at IS NULL", constant.ConversationTypeSelf, createdBy).
		First(&row).Error
	if err != nil {
		return model.Conversation{}, notFound(ctx, err, errs.ConversationNotFoundKey)
	}
	return row, nil
}

func (r *Conversation) UpdateTimestamp(ctx context.Context, id, updatedAt int64) error {
	err := r.db.GORM(ctx).Model(&model.Conversation{}).Where("id = ?", id).Update("updated_at", updatedAt).Error
	return dbErr(ctx, err)
}

func (r *Conversation) SoftDelete(ctx context.Context, id, deletedAt, updatedAt int64) error {
	err := r.db.GORM(ctx).Model(&model.Conversation{}).Where("id = ?", id).Updates(map[string]any{
		"deleted_at": deletedAt,
		"updated_at": updatedAt,
	}).Error
	return dbErr(ctx, err)
}

func (r *Conversation) Restore(ctx context.Context, id, updatedAt int64) error {
	err := r.db.GORM(ctx).Model(&model.Conversation{}).Where("id = ?", id).Updates(map[string]any{
		"deleted_at": nil,
		"updated_at": updatedAt,
	}).Error
	return dbErr(ctx, err)
}
