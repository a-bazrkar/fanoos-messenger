package errs

import (
	"net/http"

	"github.com/a-bazrkar/love-backend-go/internal/packages/errcore"
)

type Websocket struct{}

func (Websocket) MethodNotFound() errcore.Definition {
	return errcore.Def(WebsocketMethodNotFound, errcore.CategoryNotFound, "Unknown method", http.StatusNotFound, errcore.LogInfo, false, false)
}

func (Websocket) InvalidMessage() errcore.Definition {
	return errcore.Def(WebsocketInvalidMessage, errcore.CategoryValidation, "Invalid message", http.StatusBadRequest, errcore.LogInfo, false, false)
}

func (Websocket) ConnectionLimit() errcore.Definition {
	return errcore.Def(WebsocketConnectionLimit, errcore.CategoryExternal, "Too many connections", http.StatusServiceUnavailable, errcore.LogWarn, true, false)
}
