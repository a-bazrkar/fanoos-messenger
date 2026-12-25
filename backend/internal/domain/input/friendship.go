package input

import "github.com/a-bazrkar/fanoos-messenger/backend/internal/global/id"

// ListFriendships lists the caller's pending and accepted friendships.
type ListFriendships struct {
	UserID id.User
}

// GetFriendship loads the friendship between the caller and another user.
type GetFriendship struct {
	UserID  id.User
	OtherID id.User
}

// SendFriendRequest creates a pending request, or accepts an incoming one.
type SendFriendRequest struct {
	UserID  id.User
	OtherID id.User
}

// AcceptFriendRequest accepts a pending request addressed to the caller.
type AcceptFriendRequest struct {
	UserID  id.User
	OtherID id.User
}

// RemoveFriendship cancels, declines, or unfriends the other user.
type RemoveFriendship struct {
	UserID  id.User
	OtherID id.User
}

// ListMutualFriends lists accepted friends shared with another user.
type ListMutualFriends struct {
	UserID  id.User
	OtherID id.User
}
