package errs

import "github.com/a-bazrkar/love-backend-go/internal/packages/errcore"

type Member struct{}

func (Member) DirectNotFound() errcore.Definition {
	return errcore.Def(MemberDirectNotFoundCode, MemberDirectNotFoundKey, NotFoundCategory, "Member not found")
}

func (Member) DirectAlreadyExists() errcore.Definition {
	return errcore.Def(MemberDirectAlreadyExistsCode, MemberDirectAlreadyExistsKey, ConflictCategory, "Member already exists")
}

func (Member) DirectAccessDenied() errcore.Definition {
	return errcore.Def(MemberDirectAccessDeniedCode, MemberDirectAccessDeniedKey, AuthorizationCategory, "Access denied")
}

func (Member) GroupNotFound() errcore.Definition {
	return errcore.Def(MemberGroupNotFoundCode, MemberGroupNotFoundKey, NotFoundCategory, "Member not found")
}

func (Member) GroupAlreadyExists() errcore.Definition {
	return errcore.Def(MemberGroupAlreadyExistsCode, MemberGroupAlreadyExistsKey, ConflictCategory, "Member already exists")
}

func (Member) GroupAccessDenied() errcore.Definition {
	return errcore.Def(MemberGroupAccessDeniedCode, MemberGroupAccessDeniedKey, AuthorizationCategory, "Access denied")
}
