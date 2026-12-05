package errs

import "github.com/a-bazrkar/love-backend-go/internal/packages/errcore"

// NewCategory creates a new category with the given name, HTTP status, and log level.
// The HTTP status is the status code that will be returned to the client.
// The log level is the level of the log that will be written to the log file.
// WithRateLimit sets the category to use the rate limit policy.
// WithInternalServerError masks client responses in that category as internal.unexpected_error.
var (
	ValidationCategory     = errcore.NewCategory("VALIDATION", 400, errcore.LogInfo)
	AuthenticationCategory = errcore.NewCategory("AUTHENTICATION", 401, errcore.LogWarn)
	AuthorizationCategory  = errcore.NewCategory("AUTHORIZATION", 403, errcore.LogWarn)
	NotFoundCategory       = errcore.NewCategory("NOT_FOUND", 404, errcore.LogInfo)
	ConflictCategory       = errcore.NewCategory("CONFLICT", 409, errcore.LogInfo)
	RateLimitCategory      = errcore.NewCategory("RATE_LIMIT", 429, errcore.LogWarn).WithRateLimit()
	DatabaseCategory       = errcore.NewCategory("DATABASE", 500, errcore.LogError).WithInternalServerError()
	InternalCategory       = errcore.NewCategory("INTERNAL", 500, errcore.LogError).WithInternalServerError()
	ExternalCategory       = errcore.NewCategory("EXTERNAL", 503, errcore.LogError)
)
