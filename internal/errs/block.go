package errs

import (
	"net/http"

	"github.com/a-bazrkar/love-backend-go/internal/packages/errcore"
)

type Block struct{}

func (Block) NotFound() errcore.Definition {
	return errcore.Def(BlockNotFound, errcore.CategoryNotFound, "Block not found", http.StatusNotFound, errcore.LogInfo, false, false)
}

func (Block) AlreadyExists() errcore.Definition {
	return errcore.Def(BlockAlreadyExists, errcore.CategoryConflict, "Block already exists", http.StatusConflict, errcore.LogInfo, false, false)
}

func (Block) AccessDenied() errcore.Definition {
	return errcore.Def(BlockAccessDenied, errcore.CategoryAuthorization, "Access denied", http.StatusForbidden, errcore.LogWarn, false, false)
}
