package repository

import (
	"context"

	"github.com/a-bazrkar/love-backend-go/internal/errs"
	"github.com/a-bazrkar/love-backend-go/internal/model"
	"github.com/a-bazrkar/love-backend-go/internal/packages/database"
)

type ConversationDirect struct {
	db *database.DB
}

func NewConversationDirect(db *database.DB) *ConversationDirect {
	return &ConversationDirect{db: db}
}

func (r *ConversationDirect) Create(ctx context.Context, row *model.ConversationDirect) (model.ConversationDirect, error) {
	if row != nil && row.UserAID > row.UserBID {
		row.UserAID, row.UserBID = row.UserBID, row.UserAID
	}
	return createOne(ctx, r.db, row)
}

func (r *ConversationDirect) Get(ctx context.Context, conversationID int64) (model.ConversationDirect, error) {
	var row model.ConversationDirect
	err := r.db.GORM(ctx).Where("conversation_id = ?", conversationID).First(&row).Error
	if err != nil {
		return model.ConversationDirect{}, notFound(ctx, err, errs.ConversationNotFoundKey)
	}
	return row, nil
}

func (r *ConversationDirect) GetByUsers(ctx context.Context, userAID, userBID int64) (model.ConversationDirect, error) {
	if userAID > userBID {
		userAID, userBID = userBID, userAID
	}
	var row model.ConversationDirect
	err := r.db.GORM(ctx).
		Where("user_a_id = ? AND user_b_id = ?", userAID, userBID).
		First(&row).Error
	if err != nil {
		return model.ConversationDirect{}, notFound(ctx, err, errs.ConversationNotFoundKey)
	}
	return row, nil
}

func (r *ConversationDirect) ListByUser(ctx context.Context, userID int64) ([]model.ConversationDirect, error) {
	var rows []model.ConversationDirect
	err := r.db.GORM(ctx).
		Where("user_a_id = ? OR user_b_id = ?", userID, userID).
		Find(&rows).Error
	return rows, dbErr(ctx, err)
}
