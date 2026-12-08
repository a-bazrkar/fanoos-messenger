package errs

import "github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/errcore"

type Reaction struct{}

func (Reaction) NotFound() errcore.Definition {
	return errcore.Def(ReactionNotFoundCode, ReactionNotFoundKey, NotFoundCategory, "Reaction not found")
}

func (Reaction) AlreadyExists() errcore.Definition {
	return errcore.Def(ReactionAlreadyExistsCode, ReactionAlreadyExistsKey, ConflictCategory, "Reaction already exists")
}

func (Reaction) AccessDenied() errcore.Definition {
	return errcore.Def(ReactionAccessDeniedCode, ReactionAccessDeniedKey, AuthorizationCategory, "Access denied")
}
