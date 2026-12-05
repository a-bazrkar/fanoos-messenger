package repository

import (
	"context"

	"github.com/a-bazrkar/love-backend-go/internal/model"
	"github.com/a-bazrkar/love-backend-go/internal/packages/database"
	"gorm.io/gorm"
)

type Invite struct {
	db *database.DB
}

func NewInvite(db *database.DB) *Invite {
	return &Invite{db: db}
}

func (r *Invite) Create(ctx context.Context, row *model.Invite) (model.Invite, error) {
	return createOne(ctx, r.db, row)
}

func (r *Invite) GetByCode(ctx context.Context, code string) (model.Invite, error) {
	var row model.Invite
	err := r.db.GORM(ctx).Where("code = ?", code).First(&row).Error
	if err != nil {
		return model.Invite{}, dbErr(ctx, err)
	}
	return row, nil
}

func (r *Invite) ListByGroup(ctx context.Context, groupConversationID int64) ([]model.Invite, error) {
	var rows []model.Invite
	err := r.db.GORM(ctx).Where("group_conversation_id = ?", groupConversationID).Find(&rows).Error
	return rows, dbErr(ctx, err)
}

func (r *Invite) IncrementUse(ctx context.Context, code string) error {
	err := r.db.GORM(ctx).Model(&model.Invite{}).
		Where("code = ?", code).
		Update("use_count", gorm.Expr("use_count + 1")).Error
	return dbErr(ctx, err)
}

func (r *Invite) Revoke(ctx context.Context, code string, revokedAt int64) error {
	err := r.db.GORM(ctx).Model(&model.Invite{}).
		Where("code = ?", code).
		Update("revoked_at", revokedAt).Error
	return dbErr(ctx, err)
}

func (r *Invite) UpdateExpiresAt(ctx context.Context, code string, expiresAt *int64) error {
	err := r.db.GORM(ctx).Model(&model.Invite{}).
		Where("code = ?", code).
		Update("expires_at", expiresAt).Error
	return dbErr(ctx, err)
}

func (r *Invite) UpdateMaxUses(ctx context.Context, code string, maxUses *int64) error {
	err := r.db.GORM(ctx).Model(&model.Invite{}).
		Where("code = ?", code).
		Update("max_uses", maxUses).Error
	return dbErr(ctx, err)
}

func (r *Invite) Delete(ctx context.Context, code string) error {
	err := r.db.GORM(ctx).Where("code = ?", code).Delete(&model.Invite{}).Error
	return dbErr(ctx, err)
}

func (r *Invite) DeleteExpired(ctx context.Context, now int64) error {
	err := r.db.GORM(ctx).
		Where("expires_at IS NOT NULL AND expires_at <= ?", now).
		Delete(&model.Invite{}).Error
	return dbErr(ctx, err)
}
