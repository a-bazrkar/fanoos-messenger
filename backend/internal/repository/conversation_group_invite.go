package repository

import (
	"context"
	"errors"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/ids"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/timer"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/errs"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/model"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/database"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/errcore"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/repository/dbutil"
	"gorm.io/gorm"
)

// ConversationGroupInvite persists group invite rows.
type ConversationGroupInvite struct {
	db *database.DB
}

// NewConversationGroupInvite constructs a ConversationGroupInvite repository.
func NewConversationGroupInvite(db *database.DB) *ConversationGroupInvite {
	return &ConversationGroupInvite{db: db}
}

// Create inserts an invite and returns the stored row.
func (r *ConversationGroupInvite) Create(ctx context.Context, row *model.ConversationGroupInvite) (model.ConversationGroupInvite, error) {
	return dbutil.CreateOne(ctx, r.db, row)
}

// GetByCode loads an invite by code.
func (r *ConversationGroupInvite) GetByCode(ctx context.Context, code string) (model.ConversationGroupInvite, error) {
	var invite model.ConversationGroupInvite
	err := r.db.GORM(ctx).Where("code = ?", code).First(&invite).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return model.ConversationGroupInvite{}, errcore.New(ctx, errs.InviteNotFoundKey)
		}
		return model.ConversationGroupInvite{}, dbutil.ClassifyError(ctx, err)
	}

	return invite, nil
}

// ListByGroup lists invites for a group conversation.
func (r *ConversationGroupInvite) ListByGroup(ctx context.Context, groupConversationID ids.Conversation) ([]model.ConversationGroupInvite, error) {
	var invites []model.ConversationGroupInvite
	err := r.db.GORM(ctx).Where("conversation_group_id = ?", groupConversationID).Find(&invites).Error
	if err != nil {
		return nil, dbutil.ClassifyError(ctx, err)
	}

	return invites, nil
}

// IncrementUse increments use_count and returns the reloaded invite.
func (r *ConversationGroupInvite) IncrementUse(ctx context.Context, code string) (model.ConversationGroupInvite, error) {
	err := r.db.GORM(ctx).Model(&model.ConversationGroupInvite{}).
		Where("code = ?", code).
		Update("use_count", gorm.Expr("use_count + 1")).Error
	if err != nil {
		return model.ConversationGroupInvite{}, dbutil.ClassifyError(ctx, err)
	}
	return r.GetByCode(ctx, code)
}

// Revoke sets revoked_at and returns the reloaded invite.
func (r *ConversationGroupInvite) Revoke(ctx context.Context, code string, revokedAt timer.Millis) (model.ConversationGroupInvite, error) {
	err := r.db.GORM(ctx).Model(&model.ConversationGroupInvite{}).
		Where("code = ?", code).
		Update("revoked_at", revokedAt).Error
	if err != nil {
		return model.ConversationGroupInvite{}, dbutil.ClassifyError(ctx, err)
	}
	return r.GetByCode(ctx, code)
}

// UpdateExpiresAt updates expires_at and returns the reloaded invite.
func (r *ConversationGroupInvite) UpdateExpiresAt(ctx context.Context, code string, expiresAt *timer.Millis) (model.ConversationGroupInvite, error) {
	err := r.db.GORM(ctx).Model(&model.ConversationGroupInvite{}).
		Where("code = ?", code).
		Update("expires_at", expiresAt).Error
	if err != nil {
		return model.ConversationGroupInvite{}, dbutil.ClassifyError(ctx, err)
	}
	return r.GetByCode(ctx, code)
}

// UpdateMaxUses updates max_uses and returns the reloaded invite.
func (r *ConversationGroupInvite) UpdateMaxUses(ctx context.Context, code string, maxUses *int64) (model.ConversationGroupInvite, error) {
	err := r.db.GORM(ctx).Model(&model.ConversationGroupInvite{}).
		Where("code = ?", code).
		Update("max_uses", maxUses).Error
	if err != nil {
		return model.ConversationGroupInvite{}, dbutil.ClassifyError(ctx, err)
	}
	return r.GetByCode(ctx, code)
}

// Delete hard-deletes an invite by code.
func (r *ConversationGroupInvite) Delete(ctx context.Context, code string) error {
	err := r.db.GORM(ctx).Where("code = ?", code).Delete(&model.ConversationGroupInvite{}).Error
	if err != nil {
		return dbutil.ClassifyError(ctx, err)
	}

	return nil
}

// DeleteExpired hard-deletes invites whose expires_at is at or before now.
func (r *ConversationGroupInvite) DeleteExpired(ctx context.Context, now timer.Millis) error {
	err := r.db.GORM(ctx).
		Where("expires_at IS NOT NULL AND expires_at <= ?", now).
		Delete(&model.ConversationGroupInvite{}).Error
	if err != nil {
		return dbutil.ClassifyError(ctx, err)
	}

	return nil
}
