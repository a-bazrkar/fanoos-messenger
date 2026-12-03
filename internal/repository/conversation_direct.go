package repository

import (
	"context"

	"github.com/a-bazrkar/love-backend-go/internal/model"
	"github.com/a-bazrkar/love-backend-go/internal/packages/database"
	"gorm.io/gorm/clause"
)

type ConversationDirect struct {
	db *database.DB
}

func NewConversationDirect(db *database.DB) *ConversationDirect {
	return &ConversationDirect{db: db}
}

func (r *ConversationDirect) Create(ctx context.Context, row *model.DirectConversation) error {
	return r.db.GORM(ctx).Omit(clause.Associations).Create(row).Error
}

func (r *ConversationDirect) Get(ctx context.Context, conversationID int64) (model.DirectConversation, error) {
	var row model.DirectConversation
	err := r.db.GORM(ctx).Where("conversation_id = ?", conversationID).First(&row).Error
	return row, err
}

func (r *ConversationDirect) GetByUsers(ctx context.Context, userAID, userBID int64) (model.DirectConversation, error) {
	if userAID > userBID {
		userAID, userBID = userBID, userAID
	}
	var row model.DirectConversation
	err := r.db.GORM(ctx).
		Where("user_a_id = ? AND user_b_id = ?", userAID, userBID).
		First(&row).Error
	return row, err
}
