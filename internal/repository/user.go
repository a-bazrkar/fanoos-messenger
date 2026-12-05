package repository

import (
	"context"

	"github.com/a-bazrkar/love-backend-go/internal/errs"
	"github.com/a-bazrkar/love-backend-go/internal/model"
	"github.com/a-bazrkar/love-backend-go/internal/packages/database"
)

type User struct {
	db *database.DB
}

func NewUser(db *database.DB) *User {
	return &User{db: db}
}

func (r *User) Create(ctx context.Context, row *model.User) (model.User, error) {
	return createOne(ctx, r.db, row)
}

func (r *User) GetByID(ctx context.Context, id int64) (model.User, error) {
	var row model.User
	err := r.db.GORM(ctx).Where("id = ?", id).First(&row).Error
	if err != nil {
		return model.User{}, notFound(ctx, err, errs.UserNotFoundKey)
	}
	return row, nil
}

func (r *User) GetByUsername(ctx context.Context, username string) (model.User, error) {
	var row model.User
	err := r.db.GORM(ctx).Where("username = ? AND deleted_at IS NULL", username).First(&row).Error
	if err != nil {
		return model.User{}, notFound(ctx, err, errs.UserNotFoundKey)
	}
	return row, nil
}

func (r *User) GetByEmail(ctx context.Context, email string) (model.User, error) {
	var row model.User
	err := r.db.GORM(ctx).Where("email = ? AND deleted_at IS NULL", email).First(&row).Error
	if err != nil {
		return model.User{}, notFound(ctx, err, errs.UserNotFoundKey)
	}
	return row, nil
}

func (r *User) GetByIDs(ctx context.Context, ids []int64) ([]model.User, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	var rows []model.User
	err := r.db.GORM(ctx).Where("id IN ?", ids).Order("id").Find(&rows).Error
	return rows, dbErr(ctx, err)
}

func (r *User) Search(ctx context.Context, query string, limit int) ([]model.User, error) {
	pattern, ok := likePrefix(query)
	if !ok {
		return nil, nil
	}
	var rows []model.User
	err := r.db.GORM(ctx).
		Where("(username LIKE ? ESCAPE '\\' OR display_name LIKE ? ESCAPE '\\') AND deleted_at IS NULL", pattern, pattern).
		Order("username").
		Limit(limit).
		Find(&rows).Error
	return rows, dbErr(ctx, err)
}

func (r *User) UpdateUsername(ctx context.Context, id int64, username string, updatedAt int64) error {
	return r.update(ctx, id, map[string]any{
		"username":   username,
		"updated_at": updatedAt,
	})
}

func (r *User) UpdateEmail(ctx context.Context, id int64, email string, updatedAt int64) error {
	return r.update(ctx, id, map[string]any{
		"email":      email,
		"updated_at": updatedAt,
	})
}

func (r *User) UpdatePassword(ctx context.Context, id int64, passwordHash string, updatedAt int64) error {
	return r.update(ctx, id, map[string]any{
		"password_hash": passwordHash,
		"updated_at":    updatedAt,
	})
}

func (r *User) UpdateDisplayName(ctx context.Context, id int64, displayName string, updatedAt int64) error {
	return r.update(ctx, id, map[string]any{
		"display_name": displayName,
		"updated_at":   updatedAt,
	})
}

func (r *User) UpdateAvatar(ctx context.Context, id int64, avatarFileID *int64, updatedAt int64) error {
	return r.update(ctx, id, map[string]any{
		"avatar_file_id": avatarFileID,
		"updated_at":     updatedAt,
	})
}

func (r *User) UpdateStatus(ctx context.Context, id int64, status string, updatedAt int64) error {
	return r.update(ctx, id, map[string]any{
		"status":     status,
		"updated_at": updatedAt,
	})
}

func (r *User) UpdateLastSeen(ctx context.Context, id int64, lastSeenAt int64) error {
	err := r.db.GORM(ctx).Model(&model.User{}).Where("id = ?", id).Update("last_seen_at", lastSeenAt).Error
	return dbErr(ctx, err)
}

func (r *User) SoftDelete(ctx context.Context, id, deletedAt, updatedAt int64) error {
	return r.update(ctx, id, map[string]any{
		"deleted_at": deletedAt,
		"updated_at": updatedAt,
	})
}

func (r *User) Restore(ctx context.Context, id, updatedAt int64) error {
	return r.update(ctx, id, map[string]any{
		"deleted_at": nil,
		"updated_at": updatedAt,
	})
}

func (r *User) update(ctx context.Context, id int64, values map[string]any) error {
	err := r.db.GORM(ctx).Model(&model.User{}).Where("id = ?", id).Updates(values).Error
	return dbErr(ctx, err)
}
