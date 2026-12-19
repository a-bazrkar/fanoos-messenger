package response

import "github.com/a-bazrkar/fanoos-messenger/backend/internal/global/id"

// MessageRef is the payload of message.deleted.
type MessageRef struct {
	ConversationID id.Conversation `json:"conversation_id"`
	MessageID      id.Message      `json:"message_id"`
}

// TypingData is the payload of typing.
type TypingData struct {
	ConversationID id.Conversation `json:"conversation_id"`
	UserID         id.User         `json:"user_id"`
}
