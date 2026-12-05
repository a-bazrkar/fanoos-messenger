package repository

import (
	"context"

	"github.com/a-bazrkar/love-backend-go/internal/model"
	"github.com/a-bazrkar/love-backend-go/internal/packages/database"
)

type Auth struct {
	db *database.DB
}

func NewAuth(db *database.DB) *Auth {
	return &Auth{db: db}
}

func (r *Auth) Create(ctx context.Context, row *model.Token) (model.Token, error) {
	return createOne(ctx, r.db, row)
}

func (r *Auth) GetByHash(ctx context.Context, tokenHash string) (model.Token, error) {
	var row model.Token
	err := r.db.GORM(ctx).Where("token_hash = ?", tokenHash).First(&row).Error
	if err != nil {
		return model.Token{}, dbErr(ctx, err)
	}
	return row, nil
}

func (r *Auth) GetByID(ctx context.Context, id int64) (model.Token, error) {
	var row model.Token
	err := r.db.GORM(ctx).Where("id = ?", id).First(&row).Error
	if err != nil {
		return model.Token{}, dbErr(ctx, err)
	}
	return row, nil
}

func (r *Auth) ListByUser(ctx context.Context, userID int64) ([]model.Token, error) {
	var rows []model.Token
	err := r.db.GORM(ctx).Where("user_id = ?", userID).Order("id DESC").Find(&rows).Error
	return rows, dbErr(ctx, err)
}

func (r *Auth) Revoke(ctx context.Context, id, revokedAt int64) error {
	err := r.db.GORM(ctx).Model(&model.Token{}).Where("id = ?", id).Update("revoked_at", revokedAt).Error
	return dbErr(ctx, err)
}

func (r *Auth) RevokeAllByUser(ctx context.Context, userID, revokedAt int64) error {
	err := r.db.GORM(ctx).Model(&model.Token{}).
		Where("user_id = ? AND revoked_at IS NULL", userID).
		Update("revoked_at", revokedAt).Error
	return dbErr(ctx, err)
}

func (r *Auth) UpdateExpiresAt(ctx context.Context, id, expiresAt int64) error {
	err := r.db.GORM(ctx).Model(&model.Token{}).Where("id = ?", id).Update("expires_at", expiresAt).Error
	return dbErr(ctx, err)
}

func (r *Auth) DeleteExpired(ctx context.Context, now int64) error {
	err := r.db.GORM(ctx).Where("expires_at <= ?", now).Delete(&model.Token{}).Error
	return dbErr(ctx, err)
}

func (r *Auth) ListExpired(ctx context.Context, now int64, limit int) ([]model.Token, error) {
	var rows []model.Token
	err := r.db.GORM(ctx).
		Where("expires_at <= ?", now).
		Order("expires_at, id").
		Limit(limit).
		Find(&rows).Error
	return rows, dbErr(ctx, err)
}

func (r *Auth) ListUnrevoked(ctx context.Context, limit int) ([]model.Token, error) {
	var rows []model.Token
	err := r.db.GORM(ctx).
		Where("revoked_at IS NULL").
		Order("expires_at, id").
		Limit(limit).
		Find(&rows).Error
	return rows, dbErr(ctx, err)
}

func (r *Auth) ListActive(ctx context.Context, now int64, limit int) ([]model.Token, error) {
	var rows []model.Token
	err := r.db.GORM(ctx).
		Where("revoked_at IS NULL AND expires_at > ?", now).
		Order("expires_at, id").
		Limit(limit).
		Find(&rows).Error
	return rows, dbErr(ctx, err)
}
