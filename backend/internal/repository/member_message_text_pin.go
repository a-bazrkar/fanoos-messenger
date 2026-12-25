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
)

// MemberMessageTextPin persists per-member text message pins.
type MemberMessageTextPin struct {
	db *database.DB
}

// NewMemberMessageTextPin constructs a MemberMessageTextPin repository.
func NewMemberMessageTextPin(db *database.DB) *MemberMessageTextPin {
	return &MemberMessageTextPin{db: db}
}

// Create inserts a per-member pin and returns the stored row.
func (r *MemberMessageTextPin) Create(ctx context.Context, row *model.MemberMessageTextPin) (model.MemberMessageTextPin, error) {
	return dbutil.CreateOne(ctx, r.db, row)
}

// Get loads a per-member pin for a text message and member.
func (r *MemberMessageTextPin) Get(ctx context.Context, messageTextID id.Message, memberID id.Member) (model.MemberMessageTextPin, error) {
	var pin model.MemberMessageTextPin
	err := r.db.GORM(ctx).
		Where("message_text_id = ? AND member_id = ?", messageTextID, memberID).
		First(&pin).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return model.MemberMessageTextPin{}, errcore.New(ctx, errs.MessageNotFoundKey)
		}
		return model.MemberMessageTextPin{}, dbutil.ClassifyError(ctx, err)
	}

	return pin, nil
}

// ListByMember lists pins for a member ordered by pin time.
func (r *MemberMessageTextPin) ListByMember(ctx context.Context, memberID id.Member) ([]model.MemberMessageTextPin, error) {
	var pins []model.MemberMessageTextPin
	err := r.db.GORM(ctx).
		Where("member_id = ?", memberID).
		Order("pinned_at, message_text_id").
		Find(&pins).Error
	if err != nil {
		return nil, dbutil.ClassifyError(ctx, err)
	}

	return pins, nil
}

// ListByMemberAndMessageTextIDs lists pins for a member among given text message id.
func (r *MemberMessageTextPin) ListByMemberAndMessageTextIDs(ctx context.Context, memberID id.Member, messageTextIDs []id.Message) ([]model.MemberMessageTextPin, error) {
	var pins []model.MemberMessageTextPin
	err := r.db.GORM(ctx).
		Where("member_id = ? AND message_text_id IN ?", memberID, messageTextIDs).
		Find(&pins).Error
	if err != nil {
		return nil, dbutil.ClassifyError(ctx, err)
	}

	return pins, nil
}

// Delete hard-deletes a per-member pin for a pair.
func (r *MemberMessageTextPin) Delete(ctx context.Context, messageTextID id.Message, memberID id.Member) error {
	err := r.db.GORM(ctx).
		Where("message_text_id = ? AND member_id = ?", messageTextID, memberID).
		Delete(&model.MemberMessageTextPin{}).Error
	if err != nil {
		return dbutil.ClassifyError(ctx, err)
	}

	return nil
}

// DeleteByMessage hard-deletes every per-member pin for a text message.
func (r *MemberMessageTextPin) DeleteByMessage(ctx context.Context, messageTextID id.Message) error {
	err := r.db.GORM(ctx).
		Where("message_text_id = ?", messageTextID).
		Delete(&model.MemberMessageTextPin{}).Error
	if err != nil {
		return dbutil.ClassifyError(ctx, err)
	}

	return nil
}
