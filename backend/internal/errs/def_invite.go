package errs

import "github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/errcore"

type Invite struct{}

func (Invite) NotFound() errcore.Definition {
	return errcore.Def(InviteNotFoundCode, InviteNotFoundKey, NotFoundCategory, "Invite not found")
}

func (Invite) AlreadyExists() errcore.Definition {
	return errcore.Def(InviteAlreadyExistsCode, InviteAlreadyExistsKey, ConflictCategory, "Invite already exists")
}

func (Invite) AccessDenied() errcore.Definition {
	return errcore.Def(InviteAccessDeniedCode, InviteAccessDeniedKey, AuthorizationCategory, "Access denied")
}
