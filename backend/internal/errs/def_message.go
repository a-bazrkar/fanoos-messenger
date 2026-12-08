package errs

import "github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/errcore"

type Message struct{}

func (Message) NotFound() errcore.Definition {
	return errcore.Def(MessageNotFoundCode, MessageNotFoundKey, NotFoundCategory, "Message not found")
}

func (Message) SendFailed() errcore.Definition {
	return errcore.Def(MessageSendFailedCode, MessageSendFailedKey, InternalCategory, "Unable to send message")
}

func (Message) InvalidContent() errcore.Definition {
	return errcore.Def(MessageInvalidContentCode, MessageInvalidContentKey, ValidationCategory, "Invalid message content")
}

func (Message) AccessDenied() errcore.Definition {
	return errcore.Def(MessageAccessDeniedCode, MessageAccessDeniedKey, AuthorizationCategory, "Access denied")
}
