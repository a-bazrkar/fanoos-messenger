package errs

import "github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/errcore"

type Block struct{}

func (Block) NotFound() errcore.Definition {
	return errcore.Def(BlockNotFoundCode, BlockNotFoundKey, NotFoundCategory, "Block not found")
}

func (Block) AlreadyExists() errcore.Definition {
	return errcore.Def(BlockAlreadyExistsCode, BlockAlreadyExistsKey, ConflictCategory, "Block already exists")
}

func (Block) AccessDenied() errcore.Definition {
	return errcore.Def(BlockAccessDeniedCode, BlockAccessDeniedKey, AuthorizationCategory, "Access denied")
}
