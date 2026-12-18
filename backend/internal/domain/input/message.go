package input

import "github.com/a-bazrkar/fanoos-messenger/backend/internal/global/id"

// ListMessages is a conversation history page.
type ListMessages struct {
	ConversationID id.Conversation
	Before         *id.Message
	After          *id.Message
	Limit          int
}

// MessagesAround is a window of messages around one anchor.
type MessagesAround struct {
	ConversationID id.Conversation
	Anchor         id.Message
	Limit          int
}
