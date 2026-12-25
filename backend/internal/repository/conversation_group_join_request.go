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

// ConversationGroupJoinRequest persists group join requests.
type ConversationGroupJoinRequest struct {
	db *database.DB
}

// NewConversationGroupJoinRequest constructs a ConversationGroupJoinRequest repository.
func NewConversationGroupJoinRequest(db *database.DB) *ConversationGroupJoinRequest {
	return &ConversationGroupJoinRequest{db: db}
}

// Create inserts a join request and returns the stored row.
func (r *ConversationGroupJoinRequest) Create(ctx context.Context, row *model.ConversationGroupJoinRequest) (model.ConversationGroupJoinRequest, error) {
	return dbutil.CreateOne(ctx, r.db, row)
}

// GetByID loads a pending join request by primary key.
func (r *ConversationGroupJoinRequest) GetByID(ctx context.Context, id id.JoinRequest) (model.ConversationGroupJoinRequest, error) {
	var request model.ConversationGroupJoinRequest
	err := r.db.GORM(ctx).
		Where("id = ? AND status = ?", id, constant.JoinRequestStatusPending).
		First(&request).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return model.ConversationGroupJoinRequest{}, errcore.New(ctx, errs.JoinRequestNotFoundKey)
		}
		return model.ConversationGroupJoinRequest{}, dbutil.ClassifyError(ctx, err)
	}

	return request, nil
}

// GetByIDWithResolved loads a join request by primary key, including an approved or rejected row.
func (r *ConversationGroupJoinRequest) GetByIDWithResolved(ctx context.Context, id id.JoinRequest) (model.ConversationGroupJoinRequest, error) {
	var request model.ConversationGroupJoinRequest
	err := r.db.GORM(ctx).Where("id = ?", id).First(&request).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return model.ConversationGroupJoinRequest{}, errcore.New(ctx, errs.JoinRequestNotFoundKey)
		}
		return model.ConversationGroupJoinRequest{}, dbutil.ClassifyError(ctx, err)
	}

	return request, nil
}

// GetPending loads the pending request for a user in a group.
func (r *ConversationGroupJoinRequest) GetPending(ctx context.Context, groupConversationID id.Conversation, userID id.User) (model.ConversationGroupJoinRequest, error) {
	var request model.ConversationGroupJoinRequest
	err := r.db.GORM(ctx).
		Where(
			"conversation_group_id = ? AND user_id = ? AND status = ?",
			groupConversationID, userID, constant.JoinRequestStatusPending,
		).
		First(&request).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return model.ConversationGroupJoinRequest{}, errcore.New(ctx, errs.JoinRequestNotFoundKey)
		}
		return model.ConversationGroupJoinRequest{}, dbutil.ClassifyError(ctx, err)
	}

	return request, nil
}

// ListPendingByGroup lists pending requests for a group in creation order.
func (r *ConversationGroupJoinRequest) ListPendingByGroup(ctx context.Context, groupConversationID id.Conversation) ([]model.ConversationGroupJoinRequest, error) {
	var requests []model.ConversationGroupJoinRequest
	err := r.db.GORM(ctx).
		Where("conversation_group_id = ? AND status = ?", groupConversationID, constant.JoinRequestStatusPending).
		Order("created_at, id").
		Find(&requests).Error
	if err != nil {
		return nil, dbutil.ClassifyError(ctx, err)
	}

	return requests, nil
}

// ListByUser lists pending join requests for a user, newest first.
func (r *ConversationGroupJoinRequest) ListByUser(ctx context.Context, userID id.User) ([]model.ConversationGroupJoinRequest, error) {
	var requests []model.ConversationGroupJoinRequest
	err := r.db.GORM(ctx).
		Where("user_id = ? AND status = ?", userID, constant.JoinRequestStatusPending).
		Order("updated_at DESC, id DESC").
		Find(&requests).Error
	if err != nil {
		return nil, dbutil.ClassifyError(ctx, err)
	}

	return requests, nil
}

// ListByUserWithResolved lists join requests for a user, including approved or rejected rows, newest first.
func (r *ConversationGroupJoinRequest) ListByUserWithResolved(ctx context.Context, userID id.User) ([]model.ConversationGroupJoinRequest, error) {
	var requests []model.ConversationGroupJoinRequest
	err := r.db.GORM(ctx).
		Where("user_id = ?", userID).
		Order("updated_at DESC, id DESC").
		Find(&requests).Error
	if err != nil {
		return nil, dbutil.ClassifyError(ctx, err)
	}

	return requests, nil
}

// Approve marks a pending join request approved. It returns the not-found error when no pending row matched.
func (r *ConversationGroupJoinRequest) Approve(ctx context.Context, requestID id.JoinRequest, at timer.Millis) error {
	res := r.db.GORM(ctx).Model(&model.ConversationGroupJoinRequest{}).
		Where("id = ? AND status = ?", requestID, constant.JoinRequestStatusPending).
		Updates(map[string]any{
			"status":     constant.JoinRequestStatusApproved,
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

// Reject marks a pending join request rejected. It returns the not-found error when no pending row matched.
func (r *ConversationGroupJoinRequest) Reject(ctx context.Context, requestID id.JoinRequest, at timer.Millis) error {
	res := r.db.GORM(ctx).Model(&model.ConversationGroupJoinRequest{}).
		Where("id = ? AND status = ?", requestID, constant.JoinRequestStatusPending).
		Updates(map[string]any{
			"status":     constant.JoinRequestStatusRejected,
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
