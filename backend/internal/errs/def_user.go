package errs

import "github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/errcore"

type User struct{}

func (User) NotFound() errcore.Definition {
	return errcore.Def(UserNotFoundCode, UserNotFoundKey, NotFoundCategory, "User not found")
}

func (User) AlreadyExists() errcore.Definition {
	return errcore.Def(UserAlreadyExistsCode, UserAlreadyExistsKey, ConflictCategory, "User already exists")
}

func (User) InvalidCredentials() errcore.Definition {
	return errcore.Def(UserInvalidCredentialsCode, UserInvalidCredentialsKey, AuthenticationCategory, "Invalid credentials").CloseSocket(errcore.CloseWithoutEvent)
}

func (User) AccountDisabled() errcore.Definition {
	return errcore.Def(UserAccountDisabledCode, UserAccountDisabledKey, AuthorizationCategory, "Account is disabled")
}
