package errs

import "github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/errcore"

type Platform struct{}

func (Platform) ServiceUnavailable() errcore.Definition {
	return errcore.Def(ExternalServiceUnavailableCode, ExternalServiceUnavailableKey, ExternalCategory, "The service is temporarily unavailable").SetRetryable(errcore.SendServerOnly)
}
