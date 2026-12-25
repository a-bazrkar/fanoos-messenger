package errs

import "github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/errcore"

type JoinRequest struct{}

func (JoinRequest) NotFound() errcore.Definition {
	return errcore.Def(JoinRequestNotFoundCode, JoinRequestNotFoundKey, NotFoundCategory, "Join request not found")
}
