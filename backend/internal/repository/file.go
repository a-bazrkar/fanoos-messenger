package repository

import (
	"context"
	"errors"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/id"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/timer"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/errs"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/constant"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/model"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/database"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/errcore"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/repository/dbutil"
	"gorm.io/gorm"
)

// File persists file rows.
type File struct {
	db *database.DB
}

// NewFile constructs a File repository.
func NewFile(db *database.DB) *File {
	return &File{db: db}
}

// Create inserts a file and returns the stored row.
func (r *File) Create(ctx context.Context, row *model.File) (model.File, error) {
	return dbutil.CreateOne(ctx, r.db, row)
}

// GetByID loads a verified file by primary key.
func (r *File) GetByID(ctx context.Context, id id.File) (model.File, error) {
	var file model.File
	err := r.db.GORM(ctx).Where("id = ? AND status = ?", id, constant.FileStatusVerified).First(&file).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return model.File{}, errcore.New(ctx, errs.FileNotFoundKey)
		}
		return model.File{}, dbutil.ClassifyError(ctx, err)
	}

	return file, nil
}

// GetByIDWithPending loads a file by primary key, including a pending row.
func (r *File) GetByIDWithPending(ctx context.Context, id id.File) (model.File, error) {
	var file model.File
	err := r.db.GORM(ctx).Where("id = ?", id).First(&file).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return model.File{}, errcore.New(ctx, errs.FileNotFoundKey)
		}
		return model.File{}, dbutil.ClassifyError(ctx, err)
	}

	return file, nil
}

// GetByStorageKey loads a verified file by storage key.
func (r *File) GetByStorageKey(ctx context.Context, storageKey string) (model.File, error) {
	var file model.File
	err := r.db.GORM(ctx).Where("storage_key = ? AND status = ?", storageKey, constant.FileStatusVerified).First(&file).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return model.File{}, errcore.New(ctx, errs.FileNotFoundKey)
		}
		return model.File{}, dbutil.ClassifyError(ctx, err)
	}

	return file, nil
}

// GetByStorageKeyWithPending loads a file by storage key, including a pending row.
func (r *File) GetByStorageKeyWithPending(ctx context.Context, storageKey string) (model.File, error) {
	var file model.File
	err := r.db.GORM(ctx).Where("storage_key = ?", storageKey).First(&file).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return model.File{}, errcore.New(ctx, errs.FileNotFoundKey)
		}
		return model.File{}, dbutil.ClassifyError(ctx, err)
	}

	return file, nil
}

// GetByIDs loads verified files for the given ids.
func (r *File) GetByIDs(ctx context.Context, fileIDs []id.File) ([]model.File, error) {
	var files []model.File
	err := r.db.GORM(ctx).Where("id IN ? AND status = ?", fileIDs, constant.FileStatusVerified).Find(&files).Error
	if err != nil {
		return nil, dbutil.ClassifyError(ctx, err)
	}

	return files, nil
}

// GetByIDsWithPending loads files for the given ids, including pending rows.
func (r *File) GetByIDsWithPending(ctx context.Context, fileIDs []id.File) ([]model.File, error) {
	var files []model.File
	err := r.db.GORM(ctx).Where("id IN ?", fileIDs).Find(&files).Error
	if err != nil {
		return nil, dbutil.ClassifyError(ctx, err)
	}

	return files, nil
}

// ListByUploader lists recent verified files uploaded by a user.
func (r *File) ListByUploader(ctx context.Context, uploaderID id.User, limit int) ([]model.File, error) {
	var files []model.File
	err := r.db.GORM(ctx).
		Where("uploader_id = ? AND status = ?", uploaderID, constant.FileStatusVerified).
		Order("id DESC").
		Limit(limit).
		Find(&files).Error
	if err != nil {
		return nil, dbutil.ClassifyError(ctx, err)
	}

	return files, nil
}

// ListByUploaderWithPending lists recent files uploaded by a user, including pending rows.
func (r *File) ListByUploaderWithPending(ctx context.Context, uploaderID id.User, limit int) ([]model.File, error) {
	var files []model.File
	err := r.db.GORM(ctx).
		Where("uploader_id = ?", uploaderID).
		Order("id DESC").
		Limit(limit).
		Find(&files).Error
	if err != nil {
		return nil, dbutil.ClassifyError(ctx, err)
	}

	return files, nil
}

// ListBySHA256 lists verified files that share a content hash.
func (r *File) ListBySHA256(ctx context.Context, sha256 []byte) ([]model.File, error) {
	var files []model.File
	err := r.db.GORM(ctx).Where("sha256 = ? AND status = ?", sha256, constant.FileStatusVerified).Find(&files).Error
	if err != nil {
		return nil, dbutil.ClassifyError(ctx, err)
	}

	return files, nil
}

// ListBySHA256WithPending lists files that share a content hash, including pending rows.
func (r *File) ListBySHA256WithPending(ctx context.Context, sha256 []byte) ([]model.File, error) {
	var files []model.File
	err := r.db.GORM(ctx).Where("sha256 = ?", sha256).Find(&files).Error
	if err != nil {
		return nil, dbutil.ClassifyError(ctx, err)
	}

	return files, nil
}

// ListPending lists pending uploads in creation order.
func (r *File) ListPending(ctx context.Context, limit int) ([]model.File, error) {
	var files []model.File
	err := r.db.GORM(ctx).
		Where("status = ?", constant.FileStatusPending).
		Order("created_at, id").
		Limit(limit).
		Find(&files).Error
	if err != nil {
		return nil, dbutil.ClassifyError(ctx, err)
	}

	return files, nil
}

// Verify marks a pending file verified and stores media dimensions.
// It returns the not-found error when no pending row matched.
func (r *File) Verify(ctx context.Context, fileID id.File, width, height, durationMs *int64, at timer.Millis) error {
	res := r.db.GORM(ctx).Model(&model.File{}).
		Where("id = ? AND status = ?", fileID, constant.FileStatusPending).
		Updates(map[string]any{
			"status":      constant.FileStatusVerified,
			"width":       width,
			"height":      height,
			"duration_ms": durationMs,
			"updated_at":  at,
		})
	if res.Error != nil {
		return dbutil.ClassifyError(ctx, res.Error)
	}
	if res.RowsAffected == 0 {
		return errcore.New(ctx, errs.FileNotFoundKey)
	}
	return nil
}
