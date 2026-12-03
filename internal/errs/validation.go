package errs

import (
	"net/http"

	"github.com/a-bazrkar/love-backend-go/internal/packages/errcore"
)

type Validation struct{}

func (Validation) InvalidInput() errcore.Definition {
	return errcore.Def(ValidationInvalidInput, errcore.CategoryValidation, "Invalid input", http.StatusBadRequest, errcore.LogInfo, false, false)
}

func (Validation) MissingField() errcore.Definition {
	return errcore.Def(ValidationMissingField, errcore.CategoryValidation, "A required field is missing", http.StatusBadRequest, errcore.LogInfo, false, false)
}

func (Validation) RateLimitExceeded() errcore.Definition {
	return errcore.Def(RateLimitExceeded, errcore.CategoryRateLimit, "Rate limit exceeded", http.StatusTooManyRequests, errcore.LogWarn, true, false)
}
