package repository

import (
	"context"
	"errors"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/ids"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/errs"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/model"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/database"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/errcore"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/repository/dbutil"
	"gorm.io/gorm"
)

// ConversationGroup persists group conversation metadata.
type ConversationGroup struct {
	db *database.DB
}

// NewConversationGroup constructs a ConversationGroup repository.
func NewConversationGroup(db *database.DB) *ConversationGroup {
	return &ConversationGroup{db: db}
}

// Create inserts group metadata and returns the stored row.
func (r *ConversationGroup) Create(ctx context.Context, row *model.ConversationGroup) (model.ConversationGroup, error) {
	return dbutil.CreateOne(ctx, r.db, row)
}

// Get loads group metadata by conversation id.
func (r *ConversationGroup) Get(ctx context.Context, conversationID ids.Conversation) (model.ConversationGroup, error) {
	var group model.ConversationGroup
	err := r.db.GORM(ctx).Where("conversation_id = ?", conversationID).First(&group).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return model.ConversationGroup{}, errcore.New(ctx, errs.ConversationNotFoundKey)
		}
		return model.ConversationGroup{}, dbutil.ClassifyError(ctx, err)
	}

	return group, nil
}

// UpdateName updates a group's name and returns the reloaded row.
func (r *ConversationGroup) UpdateName(ctx context.Context, conversationID ids.Conversation, name string) (model.ConversationGroup, error) {
	if err := r.update(ctx, conversationID, map[string]any{"name": name}); err != nil {
		return model.ConversationGroup{}, err
	}
	return r.Get(ctx, conversationID)
}

// UpdateDescription updates a group's description and returns the reloaded row.
func (r *ConversationGroup) UpdateDescription(ctx context.Context, conversationID ids.Conversation, description *string) (model.ConversationGroup, error) {
	if err := r.update(ctx, conversationID, map[string]any{"description": description}); err != nil {
		return model.ConversationGroup{}, err
	}
	return r.Get(ctx, conversationID)
}

// UpdateAvatar updates a group's avatar and returns the reloaded row.
func (r *ConversationGroup) UpdateAvatar(ctx context.Context, conversationID ids.Conversation, avatarFileID *ids.File) (model.ConversationGroup, error) {
	if err := r.update(ctx, conversationID, map[string]any{"avatar_file_id": avatarFileID}); err != nil {
		return model.ConversationGroup{}, err
	}
	return r.Get(ctx, conversationID)
}

// UpdateViewHistory updates history visibility and returns the reloaded row.
func (r *ConversationGroup) UpdateViewHistory(ctx context.Context, conversationID ids.Conversation, viewHistory bool) (model.ConversationGroup, error) {
	if err := r.update(ctx, conversationID, map[string]any{"is_history_visible": viewHistory}); err != nil {
		return model.ConversationGroup{}, err
	}
	return r.Get(ctx, conversationID)
}

// SearchByName finds groups by name prefix.
func (r *ConversationGroup) SearchByName(ctx context.Context, query string, limit int) ([]model.ConversationGroup, error) {
	pattern := dbutil.LikePrefix(query)

	var groups []model.ConversationGroup
	err := r.db.GORM(ctx).
		Where("name LIKE ? ESCAPE '\\'", pattern).
		Order("name").
		Limit(limit).
		Find(&groups).Error
	if err != nil {
		return nil, dbutil.ClassifyError(ctx, err)
	}

	return groups, nil
}

func (r *ConversationGroup) update(ctx context.Context, conversationID ids.Conversation, values map[string]any) error {
	err := r.db.GORM(ctx).Model(&model.ConversationGroup{}).Where("conversation_id = ?", conversationID).Updates(values).Error
	if err != nil {
		return dbutil.ClassifyError(ctx, err)
	}

	return nil
}
