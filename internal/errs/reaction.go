package errs

import (
	"net/http"

	"github.com/a-bazrkar/love-backend-go/internal/packages/errcore"
)

type Reaction struct{}

func (Reaction) NotFound() errcore.Definition {
	return errcore.Def(ReactionNotFound, errcore.CategoryNotFound, "Reaction not found", http.StatusNotFound, errcore.LogInfo, false, false)
}

func (Reaction) AlreadyExists() errcore.Definition {
	return errcore.Def(ReactionAlreadyExists, errcore.CategoryConflict, "Reaction already exists", http.StatusConflict, errcore.LogInfo, false, false)
}

func (Reaction) AccessDenied() errcore.Definition {
	return errcore.Def(ReactionAccessDenied, errcore.CategoryAuthorization, "Access denied", http.StatusForbidden, errcore.LogWarn, false, false)
}
