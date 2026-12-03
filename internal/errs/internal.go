package errs

import (
	"net/http"

	"github.com/a-bazrkar/love-backend-go/internal/packages/errcore"
)

type Internal struct{}

func (Internal) UnexpectedError() errcore.Definition {
	return errcore.Def(InternalUnexpectedError, errcore.CategoryInternal, "An unexpected error occurred", http.StatusInternalServerError, errcore.LogError, false, true)
}

func (Internal) PanicRecovered() errcore.Definition {
	return errcore.Def(InternalPanicRecovered, errcore.CategoryInternal, "An unexpected error occurred", http.StatusInternalServerError, errcore.LogError, false, true)
}
