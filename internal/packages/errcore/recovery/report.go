package recovery

import (
	"context"
	"fmt"

	"github.com/a-bazrkar/love-backend-go/internal/packages/errcore"
	"github.com/a-bazrkar/love-backend-go/internal/packages/errcore/classify"
	"github.com/a-bazrkar/love-backend-go/internal/packages/logger"
)

// report classifies a panic as internal.panic_recovered, attaches the Go stack, and logs once.
func report(log logger.Logger, value any, stack []byte, ctx context.Context, scope classify.Scope) classify.Classification {
	err := errcore.Wrap(ctx, errcore.InternalPanicRecoveredKey, panicCause(value))
	class := classify.Classify(err)
	class.Stack = string(stack)
	classify.Log(log, class, ctx, scope)
	return class
}

// panicCause keeps an error panic as the cause. Any other value is formatted.
func panicCause(value any) error {
	if err, ok := value.(error); ok && err != nil {
		return err
	}
	return fmt.Errorf("%v", value)
}
