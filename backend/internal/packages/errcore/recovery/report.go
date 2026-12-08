package recovery

import (
	"context"
	"fmt"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/errcore"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/errcore/classify"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/logger"
)

// report classifies a panic as internal.panic_recovered, attaches the Go stack, and logs once.
func report(log logger.Logger, value any, stack []byte, ctx context.Context, scope classify.Scope) classify.Classification {
	// Keep an error panic as the cause; format any other value.
	var cause error
	if err, ok := value.(error); ok && err != nil {
		cause = err
	} else {
		cause = fmt.Errorf("%v", value)
	}

	err := errcore.Wrap(ctx, errcore.InternalPanicRecoveredKey, cause)
	class := classify.Classify(err)
	class.Stack = string(stack)
	classify.Log(log, class, ctx, scope)
	return class
}
