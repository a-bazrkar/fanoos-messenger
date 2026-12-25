package repository

import (
	"context"
	"errors"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/id"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/timer"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/errs"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/constant"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/model"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/database"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/errcore"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/repository/dbutil"
	"gorm.io/gorm"
)

// Conversation persists conversation rows.
type Conversation struct {
	db *database.DB
}

// NewConversation constructs a Conversation repository.
func NewConversation(db *database.DB) *Conversation {
	return &Conversation{db: db}
}

// Create inserts a conversation and returns the stored row.
func (r *Conversation) Create(ctx context.Context, row *model.Conversation) (model.Conversation, error) {
	return dbutil.CreateOne(ctx, r.db, row)
}

// GetByID loads an active conversation by primary key.
func (r *Conversation) GetByID(ctx context.Context, id id.Conversation) (model.Conversation, error) {
	var conversation model.Conversation
	err := r.db.GORM(ctx).Where("id = ? AND deleted_at IS NULL", id).First(&conversation).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return model.Conversation{}, errcore.New(ctx, errs.ConversationNotFoundKey)
		}
		return model.Conversation{}, dbutil.ClassifyError(ctx, err)
	}

	return conversation, nil
}

// GetByIDWithDeleted loads a conversation by primary key, including a soft-deleted row.
func (r *Conversation) GetByIDWithDeleted(ctx context.Context, id id.Conversation) (model.Conversation, error) {
	var conversation model.Conversation
	err := r.db.GORM(ctx).Where("id = ?", id).First(&conversation).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return model.Conversation{}, errcore.New(ctx, errs.ConversationNotFoundKey)
		}
		return model.Conversation{}, dbutil.ClassifyError(ctx, err)
	}

	return conversation, nil
}

// GetByIDs loads active conversations for the given ids.
func (r *Conversation) GetByIDs(ctx context.Context, conversationIDs []id.Conversation) ([]model.Conversation, error) {
	var conversations []model.Conversation
	err := r.db.GORM(ctx).Where("id IN ? AND deleted_at IS NULL", conversationIDs).Find(&conversations).Error
	if err != nil {
		return nil, dbutil.ClassifyError(ctx, err)
	}

	return conversations, nil
}

// GetByIDsWithDeleted loads conversations for the given ids, including soft-deleted rows.
func (r *Conversation) GetByIDsWithDeleted(ctx context.Context, conversationIDs []id.Conversation) ([]model.Conversation, error) {
	var conversations []model.Conversation
	err := r.db.GORM(ctx).Where("id IN ?", conversationIDs).Find(&conversations).Error
	if err != nil {
		return nil, dbutil.ClassifyError(ctx, err)
	}

	return conversations, nil
}

// GetSelf loads the active self conversation for a creator.
func (r *Conversation) GetSelf(ctx context.Context, createdBy id.User) (model.Conversation, error) {
	var conversation model.Conversation
	err := r.db.GORM(ctx).
		Where("type = ? AND created_by = ? AND deleted_at IS NULL", constant.ConversationTypeSelf, createdBy).
		First(&conversation).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return model.Conversation{}, errcore.New(ctx, errs.ConversationNotFoundKey)
		}
		return model.Conversation{}, dbutil.ClassifyError(ctx, err)
	}

	return conversation, nil
}

// GetByIdempotencyKey loads the active conversation for a creator and idempotency key.
func (r *Conversation) GetByIdempotencyKey(ctx context.Context, createdBy id.User, key string) (model.Conversation, error) {
	var conversation model.Conversation
	err := r.db.GORM(ctx).
		Where("created_by = ? AND idempotency_key = ? AND deleted_at IS NULL", createdBy, key).
		First(&conversation).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return model.Conversation{}, errcore.New(ctx, errs.IdempotencyKeyNotFoundKey)
		}
		return model.Conversation{}, dbutil.ClassifyError(ctx, err)
	}

	return conversation, nil
}

// UpdateTimestamp updates a conversation's updated_at and returns the reloaded row.
func (r *Conversation) UpdateTimestamp(ctx context.Context, id id.Conversation, updatedAt timer.Millis) (model.Conversation, error) {
	err := r.db.GORM(ctx).Model(&model.Conversation{}).Where("id = ?", id).Update("updated_at", updatedAt).Error
	if err != nil {
		return model.Conversation{}, dbutil.ClassifyError(ctx, err)
	}
	return r.GetByID(ctx, id)
}

// SoftDelete marks a conversation deleted. It returns the not-found error when no live row matched.
func (r *Conversation) SoftDelete(ctx context.Context, convID id.Conversation, at timer.Millis) error {
	res := r.db.GORM(ctx).Model(&model.Conversation{}).
		Where("id = ? AND deleted_at IS NULL", convID).
		Updates(map[string]any{"deleted_at": at, "updated_at": at})
	if res.Error != nil {
		return dbutil.ClassifyError(ctx, res.Error)
	}
	if res.RowsAffected == 0 {
		return errcore.New(ctx, errs.ConversationNotFoundKey)
	}
	return nil
}

// Restore clears soft-delete on a conversation and returns the reloaded row.
func (r *Conversation) Restore(ctx context.Context, id id.Conversation, updatedAt timer.Millis) (model.Conversation, error) {
	err := r.db.GORM(ctx).Model(&model.Conversation{}).Where("id = ?", id).Updates(map[string]any{
		"deleted_at": nil,
		"updated_at": updatedAt,
	}).Error
	if err != nil {
		return model.Conversation{}, dbutil.ClassifyError(ctx, err)
	}
	return r.GetByID(ctx, id)
}
