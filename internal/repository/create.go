package repository

import (
	"context"

	"github.com/a-bazrkar/love-backend-go/internal/packages/database"
	"gorm.io/gorm/clause"
)

func createOne[T any](ctx context.Context, db *database.DB, row *T) (T, error) {
	var zero T
	if row == nil {
		return zero, dbErr(ctx, errNilRow)
	}
	if err := db.GORM(ctx).Omit(clause.Associations).Create(row).Error; err != nil {
		return zero, dbErr(ctx, err)
	}
	return *row, nil
}

func createMany[T any](ctx context.Context, db *database.DB, rows []T) ([]T, error) {
	if len(rows) == 0 {
		return nil, nil
	}
	if err := db.GORM(ctx).Omit(clause.Associations).Create(&rows).Error; err != nil {
		return nil, dbErr(ctx, err)
	}
	return rows, nil
}
