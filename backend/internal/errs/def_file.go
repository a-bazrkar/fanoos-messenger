package errs

import "github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/errcore"

type File struct{}

func (File) NotFound() errcore.Definition {
	return errcore.Def(FileNotFoundCode, FileNotFoundKey, NotFoundCategory, "File not found")
}

func (File) AlreadyExists() errcore.Definition {
	return errcore.Def(FileAlreadyExistsCode, FileAlreadyExistsKey, ConflictCategory, "File already exists")
}

func (File) AccessDenied() errcore.Definition {
	return errcore.Def(FileAccessDeniedCode, FileAccessDeniedKey, AuthorizationCategory, "Access denied")
}
