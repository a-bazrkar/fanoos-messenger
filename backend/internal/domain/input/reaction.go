package input

import "github.com/a-bazrkar/fanoos-messenger/backend/internal/global/id"

// SetReaction sets the caller's reaction on a message.
type SetReaction struct {
	UserID         id.User
	ConversationID id.Conversation
	MessageID      id.Message
	Emoji          string
}

// RemoveReaction removes the caller's reaction from a message.
type RemoveReaction struct {
	UserID         id.User
	ConversationID id.Conversation
	MessageID      id.Message
}
