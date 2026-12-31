package errs

import "github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/errcore"

type Session struct{}

func (Session) NotFound() errcore.Definition {
	return errcore.Def(SessionNotFoundCode, SessionNotFoundKey, NotFoundCategory, "Session not found")
}

type SessionToken struct{}

func (SessionToken) NotFound() errcore.Definition {
	return errcore.Def(SessionTokenNotFoundCode, SessionTokenNotFoundKey, NotFoundCategory, "Session token not found")
}

type SessionLog struct{}

func (SessionLog) NotFound() errcore.Definition {
	return errcore.Def(SessionLogNotFoundCode, SessionLogNotFoundKey, NotFoundCategory, "Session log not found")
}
