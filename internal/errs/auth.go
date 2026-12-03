package errs

import (
	"net/http"

	"github.com/a-bazrkar/love-backend-go/internal/packages/errcore"
)

type Auth struct{}

func (Auth) Unauthorized() errcore.Definition {
	return errcore.DefClose(AuthUnauthorized, errcore.CategoryAuthentication, "Authentication required", http.StatusUnauthorized, errcore.LogWarn, false, false, errcore.CloseCodeAuth)
}

func (Auth) Forbidden() errcore.Definition {
	return errcore.Def(AuthForbidden, errcore.CategoryAuthorization, "You do not have permission", http.StatusForbidden, errcore.LogWarn, false, false)
}

func (Auth) TokenExpired() errcore.Definition {
	return errcore.DefClose(AuthTokenExpired, errcore.CategoryAuthentication, "Token has expired", http.StatusUnauthorized, errcore.LogWarn, false, false, errcore.CloseCodeAuth)
}

func (Auth) InvalidToken() errcore.Definition {
	return errcore.DefClose(AuthInvalidToken, errcore.CategoryAuthentication, "Invalid token", http.StatusUnauthorized, errcore.LogWarn, false, false, errcore.CloseCodeAuth)
}
