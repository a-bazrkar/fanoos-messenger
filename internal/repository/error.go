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
	sqliteError      = 1
	sqlitePerm       = 3
	sqliteBusy       = 5
	sqliteLocked     = 6
	sqliteReadOnly   = 8
	sqliteIOErr      = 10
	sqliteCorrupt    = 11
	sqliteFull       = 13
	sqliteCantOpen   = 14
	sqliteProtocol   = 15
	sqliteConstraint = 19
	sqliteMismatch   = 20
	sqliteRange      = 25
	sqliteNotADB     = 26

	sqlitePrimaryKey = 1555
	sqliteUnique     = 2067
)

var errNilRow = errors.New("repository: nil row")

func dbErr(ctx context.Context, err error) error {
	if err == nil || errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return err
	}
	return errcore.Wrap(ctx, databaseKey(err), err)
}

// databaseKey selects the database error for a driver failure.
// A code this switch does not name is an unexpected error.
func databaseKey(err error) errcore.Key {
	switch {
	case errors.Is(err, gorm.ErrRecordNotFound):
		return errs.DatabaseNotFoundKey
	case errors.Is(err, gorm.ErrDuplicatedKey):
		return errs.DatabaseConflictKey
	}
	var sqliteErr *sqlite.Error
	if !errors.As(err, &sqliteErr) {
		return errs.InternalUnexpectedErrorKey
	}
	switch sqliteErr.Code() {
	case sqlitePrimaryKey, sqliteUnique:
		return errs.DatabaseConflictKey
	}
	switch sqliteErr.Code() & 0xff {
	case sqliteBusy, sqliteLocked:
		return errs.DatabaseBusyKey
	case sqliteReadOnly, sqliteIOErr, sqliteCorrupt, sqliteFull, sqliteCantOpen, sqliteNotADB, sqlitePerm, sqliteProtocol:
		return errs.DatabaseConnectionFailedKey
	case sqliteConstraint, sqliteError, sqliteMismatch, sqliteRange:
		return errs.DatabaseQueryFailedKey
	default:
		return errs.InternalUnexpectedErrorKey
	}
}

// notFound returns the entity's registered not_found error when the row is missing.
// Any other driver error is classified by dbErr.
func notFound(ctx context.Context, err error, key errcore.Key) error {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return errcore.New(ctx, key)
	}
	return dbErr(ctx, err)
}
