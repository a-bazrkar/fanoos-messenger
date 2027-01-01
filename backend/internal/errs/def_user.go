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

func (User) NotAcceptingMessages() errcore.Definition {
	return errcore.Def(UserNotAcceptingMessagesCode, UserNotAcceptingMessagesKey, AuthorizationCategory, "This user is not accepting messages")
}

func (User) NotAcceptingFriendRequests() errcore.Definition {
	return errcore.Def(UserNotAcceptingFriendRequestsCode, UserNotAcceptingFriendRequestsKey, AuthorizationCategory, "This user is not accepting friend requests")
}

func (User) NotAcceptingGroupInvites() errcore.Definition {
	return errcore.Def(UserNotAcceptingGroupInvitesCode, UserNotAcceptingGroupInvitesKey, AuthorizationCategory, "This user is not accepting group invites")
}

func (User) WatchLimitExceeded() errcore.Definition {
	return errcore.Def(UserWatchLimitExceededCode, UserWatchLimitExceededKey, ValidationCategory, "Too many watched users")
}
