package repository

import (
	"context"

	"github.com/a-bazrkar/love-backend-go/internal/model"
	"github.com/a-bazrkar/love-backend-go/internal/packages/database"
)

type MessageTextMemberDelete struct {
	db *database.DB
}

func NewMessageTextMemberDelete(db *database.DB) *MessageTextMemberDelete {
	return &MessageTextMemberDelete{db: db}
}

func (r *MessageTextMemberDelete) Create(ctx context.Context, row *model.MessageTextMemberDelete) (model.MessageTextMemberDelete, error) {
	return createOne(ctx, r.db, row)
}

func (r *MessageTextMemberDelete) Get(ctx context.Context, messageTextID, memberID int64) (model.MessageTextMemberDelete, error) {
	var row model.MessageTextMemberDelete
	err := r.db.GORM(ctx).
		Where("message_text_id = ? AND member_id = ?", messageTextID, memberID).
		First(&row).Error
	if err != nil {
		return model.MessageTextMemberDelete{}, dbErr(ctx, err)
	}
	return row, nil
}

func (r *MessageTextMemberDelete) ListByMember(ctx context.Context, memberID int64) ([]model.MessageTextMemberDelete, error) {
	var rows []model.MessageTextMemberDelete
	err := r.db.GORM(ctx).
		Where("member_id = ?", memberID).
		Order("message_text_id").
		Find(&rows).Error
	return rows, dbErr(ctx, err)
}

func (r *MessageTextMemberDelete) ListByMemberAndMessageTextIDs(ctx context.Context, memberID int64, messageTextIDs []int64) ([]model.MessageTextMemberDelete, error) {
	if len(messageTextIDs) == 0 {
		return nil, nil
	}
	var rows []model.MessageTextMemberDelete
	err := r.db.GORM(ctx).
		Where("member_id = ? AND message_text_id IN ?", memberID, messageTextIDs).
		Find(&rows).Error
	return rows, dbErr(ctx, err)
}

func (r *MessageTextMemberDelete) Delete(ctx context.Context, messageTextID, memberID int64) error {
	err := r.db.GORM(ctx).
		Where("message_text_id = ? AND member_id = ?", messageTextID, memberID).
		Delete(&model.MessageTextMemberDelete{}).Error
	return dbErr(ctx, err)
}

func (r *MessageTextMemberDelete) DeleteByMessage(ctx context.Context, messageTextID int64) error {
	err := r.db.GORM(ctx).
		Where("message_text_id = ?", messageTextID).
		Delete(&model.MessageTextMemberDelete{}).Error
	return dbErr(ctx, err)
}
