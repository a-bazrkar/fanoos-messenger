package dbutil

import (
	"context"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/database"
	"gorm.io/gorm/clause"
)

// CreateOne inserts one row and returns the persisted value.
func CreateOne[T any](ctx context.Context, db *database.DB, row *T) (T, error) {
	var zero T
	if row == nil {
		return zero, ClassifyError(ctx, errNilRow)
	}
	if err := db.GORM(ctx).Omit(clause.Associations).Create(row).Error; err != nil {
		return zero, ClassifyError(ctx, err)
	}
	return *row, nil
}

// CreateMany inserts many rows and returns the persisted values.
// An empty slice is a no-op for the driver.
func CreateMany[T any](ctx context.Context, db *database.DB, rows []T) ([]T, error) {
	if len(rows) == 0 {
		return nil, nil
	}
	if err := db.GORM(ctx).Omit(clause.Associations).Create(&rows).Error; err != nil {
		return nil, ClassifyError(ctx, err)
	}
	return rows, nil
}
