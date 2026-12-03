package errs

import (
	"net/http"

	"github.com/a-bazrkar/love-backend-go/internal/packages/errcore"
)

type Member struct{}

func (Member) NotFound() errcore.Definition {
	return errcore.Def(MemberNotFound, errcore.CategoryNotFound, "Member not found", http.StatusNotFound, errcore.LogInfo, false, false)
}

func (Member) AlreadyExists() errcore.Definition {
	return errcore.Def(MemberAlreadyExists, errcore.CategoryConflict, "Member already exists", http.StatusConflict, errcore.LogInfo, false, false)
}

func (Member) AccessDenied() errcore.Definition {
	return errcore.Def(MemberAccessDenied, errcore.CategoryAuthorization, "Access denied", http.StatusForbidden, errcore.LogWarn, false, false)
}
