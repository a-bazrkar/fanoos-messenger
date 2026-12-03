package errs

import (
	"net/http"

	"github.com/a-bazrkar/love-backend-go/internal/packages/errcore"
)

type Friend struct{}

func (Friend) NotFound() errcore.Definition {
	return errcore.Def(FriendNotFound, errcore.CategoryNotFound, "Friend not found", http.StatusNotFound, errcore.LogInfo, false, false)
}

func (Friend) AlreadyExists() errcore.Definition {
	return errcore.Def(FriendAlreadyExists, errcore.CategoryConflict, "Friend already exists", http.StatusConflict, errcore.LogInfo, false, false)
}

func (Friend) AccessDenied() errcore.Definition {
	return errcore.Def(FriendAccessDenied, errcore.CategoryAuthorization, "Access denied", http.StatusForbidden, errcore.LogWarn, false, false)
}
