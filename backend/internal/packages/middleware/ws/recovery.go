package wsmw

import (
	"fmt"
	"runtime/debug"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/errcore"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/errcore/classify"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/logger"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/websocket"
)

// Recovery turns a handler panic into an error event.
// The panic is logged once. The connection stays open.
func Recovery(log logger.Logger) websocket.Middleware {
	if log == nil {
		log = logger.Nop()
	}
	return func(next websocket.Handler) websocket.Handler {
		return func(c *websocket.Context) (result any, err error) {
			defer func() {
				value := recover()
				if value == nil {
					return
				}
				err = errcore.Wrap(contextOf(c), errcore.InternalPanicRecoveredKey, panicErr(value))
				class := classify.Classify(err)
				class.Stack = string(debug.Stack())
				classify.Log(log, class, contextOf(c), classify.Scope{
					Transport: "websocket",
					Component: "websocket",
					Method:    methodOf(c),
				})
				result = nil
				err = websocket.MarkLogged(err)
			}()
			return next(c)
		}
	}
}

func panicErr(value any) error {
	if err, ok := value.(error); ok && err != nil {
		return err
	}
	return fmt.Errorf("%v", value)
}
