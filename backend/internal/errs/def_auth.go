package errs

import "github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/errcore"

type Auth struct{}

func (Auth) Unauthorized() errcore.Definition {
	return errcore.Def(AuthUnauthorizedCode, AuthUnauthorizedKey, AuthenticationCategory, "Authentication required").CloseSocket(errcore.CloseWithoutEvent)
}

func (Auth) Forbidden() errcore.Definition {
	return errcore.Def(AuthForbiddenCode, AuthForbiddenKey, AuthorizationCategory, "You do not have permission")
}

func (Auth) TokenExpired() errcore.Definition {
	return errcore.Def(AuthTokenExpiredCode, AuthTokenExpiredKey, AuthenticationCategory, "Token has expired").CloseSocket(errcore.CloseWithoutEvent)
}

func (Auth) InvalidToken() errcore.Definition {
	return errcore.Def(AuthInvalidTokenCode, AuthInvalidTokenKey, AuthenticationCategory, "Invalid token").CloseSocket(errcore.CloseWithoutEvent)
}

func (Auth) SessionLimit() errcore.Definition {
	return errcore.Def(AuthSessionLimitCode, AuthSessionLimitKey, ConflictCategory, "Active session limit reached")
}
