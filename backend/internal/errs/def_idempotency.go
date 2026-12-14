package errs

import "github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/errcore"

type Idempotency struct{}

func (Idempotency) KeyNotFound() errcore.Definition {
	return errcore.Def(IdempotencyKeyNotFoundCode, IdempotencyKeyNotFoundKey, NotFoundCategory, "Idempotency key not found")
}
