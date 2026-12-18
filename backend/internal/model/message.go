package model

import (
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/constant"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/id"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/timer"
)

type Message struct {
	ID             id.Message
	ConversationID id.Conversation
	SenderID       id.User
	IdempotencyKey *string
	Kind           constant.MessageKind
	CreatedAt      timer.Millis `gorm:"autoCreateTime:false"`
	UpdatedAt      timer.Millis `gorm:"autoUpdateTime:false"`
	DeletedAt      *timer.Millis

	// relations
	Conversation *Conversation  `gorm:"foreignKey:ConversationID"`
	Sender       *User          `gorm:"foreignKey:SenderID"`
	Text         *MessageText   `gorm:"foreignKey:MessageID"`
	System       *MessageSystem `gorm:"foreignKey:MessageID"`
	Attachments  []MessageAttachment
	Reactions    []MessageReaction
}

func (Message) TableName() string {
	return "messages"
}

type MessageText struct {
	MessageID           id.Message `gorm:"primaryKey"`
	Content             *string
	ReplyToMessageID    *id.Message
	ForwardedFromUserID *id.User
	EditedAt            *timer.Millis

	// relations
	Message           *Message `gorm:"foreignKey:MessageID"`
	ReplyToMessage    *Message `gorm:"foreignKey:ReplyToMessageID"`
	ForwardedFromUser *User    `gorm:"foreignKey:ForwardedFromUserID"`
}

func (MessageText) TableName() string {
	return "message_texts"
}

type MessageAttachment struct {
	MessageID id.Message `gorm:"primaryKey"`
	FileID    id.File    `gorm:"primaryKey"`
	Position  int64

	// relations
	Message *Message `gorm:"foreignKey:MessageID"`
	File    *File    `gorm:"foreignKey:FileID"`
}

func (MessageAttachment) TableName() string {
	return "message_attachments"
}

type MessageTextPin struct {
	ConversationID id.Conversation `gorm:"primaryKey"`
	MessageTextID  id.Message      `gorm:"primaryKey"`
	PinnedBy       id.User
	PinnedAt       timer.Millis

	// relations
	Conversation *Conversation `gorm:"foreignKey:ConversationID"`
	MessageText  *MessageText  `gorm:"foreignKey:MessageTextID"`
	PinnedByUser *User         `gorm:"foreignKey:PinnedBy"`
}

func (MessageTextPin) TableName() string {
	return "message_text_pins"
}

type MessageSystem struct {
	MessageID id.Message `gorm:"primaryKey"`
	Event     string
	Data      *string

	// relations
	Message *Message `gorm:"foreignKey:MessageID"`
}

func (MessageSystem) TableName() string {
	return "message_systems"
}

type MessageReaction struct {
	ID        id.Reaction
	MessageID id.Message
	UserID    id.User
	Emoji     string
	CreatedAt timer.Millis `gorm:"autoCreateTime:false"`

	// relations
	Message *Message `gorm:"foreignKey:MessageID"`
	User    *User    `gorm:"foreignKey:UserID"`
}

func (MessageReaction) TableName() string {
	return "message_reactions"
}
