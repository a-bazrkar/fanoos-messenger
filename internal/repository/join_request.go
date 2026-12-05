package repository

import (
	"context"

	"github.com/a-bazrkar/love-backend-go/internal/constant"
	"github.com/a-bazrkar/love-backend-go/internal/model"
	"github.com/a-bazrkar/love-backend-go/internal/packages/database"
)

type JoinRequest struct {
	db *database.DB
}

func NewJoinRequest(db *database.DB) *JoinRequest {
	return &JoinRequest{db: db}
}

func (r *JoinRequest) Create(ctx context.Context, row *model.JoinRequest) (model.JoinRequest, error) {
	return createOne(ctx, r.db, row)
}

func (r *JoinRequest) GetByID(ctx context.Context, id int64) (model.JoinRequest, error) {
	var row model.JoinRequest
	err := r.db.GORM(ctx).Where("id = ?", id).First(&row).Error
	if err != nil {
		return model.JoinRequest{}, dbErr(ctx, err)
	}
	return row, nil
}

func (r *JoinRequest) GetPending(ctx context.Context, groupConversationID, userID int64) (model.JoinRequest, error) {
	var row model.JoinRequest
	err := r.db.GORM(ctx).
		Where(
			"group_conversation_id = ? AND user_id = ? AND status = ?",
			groupConversationID, userID, string(constant.JoinRequestStatusPending),
		).
		First(&row).Error
	if err != nil {
		return model.JoinRequest{}, dbErr(ctx, err)
	}
	return row, nil
}

func (r *JoinRequest) ListPendingByGroup(ctx context.Context, groupConversationID int64) ([]model.JoinRequest, error) {
	var rows []model.JoinRequest
	err := r.db.GORM(ctx).
		Where("group_conversation_id = ? AND status = ?", groupConversationID, string(constant.JoinRequestStatusPending)).
		Order("created_at, id").
		Find(&rows).Error
	return rows, dbErr(ctx, err)
}

func (r *JoinRequest) ListByUser(ctx context.Context, userID int64) ([]model.JoinRequest, error) {
	var rows []model.JoinRequest
	err := r.db.GORM(ctx).
		Where("user_id = ?", userID).
		Order("updated_at DESC, id DESC").
		Find(&rows).Error
	return rows, dbErr(ctx, err)
}

func (r *JoinRequest) UpdateStatus(ctx context.Context, id int64, status string, updatedAt int64) error {
	err := r.db.GORM(ctx).Model(&model.JoinRequest{}).Where("id = ?", id).Updates(map[string]any{
		"status":     status,
		"updated_at": updatedAt,
	}).Error
	return dbErr(ctx, err)
}
