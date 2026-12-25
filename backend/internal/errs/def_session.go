package errs

import "github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/errcore"

type Session struct{}

func (Session) NotFound() errcore.Definition {
	return errcore.Def(SessionNotFoundCode, SessionNotFoundKey, NotFoundCategory, "Session not found")
}
