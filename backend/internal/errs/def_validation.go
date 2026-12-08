package errs

import "github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/errcore"

type Validation struct{}

func (Validation) InvalidInput() errcore.Definition {
	return errcore.Def(ValidationInvalidInputCode, ValidationInvalidInputKey, ValidationCategory, "Invalid input")
}

func (Validation) MissingField() errcore.Definition {
	return errcore.Def(ValidationMissingFieldCode, ValidationMissingFieldKey, ValidationCategory, "A required field is missing")
}

func (Validation) RateLimitExceeded() errcore.Definition {
	return errcore.Def(RateLimitExceededCode, RateLimitExceededKey, RateLimitCategory, "Rate limit exceeded").SetRetryable(errcore.SendClientAndServer)
}
