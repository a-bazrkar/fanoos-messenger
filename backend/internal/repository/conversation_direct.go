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

// ConversationDirect persists direct conversation metadata.
type ConversationDirect struct {
	db *database.DB
}

// NewConversationDirect constructs a ConversationDirect repository.
func NewConversationDirect(db *database.DB) *ConversationDirect {
	return &ConversationDirect{db: db}
}

// Create inserts direct metadata with ordered user ids and returns the stored row.
func (r *ConversationDirect) Create(ctx context.Context, row *model.ConversationDirect) (model.ConversationDirect, error) {
	if row != nil && row.UserAID > row.UserBID {
		row.UserAID, row.UserBID = row.UserBID, row.UserAID
	}

	return dbutil.CreateOne(ctx, r.db, row)
}

// Get loads direct metadata by conversation id.
func (r *ConversationDirect) Get(ctx context.Context, conversationID ids.Conversation) (model.ConversationDirect, error) {
	var direct model.ConversationDirect
	err := r.db.GORM(ctx).Where("conversation_id = ?", conversationID).First(&direct).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return model.ConversationDirect{}, errcore.New(ctx, errs.ConversationNotFoundKey)
		}
		return model.ConversationDirect{}, dbutil.ClassifyError(ctx, err)
	}

	return direct, nil
}

// GetByUsers loads direct metadata for an ordered user pair.
func (r *ConversationDirect) GetByUsers(ctx context.Context, userAID, userBID ids.User) (model.ConversationDirect, error) {
	if userAID > userBID {
		userAID, userBID = userBID, userAID
	}

	var direct model.ConversationDirect
	err := r.db.GORM(ctx).
		Where("user_a_id = ? AND user_b_id = ?", userAID, userBID).
		First(&direct).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return model.ConversationDirect{}, errcore.New(ctx, errs.ConversationNotFoundKey)
		}
		return model.ConversationDirect{}, dbutil.ClassifyError(ctx, err)
	}

	return direct, nil
}

// ListByUser lists direct chats where the user is either participant.
func (r *ConversationDirect) ListByUser(ctx context.Context, userID ids.User) ([]model.ConversationDirect, error) {
	var directs []model.ConversationDirect
	err := r.db.GORM(ctx).
		Where("user_a_id = ? OR user_b_id = ?", userID, userID).
		Find(&directs).Error
	if err != nil {
		return nil, dbutil.ClassifyError(ctx, err)
	}

	return directs, nil
}
