package repository

import (
	"context"

	"github.com/a-bazrkar/love-backend-go/internal/errs"
	"github.com/a-bazrkar/love-backend-go/internal/model"
	"github.com/a-bazrkar/love-backend-go/internal/packages/database"
)

type Member struct {
	db *database.DB
}

func NewMember(db *database.DB) *Member {
	return &Member{db: db}
}

func (r *Member) Create(ctx context.Context, row *model.Member) (model.Member, error) {
	return createOne(ctx, r.db, row)
}

func (r *Member) CreateMany(ctx context.Context, rows []model.Member) ([]model.Member, error) {
	return createMany(ctx, r.db, rows)
}

func (r *Member) Get(ctx context.Context, conversationID, userID int64) (model.Member, error) {
	var row model.Member
	err := r.db.GORM(ctx).
		Where("conversation_id = ? AND user_id = ?", conversationID, userID).
		First(&row).Error
	if err != nil {
		return model.Member{}, notFound(ctx, err, errs.MemberNotFoundKey)
	}
	return row, nil
}

func (r *Member) GetByID(ctx context.Context, id int64) (model.Member, error) {
	var row model.Member
	err := r.db.GORM(ctx).Where("id = ?", id).First(&row).Error
	if err != nil {
		return model.Member{}, notFound(ctx, err, errs.MemberNotFoundKey)
	}
	return row, nil
}

func (r *Member) ListByConversation(ctx context.Context, conversationID int64) ([]model.Member, error) {
	var rows []model.Member
	err := r.db.GORM(ctx).Where("conversation_id = ?", conversationID).Find(&rows).Error
	return rows, dbErr(ctx, err)
}

func (r *Member) ListByUser(ctx context.Context, userID int64) ([]model.Member, error) {
	var rows []model.Member
	err := r.db.GORM(ctx).Where("user_id = ?", userID).Find(&rows).Error
	return rows, dbErr(ctx, err)
}

func (r *Member) ListUserIDs(ctx context.Context, conversationID int64) ([]int64, error) {
	var ids []int64
	err := r.db.GORM(ctx).Model(&model.Member{}).
		Where("conversation_id = ?", conversationID).
		Pluck("user_id", &ids).Error
	return ids, dbErr(ctx, err)
}

func (r *Member) CountByConversation(ctx context.Context, conversationID int64) (int64, error) {
	var n int64
	err := r.db.GORM(ctx).Model(&model.Member{}).Where("conversation_id = ?", conversationID).Count(&n).Error
	return n, dbErr(ctx, err)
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

func (r *Member) ListMutualGroupIDs(ctx context.Context, userID, otherID int64) ([]int64, error) {
	if userID == otherID {
		return nil, nil
	}
	var ids []int64
	err := r.db.GORM(ctx).Raw(`
		SELECT m1.conversation_id
		FROM members AS m1
		JOIN members AS m2
		  ON m2.conversation_id = m1.conversation_id AND m2.user_id = ?
		JOIN member_groups AS g1
		  ON g1.member_id = m1.id AND g1.left_at IS NULL
		JOIN member_groups AS g2
		  ON g2.member_id = m2.id AND g2.left_at IS NULL
		JOIN conversations AS c
		  ON c.id = m1.conversation_id AND c.type = 'group' AND c.deleted_at IS NULL
		WHERE m1.user_id = ?
		ORDER BY m1.conversation_id
	`, otherID, userID).Pluck("conversation_id", &ids).Error
	if err != nil {
		return nil, dbErr(ctx, err)
	}
	return ids, nil
}

func (r *Member) update(ctx context.Context, conversationID, userID int64, values map[string]any) error {
	err := r.db.GORM(ctx).Model(&model.Member{}).
		Where("conversation_id = ? AND user_id = ?", conversationID, userID).
		Updates(values).Error
	return dbErr(ctx, err)
}
