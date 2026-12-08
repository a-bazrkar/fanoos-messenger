package errs

import "github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/errcore"

type Internal struct{}

func (Internal) UnexpectedError() errcore.Definition {
	return errcore.Def(InternalUnexpectedErrorCode, InternalUnexpectedErrorKey, InternalCategory, "An unexpected error occurred").WithAlert()
}

func (Internal) PanicRecovered() errcore.Definition {
	return errcore.Def(InternalPanicRecoveredCode, InternalPanicRecoveredKey, InternalCategory, "An unexpected error occurred").WithAlert()
}

func (Internal) ContextCanceled() errcore.Definition {
	return errcore.Def(ContextCanceledCode, ContextCanceledKey, InternalCategory, "The request was canceled")
}

func (Internal) ContextDeadlineExceeded() errcore.Definition {
	return errcore.Def(ContextDeadlineExceededCode, ContextDeadlineExceededKey, InternalCategory, "The request deadline was exceeded")
}
