package errs

import (
	"net/http"

	"github.com/a-bazrkar/love-backend-go/internal/packages/errcore"
)

type User struct{}

func (User) NotFound() errcore.Definition {
	return errcore.Def(UserNotFound, errcore.CategoryNotFound, "User not found", http.StatusNotFound, errcore.LogInfo, false, false)
}

func (User) AlreadyExists() errcore.Definition {
	return errcore.Def(UserAlreadyExists, errcore.CategoryConflict, "User already exists", http.StatusConflict, errcore.LogInfo, false, false)
}

func (User) InvalidCredentials() errcore.Definition {
	return errcore.DefClose(UserInvalidCredentials, errcore.CategoryAuthentication, "Invalid credentials", http.StatusUnauthorized, errcore.LogWarn, false, false, errcore.CloseCodeAuth)
}

func (User) AccountDisabled() errcore.Definition {
	return errcore.Def(UserAccountDisabled, errcore.CategoryAuthorization, "Account is disabled", http.StatusForbidden, errcore.LogWarn, false, false)
}
