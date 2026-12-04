package errs

import "github.com/a-bazrkar/love-backend-go/internal/packages/errcore"

type Internal struct{}

func (Internal) UnexpectedError() errcore.Definition {
	return errcore.Def(InternalUnexpectedErrorCode, InternalUnexpectedErrorKey, InternalCategory, "An unexpected error occurred").WithAlert()
}

func (Internal) PanicRecovered() errcore.Definition {
	return errcore.Def(InternalPanicRecoveredCode, InternalPanicRecoveredKey, InternalCategory, "An unexpected error occurred").WithAlert()
}
