package errs

import (
	"net/http"

	"github.com/a-bazrkar/love-backend-go/internal/packages/errcore"
)

type Message struct{}

func (Message) NotFound() errcore.Definition {
	return errcore.Def(MessageNotFound, errcore.CategoryNotFound, "Message not found", http.StatusNotFound, errcore.LogInfo, false, false)
}

func (Message) SendFailed() errcore.Definition {
	return errcore.Def(MessageSendFailed, errcore.CategoryInternal, "Unable to send message", http.StatusInternalServerError, errcore.LogError, false, false)
}

func (Message) InvalidContent() errcore.Definition {
	return errcore.Def(MessageInvalidContent, errcore.CategoryValidation, "Invalid message content", http.StatusBadRequest, errcore.LogInfo, false, false)
}

func (Message) AccessDenied() errcore.Definition {
	return errcore.Def(MessageAccessDenied, errcore.CategoryAuthorization, "Access denied", http.StatusForbidden, errcore.LogWarn, false, false)
}
