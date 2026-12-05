package repository

import (
	"context"

	"github.com/a-bazrkar/love-backend-go/internal/errs"
	"github.com/a-bazrkar/love-backend-go/internal/model"
	"github.com/a-bazrkar/love-backend-go/internal/packages/database"
)

type ConversationGroup struct {
	db *database.DB
}

func NewConversationGroup(db *database.DB) *ConversationGroup {
	return &ConversationGroup{db: db}
}

func (r *ConversationGroup) Create(ctx context.Context, row *model.ConversationGroup) (model.ConversationGroup, error) {
	return createOne(ctx, r.db, row)
}

func (r *ConversationGroup) Get(ctx context.Context, conversationID int64) (model.ConversationGroup, error) {
	var row model.ConversationGroup
	err := r.db.GORM(ctx).Where("conversation_id = ?", conversationID).First(&row).Error
	if err != nil {
		return model.ConversationGroup{}, notFound(ctx, err, errs.ConversationNotFoundKey)
	}
	return row, nil
}

func (r *ConversationGroup) UpdateName(ctx context.Context, conversationID int64, name string) error {
	return r.update(ctx, conversationID, map[string]any{"name": name})
}

func (r *ConversationGroup) UpdateDescription(ctx context.Context, conversationID int64, description *string) error {
	return r.update(ctx, conversationID, map[string]any{"description": description})
}

func (r *ConversationGroup) UpdateAvatar(ctx context.Context, conversationID int64, avatarFileID *int64) error {
	return r.update(ctx, conversationID, map[string]any{"avatar_file_id": avatarFileID})
}

func (r *ConversationGroup) UpdateViewHistory(ctx context.Context, conversationID int64, viewHistory bool) error {
	return r.update(ctx, conversationID, map[string]any{"is_history_visible": viewHistory})
}

func (r *ConversationGroup) SearchByName(ctx context.Context, query string, limit int) ([]model.ConversationGroup, error) {
	pattern, ok := likePrefix(query)
	if !ok {
		return nil, nil
	}
	var rows []model.ConversationGroup
	err := r.db.GORM(ctx).
		Where("name LIKE ? ESCAPE '\\'", pattern).
		Order("name").
		Limit(limit).
		Find(&rows).Error
	return rows, dbErr(ctx, err)
}

func (r *ConversationGroup) update(ctx context.Context, conversationID int64, values map[string]any) error {
	err := r.db.GORM(ctx).Model(&model.ConversationGroup{}).Where("conversation_id = ?", conversationID).Updates(values).Error
	return dbErr(ctx, err)
}
