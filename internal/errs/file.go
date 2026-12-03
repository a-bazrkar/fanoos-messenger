package errs

import (
	"net/http"

	"github.com/a-bazrkar/love-backend-go/internal/packages/errcore"
)

type File struct{}

func (File) NotFound() errcore.Definition {
	return errcore.Def(FileNotFound, errcore.CategoryNotFound, "File not found", http.StatusNotFound, errcore.LogInfo, false, false)
}

func (File) AlreadyExists() errcore.Definition {
	return errcore.Def(FileAlreadyExists, errcore.CategoryConflict, "File already exists", http.StatusConflict, errcore.LogInfo, false, false)
}

func (File) AccessDenied() errcore.Definition {
	return errcore.Def(FileAccessDenied, errcore.CategoryAuthorization, "Access denied", http.StatusForbidden, errcore.LogWarn, false, false)
}
