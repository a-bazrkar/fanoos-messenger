package repository

import (
	"context"

	"github.com/a-bazrkar/love-backend-go/internal/constant"
	"github.com/a-bazrkar/love-backend-go/internal/model"
	"github.com/a-bazrkar/love-backend-go/internal/packages/database"
	"gorm.io/gorm/clause"
)

type Conversation struct {
	db *database.DB
}

func NewConversation(db *database.DB) *Conversation {
	return &Conversation{db: db}
}

func (r *Conversation) Create(ctx context.Context, row *model.Conversation) error {
	return r.db.GORM(ctx).Omit(clause.Associations).Create(row).Error
}

func (r *Conversation) GetByID(ctx context.Context, id int64) (model.Conversation, error) {
	var row model.Conversation
	err := r.db.GORM(ctx).Where("id = ?", id).First(&row).Error
	return row, err
}

func (r *Conversation) GetSelf(ctx context.Context, createdBy int64) (model.Conversation, error) {
	var row model.Conversation
	err := r.db.GORM(ctx).
		Where("type = ? AND created_by = ? AND deleted_at IS NULL", constant.ConversationTypeSelf, createdBy).
		First(&row).Error
	return row, err
}

func (r *Conversation) SoftDelete(ctx context.Context, id, deletedAt, updatedAt int64) error {
	return r.db.GORM(ctx).Model(&model.Conversation{}).Where("id = ?", id).Updates(map[string]any{
		"deleted_at": deletedAt,
		"updated_at": updatedAt,
	}).Error
}
