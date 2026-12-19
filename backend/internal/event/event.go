package event

import (
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/constant"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/id"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/model"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/transport/response"
)

// Event is a named push payload. Name is the client event type.
type Event struct {
	Name constant.EventName
	Data any
}

// Factory builds push events from loaded models.
type Factory struct {
	b *response.Builder
}

// NewFactory returns an event factory backed by b.
func NewFactory(b *response.Builder) *Factory {
	return &Factory{b: b}
}

// MessageCreated builds a message.created event.
func (f *Factory) MessageCreated(m model.Message) Event {
	return Event{Name: constant.EventMessageCreated, Data: f.b.Message(m)}
}

// MessageDeleted builds a message.deleted event.
func (f *Factory) MessageDeleted(conv id.Conversation, msg id.Message) Event {
	return Event{
		Name: constant.EventMessageDeleted,
		Data: response.MessageRef{ConversationID: conv, MessageID: msg},
	}
}

// Typing builds a typing event.
func (f *Factory) Typing(conv id.Conversation, user id.User) Event {
	return Event{
		Name: constant.EventTyping,
		Data: response.TypingData{ConversationID: conv, UserID: user},
	}
}
