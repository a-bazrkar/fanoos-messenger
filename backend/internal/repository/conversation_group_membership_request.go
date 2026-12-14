package repository

import (
	"context"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/ids"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/timer"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/constant"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/model"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/database"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/repository/dbutil"
)

// ConversationGroupMembershipRequest persists group membership requests.
type ConversationGroupMembershipRequest struct {
	db *database.DB
}

// NewConversationGroupMembershipRequest constructs a ConversationGroupMembershipRequest repository.
func NewConversationGroupMembershipRequest(db *database.DB) *ConversationGroupMembershipRequest {
	return &ConversationGroupMembershipRequest{db: db}
}

// Create inserts a membership request and returns the stored row.
func (r *ConversationGroupMembershipRequest) Create(ctx context.Context, row *model.ConversationGroupMembershipRequest) (model.ConversationGroupMembershipRequest, error) {
	return dbutil.CreateOne(ctx, r.db, row)
}

// GetByID loads a membership request by primary key.
func (r *ConversationGroupMembershipRequest) GetByID(ctx context.Context, id ids.JoinRequest) (model.ConversationGroupMembershipRequest, error) {
	var request model.ConversationGroupMembershipRequest
	err := r.db.GORM(ctx).Where("id = ?", id).First(&request).Error
	if err != nil {
		return model.ConversationGroupMembershipRequest{}, dbutil.ClassifyError(ctx, err)
	}

	return request, nil
}

// GetPending loads the pending request for a user in a group.
func (r *ConversationGroupMembershipRequest) GetPending(ctx context.Context, groupConversationID ids.Conversation, userID ids.User) (model.ConversationGroupMembershipRequest, error) {
	var request model.ConversationGroupMembershipRequest
	err := r.db.GORM(ctx).
		Where(
			"conversation_group_id = ? AND user_id = ? AND status = ?",
			groupConversationID, userID, constant.ConversationGroupMembershipRequestStatusPending,
		).
		First(&request).Error
	if err != nil {
		return model.ConversationGroupMembershipRequest{}, dbutil.ClassifyError(ctx, err)
	}

	return request, nil
}

// ListPendingByGroup lists pending requests for a group in creation order.
func (r *ConversationGroupMembershipRequest) ListPendingByGroup(ctx context.Context, groupConversationID ids.Conversation) ([]model.ConversationGroupMembershipRequest, error) {
	var requests []model.ConversationGroupMembershipRequest
	err := r.db.GORM(ctx).
		Where("conversation_group_id = ? AND status = ?", groupConversationID, constant.ConversationGroupMembershipRequestStatusPending).
		Order("created_at, id").
		Find(&requests).Error
	if err != nil {
		return nil, dbutil.ClassifyError(ctx, err)
	}

	return requests, nil
}

// ListByUser lists membership requests for a user, newest first.
func (r *ConversationGroupMembershipRequest) ListByUser(ctx context.Context, userID ids.User) ([]model.ConversationGroupMembershipRequest, error) {
	var requests []model.ConversationGroupMembershipRequest
	err := r.db.GORM(ctx).
		Where("user_id = ?", userID).
		Order("updated_at DESC, id DESC").
		Find(&requests).Error
	if err != nil {
		return nil, dbutil.ClassifyError(ctx, err)
	}

	return requests, nil
}

// UpdateStatus updates status and returns the reloaded request.
func (r *ConversationGroupMembershipRequest) UpdateStatus(ctx context.Context, id ids.JoinRequest, status constant.JoinRequestStatus, updatedAt timer.Millis) (model.ConversationGroupMembershipRequest, error) {
	err := r.db.GORM(ctx).Model(&model.ConversationGroupMembershipRequest{}).Where("id = ?", id).Updates(map[string]any{
		"status":     status,
		"updated_at": updatedAt,
	}).Error
	if err != nil {
		return model.ConversationGroupMembershipRequest{}, dbutil.ClassifyError(ctx, err)
	}
	return r.GetByID(ctx, id)
}
