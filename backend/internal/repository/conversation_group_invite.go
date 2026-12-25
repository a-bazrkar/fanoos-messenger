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
	"gorm.io/gorm/clause"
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

// GetByCode loads a usable invite by code.
func (r *ConversationGroupInvite) GetByCode(ctx context.Context, code string, now timer.Millis) (model.ConversationGroupInvite, error) {
	var invite model.ConversationGroupInvite
	err := r.db.GORM(ctx).
		Where(
			"code = ? AND revoked_at IS NULL AND (expires_at IS NULL OR expires_at > ?) AND (max_uses IS NULL OR use_count < max_uses)",
			code, now,
		).
		First(&invite).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return model.ConversationGroupInvite{}, errcore.New(ctx, errs.InviteNotFoundKey)
		}
		return model.ConversationGroupInvite{}, dbutil.ClassifyError(ctx, err)
	}

	return invite, nil
}

// GetByCodeWithRevoked loads an invite by code, including a revoked, expired, or used-up row.
func (r *ConversationGroupInvite) GetByCodeWithRevoked(ctx context.Context, code string) (model.ConversationGroupInvite, error) {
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

// ListByGroup lists usable invites for a group conversation.
func (r *ConversationGroupInvite) ListByGroup(ctx context.Context, groupConversationID id.Conversation, now timer.Millis) ([]model.ConversationGroupInvite, error) {
	var invites []model.ConversationGroupInvite
	err := r.db.GORM(ctx).
		Where(
			"conversation_group_id = ? AND revoked_at IS NULL AND (expires_at IS NULL OR expires_at > ?) AND (max_uses IS NULL OR use_count < max_uses)",
			groupConversationID, now,
		).
		Find(&invites).Error
	if err != nil {
		return nil, dbutil.ClassifyError(ctx, err)
	}

	return invites, nil
}

// IncrementUse consumes one use of a usable invite in a single statement.
// A join must call this before or inside the same transaction that adds the member.
// It must not load the invite and then increment separately.
// It returns the not-found error when the invite is no longer usable.
func (r *ConversationGroupInvite) IncrementUse(ctx context.Context, code string, now timer.Millis) error {
	res := r.db.GORM(ctx).Exec(`
		UPDATE conversation_group_invites SET use_count = use_count + 1
		WHERE code = ? AND revoked_at IS NULL
		  AND (expires_at IS NULL OR expires_at > ?)
		  AND (max_uses IS NULL OR use_count < max_uses)
	`, code, now)
	if res.Error != nil {
		return dbutil.ClassifyError(ctx, res.Error)
	}
	if res.RowsAffected == 0 {
		return errcore.New(ctx, errs.InviteNotFoundKey)
	}
	return nil
}

// Revoke marks an unrevoked invite revoked. It returns the not-found error when no unrevoked row matched.
func (r *ConversationGroupInvite) Revoke(ctx context.Context, code string, at timer.Millis) error {
	res := r.db.GORM(ctx).Model(&model.ConversationGroupInvite{}).
		Where("code = ? AND revoked_at IS NULL", code).
		Update("revoked_at", at)
	if res.Error != nil {
		return dbutil.ClassifyError(ctx, res.Error)
	}
	if res.RowsAffected == 0 {
		return errcore.New(ctx, errs.InviteNotFoundKey)
	}
	return nil
}

// UpdateExpiresAt updates expires_at and returns the stored invite.
func (r *ConversationGroupInvite) UpdateExpiresAt(ctx context.Context, code string, expiresAt *timer.Millis) (model.ConversationGroupInvite, error) {
	var invite model.ConversationGroupInvite
	res := r.db.GORM(ctx).Model(&invite).
		Clauses(clause.Returning{}).
		Where("code = ? AND revoked_at IS NULL", code).
		Update("expires_at", expiresAt)
	if res.Error != nil {
		return model.ConversationGroupInvite{}, dbutil.ClassifyError(ctx, res.Error)
	}
	if res.RowsAffected == 0 {
		return model.ConversationGroupInvite{}, errcore.New(ctx, errs.InviteNotFoundKey)
	}
	return invite, nil
}

// UpdateMaxUses updates max_uses and returns the stored invite.
func (r *ConversationGroupInvite) UpdateMaxUses(ctx context.Context, code string, maxUses *int64) (model.ConversationGroupInvite, error) {
	var invite model.ConversationGroupInvite
	res := r.db.GORM(ctx).Model(&invite).
		Clauses(clause.Returning{}).
		Where("code = ? AND revoked_at IS NULL AND (? IS NULL OR use_count <= ?)", code, maxUses, maxUses).
		Update("max_uses", maxUses)
	if res.Error != nil {
		return model.ConversationGroupInvite{}, dbutil.ClassifyError(ctx, res.Error)
	}
	if res.RowsAffected == 0 {
		return model.ConversationGroupInvite{}, errcore.New(ctx, errs.InviteNotFoundKey)
	}
	return invite, nil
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
