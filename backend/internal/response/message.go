package response

import (
	"encoding/json"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/id"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/model"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/timer"
)

// Message is the shape of a message a client sees.
type Message struct {
	ID             id.Message      `json:"id"`
	ConversationID id.Conversation `json:"conversation_id"`
	SenderID       id.User         `json:"sender_id"`
	Kind           string          `json:"kind"`
	CreatedAt      timer.Millis    `json:"created_at"`
	UpdatedAt      timer.Millis    `json:"updated_at"`
	DeletedAt      *timer.Millis   `json:"deleted_at"`
	Text           *MessageText    `json:"text"`
	System         *MessageSystem  `json:"system"`
}

// MessageText is the text payload nested on a client message.
type MessageText struct {
	Content             *string       `json:"content"`
	ReplyToMessageID    *id.Message   `json:"reply_to_message_id"`
	ForwardedFromUserID *id.User      `json:"forwarded_from_user_id"`
	EditedAt            *timer.Millis `json:"edited_at"`
}

// MessageSystem is the system payload nested on a client message.
type MessageSystem struct {
	Event string          `json:"event"`
	Data  json.RawMessage `json:"data"`
}

// Message builds a client message from fields already loaded on m.
func (b *Builder) Message(m model.Message) Message {
	out := Message{
		ID: m.ID, ConversationID: m.ConversationID, SenderID: m.SenderID,
		Kind: string(m.Kind), CreatedAt: m.CreatedAt, UpdatedAt: m.UpdatedAt, DeletedAt: m.DeletedAt,
	}
	if m.DeletedAt != nil {
		return out 
	}
	if m.Text != nil {
		out.Text = &MessageText{
			Content:             m.Text.Content,
			ReplyToMessageID:    m.Text.ReplyToMessageID,
			ForwardedFromUserID: m.Text.ForwardedFromUserID,
			EditedAt:            m.Text.EditedAt,
		}
	}
	if m.System != nil {
		out.System = &MessageSystem{Event: m.System.Event}
		if m.System.Data != nil {
			out.System.Data = json.RawMessage(*m.System.Data)
		}
	}
	return out
}
