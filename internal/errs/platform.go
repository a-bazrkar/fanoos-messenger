package errs

import (
	"net/http"

	"github.com/a-bazrkar/love-backend-go/internal/packages/errcore"
)

type Platform struct{}

func (Platform) QueryFailed() errcore.Definition {
	return errcore.Def(DatabaseQueryFailed, errcore.CategoryDatabase, "A database operation failed", http.StatusInternalServerError, errcore.LogError, false, false)
}

func (Platform) ConnectionFailed() errcore.Definition {
	return errcore.Def(DatabaseConnectionFailed, errcore.CategoryDatabase, "The database is unavailable", http.StatusInternalServerError, errcore.LogError, true, true)
}

func (Platform) ServiceUnavailable() errcore.Definition {
	return errcore.Def(ExternalServiceUnavailable, errcore.CategoryExternal, "The service is temporarily unavailable", http.StatusServiceUnavailable, errcore.LogError, true, false)
}
