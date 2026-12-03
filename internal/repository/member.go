package repository

import (
	"context"

	"github.com/a-bazrkar/love-backend-go/internal/model"
	"github.com/a-bazrkar/love-backend-go/internal/packages/database"
	"gorm.io/gorm/clause"
)

type Member struct {
	db *database.DB
}

func NewMember(db *database.DB) *Member {
	return &Member{db: db}
}

func (r *Member) Create(ctx context.Context, row *model.Member) error {
	return r.db.GORM(ctx).Omit(clause.Associations).Create(row).Error
}

func (r *Member) Get(ctx context.Context, conversationID, userID int64) (model.Member, error) {
	var row model.Member
	err := r.db.GORM(ctx).
		Where("conversation_id = ? AND user_id = ?", conversationID, userID).
		First(&row).Error
	return row, err
}

func (r *Member) GetByID(ctx context.Context, id int64) (model.Member, error) {
	var row model.Member
	err := r.db.GORM(ctx).Where("id = ?", id).First(&row).Error
	return row, err
}

func (r *Member) ListByConversation(ctx context.Context, conversationID int64) ([]model.Member, error) {
	var rows []model.Member
	err := r.db.GORM(ctx).Where("conversation_id = ?", conversationID).Find(&rows).Error
	return rows, err
}

func (r *Member) ListByUser(ctx context.Context, userID int64) ([]model.Member, error) {
	var rows []model.Member
	err := r.db.GORM(ctx).Where("user_id = ?", userID).Find(&rows).Error
	return rows, err
}

func (r *Member) SetLastRead(ctx context.Context, conversationID, userID, readAt int64, messageID *int64, updatedAt int64) error {
	return r.update(ctx, conversationID, userID, map[string]any{
		"last_read_at":         readAt,
		"last_read_message_id": messageID,
		"updated_at":           updatedAt,
	})
}

func (r *Member) SetClearedBefore(ctx context.Context, conversationID, userID int64, messageID *int64, updatedAt int64) error {
	return r.update(ctx, conversationID, userID, map[string]any{
		"cleared_before_message_id": messageID,
		"updated_at":                updatedAt,
	})
}

func (r *Member) update(ctx context.Context, conversationID, userID int64, values map[string]any) error {
	return r.db.GORM(ctx).Model(&model.Member{}).
		Where("conversation_id = ? AND user_id = ?", conversationID, userID).
		Updates(values).Error
}
