package repository

import (
	"context"
	"errors"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/id"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/timer"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/errs"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/model"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/database"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/errcore"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/repository/dbutil"
	"gorm.io/gorm"
)

// Member persists conversation membership rows.
type Member struct {
	db *database.DB
}

// NewMember constructs a Member repository.
func NewMember(db *database.DB) *Member {
	return &Member{db: db}
}

// Create inserts a membership and returns the stored row.
func (r *Member) Create(ctx context.Context, row *model.Member) (model.Member, error) {
	return dbutil.CreateOne(ctx, r.db, row)
}

// CreateMany inserts memberships and returns the stored rows.
func (r *Member) CreateMany(ctx context.Context, rows []model.Member) ([]model.Member, error) {
	return dbutil.CreateMany(ctx, r.db, rows)
}

// Get loads a membership by conversation and user.
// It returns the members row even after a group leave; left_at lives only on member_groups.
func (r *Member) Get(ctx context.Context, conversationID id.Conversation, userID id.User) (model.Member, error) {
	var member model.Member
	err := r.db.GORM(ctx).
		Where("conversation_id = ? AND user_id = ?", conversationID, userID).
		First(&member).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return model.Member{}, errcore.New(ctx, errs.MemberNotFoundKey)
		}
		return model.Member{}, dbutil.ClassifyError(ctx, err)
	}

	return member, nil
}

// GetByID loads a membership by primary key.
func (r *Member) GetByID(ctx context.Context, id id.Member) (model.Member, error) {
	var member model.Member
	err := r.db.GORM(ctx).Where("id = ?", id).First(&member).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return model.Member{}, errcore.New(ctx, errs.MemberNotFoundKey)
		}
		return model.Member{}, dbutil.ClassifyError(ctx, err)
	}

	return member, nil
}

// ListByConversation lists active memberships in a conversation.
// Direct members always count. Group members count when member_groups.left_at is NULL.
func (r *Member) ListByConversation(ctx context.Context, conversationID id.Conversation) ([]model.Member, error) {
	var members []model.Member
	err := r.db.GORM(ctx).Model(&model.Member{}).
		Joins("LEFT JOIN member_groups g ON g.member_id = members.id").
		Where("members.conversation_id = ? AND g.left_at IS NULL", conversationID).
		Find(&members).Error
	if err != nil {
		return nil, dbutil.ClassifyError(ctx, err)
	}

	return members, nil
}

// ListByUser lists active memberships for a user across conversations.
// Direct members always count. Group members count when member_groups.left_at is NULL.
func (r *Member) ListByUser(ctx context.Context, userID id.User) ([]model.Member, error) {
	var members []model.Member
	err := r.db.GORM(ctx).Model(&model.Member{}).
		Joins("LEFT JOIN member_groups g ON g.member_id = members.id").
		Where("members.user_id = ? AND g.left_at IS NULL", userID).
		Find(&members).Error
	if err != nil {
		return nil, dbutil.ClassifyError(ctx, err)
	}

	return members, nil
}

// ActiveUserIDs lists user ids of active members in a conversation, ordered by user id.
// Direct members always count. Group members count when member_groups.left_at is NULL.
// An unknown conversation returns an empty slice.
func (r *Member) ActiveUserIDs(ctx context.Context, conv id.Conversation) ([]id.User, error) {
	var userIDs []id.User
	err := r.db.GORM(ctx).Model(&model.Member{}).
		Joins("LEFT JOIN member_groups g ON g.member_id = members.id").
		Where("members.conversation_id = ? AND g.left_at IS NULL", conv).
		Order("members.user_id").
		Pluck("members.user_id", &userIDs).Error
	if err != nil {
		return nil, dbutil.ClassifyError(ctx, err)
	}
	return userIDs, nil
}

// ListUserIDs lists user ids of active members in a conversation.
// Direct members always count. Group members count when member_groups.left_at is NULL.
func (r *Member) ListUserIDs(ctx context.Context, conversationID id.Conversation) ([]id.User, error) {
	var userIDs []id.User
	err := r.db.GORM(ctx).Model(&model.Member{}).
		Joins("LEFT JOIN member_groups g ON g.member_id = members.id").
		Where("members.conversation_id = ? AND g.left_at IS NULL", conversationID).
		Pluck("members.user_id", &userIDs).Error
	if err != nil {
		return nil, dbutil.ClassifyError(ctx, err)
	}

	return userIDs, nil
}

// CountByConversation counts active memberships in a conversation.
// Direct members always count. Group members count when member_groups.left_at is NULL.
func (r *Member) CountByConversation(ctx context.Context, conversationID id.Conversation) (int64, error) {
	var count int64
	err := r.db.GORM(ctx).Model(&model.Member{}).
		Joins("LEFT JOIN member_groups g ON g.member_id = members.id").
		Where("members.conversation_id = ? AND g.left_at IS NULL", conversationID).
		Count(&count).Error
	if err != nil {
		return 0, dbutil.ClassifyError(ctx, err)
	}

	return count, nil
}

// SetLastRead moves the last-read marker forward.
// The service must have loaded the member first. It reports whether the marker moved (false = already at or past messageID).
func (r *Member) SetLastRead(ctx context.Context, memberID id.Member, readAt timer.Millis, messageID id.Message, at timer.Millis) (bool, error) {
	res := r.db.GORM(ctx).Model(&model.Member{}).
		Where("id = ? AND (last_read_message_id IS NULL OR last_read_message_id < ?)", memberID, messageID).
		Updates(map[string]any{
			"last_read_at":         readAt,
			"last_read_message_id": messageID,
			"updated_at":           at,
		})
	if res.Error != nil {
		return false, dbutil.ClassifyError(ctx, res.Error)
	}
	return res.RowsAffected > 0, nil
}

// SetClearedBefore moves the clear-history marker forward.
// The service must have loaded the member first. It reports whether the marker moved (false = already at or past messageID).
func (r *Member) SetClearedBefore(ctx context.Context, memberID id.Member, messageID id.Message, at timer.Millis) (bool, error) {
	res := r.db.GORM(ctx).Model(&model.Member{}).
		Where("id = ? AND (cleared_before_message_id IS NULL OR cleared_before_message_id < ?)", memberID, messageID).
		Updates(map[string]any{"cleared_before_message_id": messageID, "updated_at": at})
	if res.Error != nil {
		return false, dbutil.ClassifyError(ctx, res.Error)
	}
	return res.RowsAffected > 0, nil
}

// ListMutualGroupIDs lists active group conversations both users still belong to.
func (r *Member) ListMutualGroupIDs(ctx context.Context, userID, otherID id.User) ([]id.Conversation, error) {
	var conversationIDs []id.Conversation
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
	`, otherID, userID).Pluck("conversation_id", &conversationIDs).Error
	if err != nil {
		return nil, dbutil.ClassifyError(ctx, err)
	}

	return conversationIDs, nil
}
