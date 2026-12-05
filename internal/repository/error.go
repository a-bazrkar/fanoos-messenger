package repository

import (
	"context"
	"errors"

	"github.com/a-bazrkar/love-backend-go/internal/errs"
	"github.com/a-bazrkar/love-backend-go/internal/packages/errcore"
	sqlite "github.com/glebarez/go-sqlite"
	"gorm.io/gorm"
)

const (
	sqlitePrimaryKey = 1555
	sqliteUnique     = 2067
)

var errNilRow = errors.New("repository: nil row")

func dbErr(ctx context.Context, err error) error {
	if err == nil || errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return err
	}
	switch {
	case errors.Is(err, gorm.ErrRecordNotFound):
		return errcore.Wrap(ctx, errs.DatabaseNotFoundKey, err)
	case errors.Is(err, gorm.ErrDuplicatedKey) || sqliteConflict(err):
		return errcore.Wrap(ctx, errs.DatabaseConflictKey, err)
	default:
		return errcore.Wrap(ctx, errs.DatabaseQueryFailedKey, err)
	}
}

func sqliteConflict(err error) bool {
	var sqliteErr *sqlite.Error
	if !errors.As(err, &sqliteErr) {
		return false
	}
	switch sqliteErr.Code() {
	case sqlitePrimaryKey, sqliteUnique:
		return true
	default:
		return false
	}
}
