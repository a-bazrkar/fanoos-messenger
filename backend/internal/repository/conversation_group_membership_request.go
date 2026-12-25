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

// GetByID loads a pending membership request by primary key.
func (r *ConversationGroupMembershipRequest) GetByID(ctx context.Context, id id.JoinRequest) (model.ConversationGroupMembershipRequest, error) {
	var request model.ConversationGroupMembershipRequest
	err := r.db.GORM(ctx).
		Where("id = ? AND status = ?", id, constant.ConversationGroupMembershipRequestStatusPending).
		First(&request).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return model.ConversationGroupMembershipRequest{}, errcore.New(ctx, errs.JoinRequestNotFoundKey)
		}
		return model.ConversationGroupMembershipRequest{}, dbutil.ClassifyError(ctx, err)
	}

	return request, nil
}

// GetByIDWithResolved loads a membership request by primary key, including an approved or rejected row.
func (r *ConversationGroupMembershipRequest) GetByIDWithResolved(ctx context.Context, id id.JoinRequest) (model.ConversationGroupMembershipRequest, error) {
	var request model.ConversationGroupMembershipRequest
	err := r.db.GORM(ctx).Where("id = ?", id).First(&request).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return model.ConversationGroupMembershipRequest{}, errcore.New(ctx, errs.JoinRequestNotFoundKey)
		}
		return model.ConversationGroupMembershipRequest{}, dbutil.ClassifyError(ctx, err)
	}

	return request, nil
}

// GetPending loads the pending request for a user in a group.
func (r *ConversationGroupMembershipRequest) GetPending(ctx context.Context, groupConversationID id.Conversation, userID id.User) (model.ConversationGroupMembershipRequest, error) {
	var request model.ConversationGroupMembershipRequest
	err := r.db.GORM(ctx).
		Where(
			"conversation_group_id = ? AND user_id = ? AND status = ?",
			groupConversationID, userID, constant.ConversationGroupMembershipRequestStatusPending,
		).
		First(&request).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return model.ConversationGroupMembershipRequest{}, errcore.New(ctx, errs.JoinRequestNotFoundKey)
		}
		return model.ConversationGroupMembershipRequest{}, dbutil.ClassifyError(ctx, err)
	}

	return request, nil
}

// ListPendingByGroup lists pending requests for a group in creation order.
func (r *ConversationGroupMembershipRequest) ListPendingByGroup(ctx context.Context, groupConversationID id.Conversation) ([]model.ConversationGroupMembershipRequest, error) {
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

// ListByUser lists pending membership requests for a user, newest first.
func (r *ConversationGroupMembershipRequest) ListByUser(ctx context.Context, userID id.User) ([]model.ConversationGroupMembershipRequest, error) {
	var requests []model.ConversationGroupMembershipRequest
	err := r.db.GORM(ctx).
		Where("user_id = ? AND status = ?", userID, constant.ConversationGroupMembershipRequestStatusPending).
		Order("updated_at DESC, id DESC").
		Find(&requests).Error
	if err != nil {
		return nil, dbutil.ClassifyError(ctx, err)
	}

	return requests, nil
}

// ListByUserWithResolved lists membership requests for a user, including approved or rejected rows, newest first.
func (r *ConversationGroupMembershipRequest) ListByUserWithResolved(ctx context.Context, userID id.User) ([]model.ConversationGroupMembershipRequest, error) {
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

// Approve marks a pending membership request approved. It returns the not-found error when no pending row matched.
func (r *ConversationGroupMembershipRequest) Approve(ctx context.Context, requestID id.JoinRequest, at timer.Millis) error {
	res := r.db.GORM(ctx).Model(&model.ConversationGroupMembershipRequest{}).
		Where("id = ? AND status = ?", requestID, constant.ConversationGroupMembershipRequestStatusPending).
		Updates(map[string]any{
			"status":     constant.ConversationGroupMembershipRequestStatusApproved,
			"updated_at": at,
		})
	if res.Error != nil {
		return dbutil.ClassifyError(ctx, res.Error)
	}
	if res.RowsAffected == 0 {
		return errcore.New(ctx, errs.JoinRequestNotFoundKey)
	}
	return nil
}

// Reject marks a pending membership request rejected. It returns the not-found error when no pending row matched.
func (r *ConversationGroupMembershipRequest) Reject(ctx context.Context, requestID id.JoinRequest, at timer.Millis) error {
	res := r.db.GORM(ctx).Model(&model.ConversationGroupMembershipRequest{}).
		Where("id = ? AND status = ?", requestID, constant.ConversationGroupMembershipRequestStatusPending).
		Updates(map[string]any{
			"status":     constant.ConversationGroupMembershipRequestStatusRejected,
			"updated_at": at,
		})
	if res.Error != nil {
		return dbutil.ClassifyError(ctx, res.Error)
	}
	if res.RowsAffected == 0 {
		return errcore.New(ctx, errs.JoinRequestNotFoundKey)
	}
	return nil
}
