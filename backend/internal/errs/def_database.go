package errs

import "github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/errcore"

type Database struct{}

func (Database) QueryFailed() errcore.Definition {
	return errcore.Def(DatabaseQueryFailedCode, DatabaseQueryFailedKey, DatabaseCategory, "A database operation failed")
}

func (Database) ConnectionFailed() errcore.Definition {
	return errcore.Def(DatabaseConnectionFailedCode, DatabaseConnectionFailedKey, DatabaseCategory, "The database is unavailable").WithAlert()
}

func (Database) Busy() errcore.Definition {
	return errcore.Def(DatabaseBusyCode, DatabaseBusyKey, DatabaseCategory, "The database is busy").SetRetryable(errcore.SendServerOnly)
}

func (Database) NotFound() errcore.Definition {
	return errcore.Def(DatabaseNotFoundCode, DatabaseNotFoundKey, DatabaseCategory, "The requested record was not found")
}

func (Database) Conflict() errcore.Definition {
	return errcore.Def(DatabaseConflictCode, DatabaseConflictKey, DatabaseCategory, "The record conflicts with an existing row")
}
