package errs

import "github.com/a-bazrkar/love-backend-go/internal/packages/errcore"

type Platform struct{}

func (Platform) QueryFailed() errcore.Definition {
	return errcore.Def(DatabaseQueryFailedCode, DatabaseQueryFailedKey, DatabaseCategory, "A database operation failed")
}

func (Platform) NotFound() errcore.Definition {
	return errcore.Def(DatabaseNotFoundCode, DatabaseNotFoundKey, DatabaseCategory, "The requested record was not found")
}

func (Platform) Conflict() errcore.Definition {
	return errcore.Def(DatabaseConflictCode, DatabaseConflictKey, DatabaseCategory, "The record conflicts with an existing row")
}

func (Platform) ConnectionFailed() errcore.Definition {
	return errcore.Def(DatabaseConnectionFailedCode, DatabaseConnectionFailedKey, DatabaseCategory, "The database is unavailable").SetRetryable(errcore.SendServerOnly).WithAlert()
}

func (Platform) ServiceUnavailable() errcore.Definition {
	return errcore.Def(ExternalServiceUnavailableCode, ExternalServiceUnavailableKey, ExternalCategory, "The service is temporarily unavailable").SetRetryable(errcore.SendServerOnly)
}
