package errs

import "github.com/a-bazrkar/love-backend-go/internal/packages/errcore"

type Member struct{}

func (Member) NotFound() errcore.Definition {
	return errcore.Def(MemberNotFoundCode, MemberNotFoundKey, NotFoundCategory, "Member not found")
}
