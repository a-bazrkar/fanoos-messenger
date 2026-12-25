package repository

import (
	"context"
	"errors"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/id"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/errs"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/model"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/database"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/errcore"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/repository/dbutil"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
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
func (r *ConversationGroup) Get(ctx context.Context, conversationID id.Conversation) (model.ConversationGroup, error) {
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

// UpdateName updates a group's name and returns the stored row.
func (r *ConversationGroup) UpdateName(ctx context.Context, conversationID id.Conversation, name string) (model.ConversationGroup, error) {
	var group model.ConversationGroup
	res := r.db.GORM(ctx).Model(&group).
		Clauses(clause.Returning{}).
		Where("conversation_id = ?", conversationID).
		Update("name", name)
	if res.Error != nil {
		return model.ConversationGroup{}, dbutil.ClassifyError(ctx, res.Error)
	}
	if res.RowsAffected == 0 {
		return model.ConversationGroup{}, errcore.New(ctx, errs.ConversationNotFoundKey)
	}
	return group, nil
}

// UpdateDescription updates a group's description and returns the stored row.
func (r *ConversationGroup) UpdateDescription(ctx context.Context, conversationID id.Conversation, description *string) (model.ConversationGroup, error) {
	var group model.ConversationGroup
	res := r.db.GORM(ctx).Model(&group).
		Clauses(clause.Returning{}).
		Where("conversation_id = ?", conversationID).
		Update("description", description)
	if res.Error != nil {
		return model.ConversationGroup{}, dbutil.ClassifyError(ctx, res.Error)
	}
	if res.RowsAffected == 0 {
		return model.ConversationGroup{}, errcore.New(ctx, errs.ConversationNotFoundKey)
	}
	return group, nil
}

// UpdateAvatar updates a group's avatar and returns the stored row.
func (r *ConversationGroup) UpdateAvatar(ctx context.Context, conversationID id.Conversation, avatarFileID *id.File) (model.ConversationGroup, error) {
	var group model.ConversationGroup
	res := r.db.GORM(ctx).Model(&group).
		Clauses(clause.Returning{}).
		Where("conversation_id = ?", conversationID).
		Update("avatar_file_id", avatarFileID)
	if res.Error != nil {
		return model.ConversationGroup{}, dbutil.ClassifyError(ctx, res.Error)
	}
	if res.RowsAffected == 0 {
		return model.ConversationGroup{}, errcore.New(ctx, errs.ConversationNotFoundKey)
	}
	return group, nil
}

// UpdateViewHistory updates history visibility and returns the stored row.
func (r *ConversationGroup) UpdateViewHistory(ctx context.Context, conversationID id.Conversation, viewHistory bool) (model.ConversationGroup, error) {
	var group model.ConversationGroup
	res := r.db.GORM(ctx).Model(&group).
		Clauses(clause.Returning{}).
		Where("conversation_id = ?", conversationID).
		Update("is_history_visible", viewHistory)
	if res.Error != nil {
		return model.ConversationGroup{}, dbutil.ClassifyError(ctx, res.Error)
	}
	if res.RowsAffected == 0 {
		return model.ConversationGroup{}, errcore.New(ctx, errs.ConversationNotFoundKey)
	}
	return group, nil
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
