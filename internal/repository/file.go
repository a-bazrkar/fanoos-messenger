package repository

import (
	"context"

	"github.com/a-bazrkar/love-backend-go/internal/constant"
	"github.com/a-bazrkar/love-backend-go/internal/errs"
	"github.com/a-bazrkar/love-backend-go/internal/model"
	"github.com/a-bazrkar/love-backend-go/internal/packages/database"
)

type File struct {
	db *database.DB
}

func NewFile(db *database.DB) *File {
	return &File{db: db}
}

func (r *File) Create(ctx context.Context, row *model.File) (model.File, error) {
	return createOne(ctx, r.db, row)
}

func (r *File) GetByID(ctx context.Context, id int64) (model.File, error) {
	var row model.File
	err := r.db.GORM(ctx).Where("id = ?", id).First(&row).Error
	if err != nil {
		return model.File{}, notFound(ctx, err, errs.FileNotFoundKey)
	}
	return row, nil
}

func (r *File) GetByStorageKey(ctx context.Context, storageKey string) (model.File, error) {
	var row model.File
	err := r.db.GORM(ctx).Where("storage_key = ?", storageKey).First(&row).Error
	if err != nil {
		return model.File{}, notFound(ctx, err, errs.FileNotFoundKey)
	}
	return row, nil
}

func (r *File) GetByIDs(ctx context.Context, ids []int64) ([]model.File, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	var rows []model.File
	err := r.db.GORM(ctx).Where("id IN ?", ids).Find(&rows).Error
	return rows, dbErr(ctx, err)
}

func (r *File) ListByUploader(ctx context.Context, uploaderID int64, limit int) ([]model.File, error) {
	var rows []model.File
	err := r.db.GORM(ctx).
		Where("uploader_id = ?", uploaderID).
		Order("id DESC").
		Limit(limit).
		Find(&rows).Error
	return rows, dbErr(ctx, err)
}

func (r *File) ListBySHA256(ctx context.Context, sha256 []byte) ([]model.File, error) {
	var rows []model.File
	err := r.db.GORM(ctx).Where("sha256 = ?", sha256).Find(&rows).Error
	return rows, dbErr(ctx, err)
}

func (r *File) ListPending(ctx context.Context, limit int) ([]model.File, error) {
	var rows []model.File
	err := r.db.GORM(ctx).
		Where("status = ?", string(constant.FileStatusPending)).
		Order("created_at, id").
		Limit(limit).
		Find(&rows).Error
	return rows, dbErr(ctx, err)
}

func (r *File) UpdateStatus(ctx context.Context, id int64, status string, updatedAt int64) error {
	err := r.db.GORM(ctx).Model(&model.File{}).Where("id = ?", id).Updates(map[string]any{
		"status":     status,
		"updated_at": updatedAt,
	}).Error
	return dbErr(ctx, err)
}

func (r *File) UpdateMedia(ctx context.Context, id int64, width, height, durationMs *int64, updatedAt int64) error {
	err := r.db.GORM(ctx).Model(&model.File{}).Where("id = ?", id).Updates(map[string]any{
		"width":       width,
		"height":      height,
		"duration_ms": durationMs,
		"updated_at":  updatedAt,
	}).Error
	return dbErr(ctx, err)
}
