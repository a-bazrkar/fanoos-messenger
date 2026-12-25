package input

import "github.com/a-bazrkar/fanoos-messenger/backend/internal/global/id"

// ListBlocks lists users the caller has blocked.
type ListBlocks struct {
	UserID id.User
}

// BlockUser blocks another user and drops any friendship between them.
type BlockUser struct {
	UserID  id.User
	OtherID id.User
}

// UnblockUser removes the caller's block on another user.
type UnblockUser struct {
	UserID  id.User
	OtherID id.User
}
