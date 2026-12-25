package errs

import "github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/errcore"

type RefreshToken struct{}

func (RefreshToken) NotFound() errcore.Definition {
	return errcore.Def(RefreshTokenNotFoundCode, RefreshTokenNotFoundKey, NotFoundCategory, "Refresh token not found")
}
