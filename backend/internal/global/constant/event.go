package constant

type EventName string

const (
	EventMessageCreated EventName = "message.created"
	EventMessageDeleted EventName = "message.deleted"
	EventTyping         EventName = "typing"
)
