package repository

import (
	"context"
	"errors"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/id"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/errs"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/model"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/database"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/errcore"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/repository/dbutil"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// MemberUnreadReaction persists unread reaction rows for a message author.
type MemberUnreadReaction struct {
	db *database.DB
}

// NewMemberUnreadReaction constructs a MemberUnreadReaction repository.
func NewMemberUnreadReaction(db *database.DB) *MemberUnreadReaction {
	return &MemberUnreadReaction{db: db}
}

// Create inserts an unread reaction and returns the stored row.
func (r *MemberUnreadReaction) Create(ctx context.Context, row *model.MemberUnreadReaction) (model.MemberUnreadReaction, error) {
	return dbutil.CreateOne(ctx, r.db, row)
}

// CreateWhenMissing inserts an unread reaction and ignores a primary-key conflict.
func (r *MemberUnreadReaction) CreateWhenMissing(ctx context.Context, row *model.MemberUnreadReaction) error {
	err := r.db.GORM(ctx).Omit(clause.Associations).Clauses(clause.OnConflict{DoNothing: true}).Create(row).Error
	if err != nil {
		return dbutil.ClassifyError(ctx, err)
	}
	return nil
}

// Get loads an unread reaction by reaction id.
func (r *MemberUnreadReaction) Get(ctx context.Context, reactionID id.Reaction) (model.MemberUnreadReaction, error) {
	var reaction model.MemberUnreadReaction
	err := r.db.GORM(ctx).Where("reaction_id = ?", reactionID).First(&reaction).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return model.MemberUnreadReaction{}, errcore.New(ctx, errs.ReactionNotFoundKey)
		}
		return model.MemberUnreadReaction{}, dbutil.ClassifyError(ctx, err)
	}

	return reaction, nil
}

// ListByMember lists unread reactions for a member ordered by message id.
func (r *MemberUnreadReaction) ListByMember(ctx context.Context, memberID id.Member) ([]model.MemberUnreadReaction, error) {
	var reactions []model.MemberUnreadReaction
	err := r.db.GORM(ctx).
		Where("member_id = ?", memberID).
		Order("message_id, reaction_id").
		Find(&reactions).Error
	if err != nil {
		return nil, dbutil.ClassifyError(ctx, err)
	}

	return reactions, nil
}

// ListByMemberAndMessageIDs lists unread reactions for a member among given message id.
func (r *MemberUnreadReaction) ListByMemberAndMessageIDs(ctx context.Context, memberID id.Member, messageIDs []id.Message) ([]model.MemberUnreadReaction, error) {
	var reactions []model.MemberUnreadReaction
	err := r.db.GORM(ctx).
		Where("member_id = ? AND message_id IN ?", memberID, messageIDs).
		Find(&reactions).Error
	if err != nil {
		return nil, dbutil.ClassifyError(ctx, err)
	}

	return reactions, nil
}

// Delete hard-deletes an unread reaction by reaction id.
func (r *MemberUnreadReaction) Delete(ctx context.Context, reactionID id.Reaction) error {
	err := r.db.GORM(ctx).
		Where("reaction_id = ?", reactionID).
		Delete(&model.MemberUnreadReaction{}).Error
	if err != nil {
		return dbutil.ClassifyError(ctx, err)
	}

	return nil
}

// DeleteByMember hard-deletes every unread reaction for a member.
func (r *MemberUnreadReaction) DeleteByMember(ctx context.Context, memberID id.Member) error {
	err := r.db.GORM(ctx).
		Where("member_id = ?", memberID).
		Delete(&model.MemberUnreadReaction{}).Error
	if err != nil {
		return dbutil.ClassifyError(ctx, err)
	}

	return nil
}

// DeleteByMessage hard-deletes every unread reaction for a message.
func (r *MemberUnreadReaction) DeleteByMessage(ctx context.Context, messageID id.Message) error {
	err := r.db.GORM(ctx).
		Where("message_id = ?", messageID).
		Delete(&model.MemberUnreadReaction{}).Error
	if err != nil {
		return dbutil.ClassifyError(ctx, err)
	}

	return nil
}
