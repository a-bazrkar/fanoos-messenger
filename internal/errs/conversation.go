package errs

import (
	"net/http"

	"github.com/a-bazrkar/love-backend-go/internal/packages/errcore"
)

type Conversation struct{}

func (Conversation) NotFound() errcore.Definition {
	return errcore.Def(ConversationNotFound, errcore.CategoryNotFound, "Conversation not found", http.StatusNotFound, errcore.LogInfo, false, false)
}

func (Conversation) AlreadyExists() errcore.Definition {
	return errcore.Def(ConversationAlreadyExists, errcore.CategoryConflict, "Conversation already exists", http.StatusConflict, errcore.LogInfo, false, false)
}

func (Conversation) AccessDenied() errcore.Definition {
	return errcore.Def(ConversationAccessDenied, errcore.CategoryAuthorization, "Access denied", http.StatusForbidden, errcore.LogWarn, false, false)
}
