package errs

import "github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/errcore"

type Conversation struct{}

func (Conversation) NotFound() errcore.Definition {
	return errcore.Def(ConversationNotFoundCode, ConversationNotFoundKey, NotFoundCategory, "Conversation not found")
}

func (Conversation) AlreadyExists() errcore.Definition {
	return errcore.Def(ConversationAlreadyExistsCode, ConversationAlreadyExistsKey, ConflictCategory, "Conversation already exists")
}

func (Conversation) AccessDenied() errcore.Definition {
	return errcore.Def(ConversationAccessDeniedCode, ConversationAccessDeniedKey, AuthorizationCategory, "Access denied")
}
