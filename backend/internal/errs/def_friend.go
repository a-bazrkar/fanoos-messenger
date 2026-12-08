package errs

import "github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/errcore"

type Friend struct{}

func (Friend) NotFound() errcore.Definition {
	return errcore.Def(FriendNotFoundCode, FriendNotFoundKey, NotFoundCategory, "Friend not found")
}

func (Friend) AlreadyExists() errcore.Definition {
	return errcore.Def(FriendAlreadyExistsCode, FriendAlreadyExistsKey, ConflictCategory, "Friend already exists")
}

func (Friend) AccessDenied() errcore.Definition {
	return errcore.Def(FriendAccessDeniedCode, FriendAccessDeniedKey, AuthorizationCategory, "Access denied")
}
