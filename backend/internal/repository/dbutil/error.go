package dbutil

import (
	"context"
	"errors"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/errs"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/database"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/errcore"
	sqlite "github.com/glebarez/go-sqlite"
	"gorm.io/gorm"
)

var errNilRow = errors.New("dbutil: nil row")

// ClassifyError maps a driver or context failure onto a registered errcore key.
// Callers must only pass a non-nil err. Entity not-found checks stay at the call site.
func ClassifyError(ctx context.Context, err error) error {
	if errors.Is(err, context.Canceled) {
		return errcore.Wrap(ctx, errs.ContextCanceledKey, err)
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return errcore.Wrap(ctx, errs.ContextDeadlineExceededKey, err)
	}
	return errcore.Wrap(ctx, DatabaseKey(err), err)
}

// DatabaseKey selects the database error for a driver failure.
// A code this switch does not name is an unexpected error.
func DatabaseKey(err error) errcore.Key {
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
	case database.SQLitePrimaryKey, database.SQLiteUnique:
		return errs.DatabaseConflictKey
	}

	switch sqliteErr.Code() & 0xff {
	case database.SQLiteBusy, database.SQLiteLocked:
		return errs.DatabaseBusyKey
	case database.SQLiteReadOnly,
		database.SQLiteIOErr,
		database.SQLiteCorrupt,
		database.SQLiteFull,
		database.SQLiteCantOpen,
		database.SQLiteNotADB,
		database.SQLitePerm,
		database.SQLiteProtocol:
		return errs.DatabaseConnectionFailedKey
	case database.SQLiteConstraint, database.SQLiteError, database.SQLiteMismatch, database.SQLiteRange:
		return errs.DatabaseQueryFailedKey
	default:
		return errs.InternalUnexpectedErrorKey
	}
}
