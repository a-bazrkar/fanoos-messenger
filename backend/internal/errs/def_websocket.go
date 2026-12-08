package errs

import "github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/errcore"

type Websocket struct{}

func (Websocket) MethodNotFound() errcore.Definition {
	return errcore.Def(WebsocketMethodNotFoundCode, WebsocketMethodNotFoundKey, NotFoundCategory, "Unknown method")
}

func (Websocket) InvalidMessage() errcore.Definition {
	return errcore.Def(WebsocketInvalidMessageCode, WebsocketInvalidMessageKey, ValidationCategory, "Invalid message")
}

func (Websocket) ConnectionLimit() errcore.Definition {
	return errcore.Def(WebsocketConnectionLimitCode, WebsocketConnectionLimitKey, ExternalCategory, "Too many connections").OverrideLogLevel(errcore.LogWarn).SetRetryable(errcore.SendServerOnly)
}
