package repository

import (
	"context"

	"github.com/a-bazrkar/love-backend-go/internal/errs"
	"github.com/a-bazrkar/love-backend-go/internal/model"
	"github.com/a-bazrkar/love-backend-go/internal/packages/database"
	"gorm.io/gorm"
)

type ConversationGroupInvite struct {
	db *database.DB
}

func NewConversationGroupInvite(db *database.DB) *ConversationGroupInvite {
	return &ConversationGroupInvite{db: db}
}

func (r *ConversationGroupInvite) Create(ctx context.Context, row *model.ConversationGroupInvite) (model.ConversationGroupInvite, error) {
	return createOne(ctx, r.db, row)
}

func (r *ConversationGroupInvite) GetByCode(ctx context.Context, code string) (model.ConversationGroupInvite, error) {
	var row model.ConversationGroupInvite
	err := r.db.GORM(ctx).Where("code = ?", code).First(&row).Error
	if err != nil {
		return model.ConversationGroupInvite{}, notFound(ctx, err, errs.InviteNotFoundKey)
	}
	return row, nil
}

func (r *ConversationGroupInvite) ListByGroup(ctx context.Context, groupConversationID int64) ([]model.ConversationGroupInvite, error) {
	var rows []model.ConversationGroupInvite
	err := r.db.GORM(ctx).Where("conversation_group_id = ?", groupConversationID).Find(&rows).Error
	return rows, dbErr(ctx, err)
}

func (r *ConversationGroupInvite) IncrementUse(ctx context.Context, code string) error {
	err := r.db.GORM(ctx).Model(&model.ConversationGroupInvite{}).
		Where("code = ?", code).
		Update("use_count", gorm.Expr("use_count + 1")).Error
	return dbErr(ctx, err)
}

func (r *ConversationGroupInvite) Revoke(ctx context.Context, code string, revokedAt int64) error {
	err := r.db.GORM(ctx).Model(&model.ConversationGroupInvite{}).
		Where("code = ?", code).
		Update("revoked_at", revokedAt).Error
	return dbErr(ctx, err)
}

func (r *ConversationGroupInvite) UpdateExpiresAt(ctx context.Context, code string, expiresAt *int64) error {
	err := r.db.GORM(ctx).Model(&model.ConversationGroupInvite{}).
		Where("code = ?", code).
		Update("expires_at", expiresAt).Error
	return dbErr(ctx, err)
}

func (r *ConversationGroupInvite) UpdateMaxUses(ctx context.Context, code string, maxUses *int64) error {
	err := r.db.GORM(ctx).Model(&model.ConversationGroupInvite{}).
		Where("code = ?", code).
		Update("max_uses", maxUses).Error
	return dbErr(ctx, err)
}

func (r *ConversationGroupInvite) Delete(ctx context.Context, code string) error {
	err := r.db.GORM(ctx).Where("code = ?", code).Delete(&model.ConversationGroupInvite{}).Error
	return dbErr(ctx, err)
}

func (r *ConversationGroupInvite) DeleteExpired(ctx context.Context, now int64) error {
	err := r.db.GORM(ctx).
		Where("expires_at IS NOT NULL AND expires_at <= ?", now).
		Delete(&model.ConversationGroupInvite{}).Error
	return dbErr(ctx, err)
}
