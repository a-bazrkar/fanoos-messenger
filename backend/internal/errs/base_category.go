package errs

import "github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/errcore"

// Categories bind an HTTP status and an explicit WebSocket close code.
// CloseSocket copies the category close code onto the definition.
// WithInternalServerError masks client responses in that category as internal.unexpected_error.
var (
	ValidationCategory     = errcore.NewCategory("VALIDATION", 400, 4400, errcore.LogInfo)
	AuthenticationCategory = errcore.NewCategory("AUTHENTICATION", 401, 4401, errcore.LogWarn)
	AuthorizationCategory  = errcore.NewCategory("AUTHORIZATION", 403, 4403, errcore.LogWarn)
	NotFoundCategory       = errcore.NewCategory("NOT_FOUND", 404, 4404, errcore.LogInfo)
	ConflictCategory       = errcore.NewCategory("CONFLICT", 409, 4409, errcore.LogInfo)
	RateLimitCategory      = errcore.NewCategory("RATE_LIMIT", 429, 4429, errcore.LogWarn).WithRateLimit()
	DatabaseCategory       = errcore.NewCategory("DATABASE", 500, 4500, errcore.LogError).WithInternalServerError()
	InternalCategory       = errcore.NewCategory("INTERNAL", 500, 4500, errcore.LogError).WithInternalServerError()
	ExternalCategory       = errcore.NewCategory("EXTERNAL", 503, 4503, errcore.LogError)
)
