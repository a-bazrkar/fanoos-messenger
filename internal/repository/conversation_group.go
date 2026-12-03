package repository

import (
	"context"

	"github.com/a-bazrkar/love-backend-go/internal/model"
	"github.com/a-bazrkar/love-backend-go/internal/packages/database"
	"gorm.io/gorm/clause"
)

type ConversationGroup struct {
	db *database.DB
}

func NewConversationGroup(db *database.DB) *ConversationGroup {
	return &ConversationGroup{db: db}
}

func (r *ConversationGroup) Create(ctx context.Context, row *model.GroupConversation) error {
	return r.db.GORM(ctx).Omit(clause.Associations).Create(row).Error
}

func (r *ConversationGroup) Get(ctx context.Context, conversationID int64) (model.GroupConversation, error) {
	var row model.GroupConversation
	err := r.db.GORM(ctx).Where("conversation_id = ?", conversationID).First(&row).Error
	return row, err
}

func (r *ConversationGroup) Update(ctx context.Context, conversationID int64, name string, description *string, avatarFileID *int64, viewHistory bool) error {
	return r.db.GORM(ctx).Model(&model.GroupConversation{}).Where("conversation_id = ?", conversationID).Updates(map[string]any{
		"name":           name,
		"description":    description,
		"avatar_file_id": avatarFileID,
		"view_history":   viewHistory,
	}).Error
}
