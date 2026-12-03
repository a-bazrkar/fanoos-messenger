package errs

import (
	"net/http"

	"github.com/a-bazrkar/love-backend-go/internal/packages/errcore"
)

type Invite struct{}

func (Invite) NotFound() errcore.Definition {
	return errcore.Def(InviteNotFound, errcore.CategoryNotFound, "Invite not found", http.StatusNotFound, errcore.LogInfo, false, false)
}

func (Invite) AlreadyExists() errcore.Definition {
	return errcore.Def(InviteAlreadyExists, errcore.CategoryConflict, "Invite already exists", http.StatusConflict, errcore.LogInfo, false, false)
}

func (Invite) AccessDenied() errcore.Definition {
	return errcore.Def(InviteAccessDenied, errcore.CategoryAuthorization, "Access denied", http.StatusForbidden, errcore.LogWarn, false, false)
}
