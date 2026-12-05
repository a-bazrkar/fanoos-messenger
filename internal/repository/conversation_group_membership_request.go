package repository

import (
	"context"

	"github.com/a-bazrkar/love-backend-go/internal/constant"
	"github.com/a-bazrkar/love-backend-go/internal/model"
	"github.com/a-bazrkar/love-backend-go/internal/packages/database"
)

type ConversationGroupMembershipRequest struct {
	db *database.DB
}

func NewConversationGroupMembershipRequest(db *database.DB) *ConversationGroupMembershipRequest {
	return &ConversationGroupMembershipRequest{db: db}
}

func (r *ConversationGroupMembershipRequest) Create(ctx context.Context, row *model.ConversationGroupMembershipRequest) (model.ConversationGroupMembershipRequest, error) {
	return createOne(ctx, r.db, row)
}

func (r *ConversationGroupMembershipRequest) GetByID(ctx context.Context, id int64) (model.ConversationGroupMembershipRequest, error) {
	var row model.ConversationGroupMembershipRequest
	err := r.db.GORM(ctx).Where("id = ?", id).First(&row).Error
	if err != nil {
		return model.ConversationGroupMembershipRequest{}, dbErr(ctx, err)
	}
	return row, nil
}

func (r *ConversationGroupMembershipRequest) GetPending(ctx context.Context, groupConversationID, userID int64) (model.ConversationGroupMembershipRequest, error) {
	var row model.ConversationGroupMembershipRequest
	err := r.db.GORM(ctx).
		Where(
			"conversation_group_id = ? AND user_id = ? AND status = ?",
			groupConversationID, userID, string(constant.ConversationGroupMembershipRequestStatusPending),
		).
		First(&row).Error
	if err != nil {
		return model.ConversationGroupMembershipRequest{}, dbErr(ctx, err)
	}
	return row, nil
}

func (r *ConversationGroupMembershipRequest) ListPendingByGroup(ctx context.Context, groupConversationID int64) ([]model.ConversationGroupMembershipRequest, error) {
	var rows []model.ConversationGroupMembershipRequest
	err := r.db.GORM(ctx).
		Where("conversation_group_id = ? AND status = ?", groupConversationID, string(constant.ConversationGroupMembershipRequestStatusPending)).
		Order("created_at, id").
		Find(&rows).Error
	return rows, dbErr(ctx, err)
}

func (r *ConversationGroupMembershipRequest) ListByUser(ctx context.Context, userID int64) ([]model.ConversationGroupMembershipRequest, error) {
	var rows []model.ConversationGroupMembershipRequest
	err := r.db.GORM(ctx).
		Where("user_id = ?", userID).
		Order("updated_at DESC, id DESC").
		Find(&rows).Error
	return rows, dbErr(ctx, err)
}

func (r *ConversationGroupMembershipRequest) UpdateStatus(ctx context.Context, id int64, status string, updatedAt int64) error {
	err := r.db.GORM(ctx).Model(&model.ConversationGroupMembershipRequest{}).Where("id = ?", id).Updates(map[string]any{
		"status":     status,
		"updated_at": updatedAt,
	}).Error
	return dbErr(ctx, err)
}
