package model

import (
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/constant"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/ids"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/timer"
)

type Message struct {
	ID             ids.Message
	ConversationID ids.Conversation
	SenderID       ids.User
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
	MessageID           ids.Message `gorm:"primaryKey"`
	Content             *string
	ReplyToMessageID    *ids.Message
	ForwardedFromUserID *ids.User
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
	MessageID ids.Message `gorm:"primaryKey"`
	FileID    ids.File    `gorm:"primaryKey"`
	Position  int64

	// relations
	Message *Message `gorm:"foreignKey:MessageID"`
	File    *File    `gorm:"foreignKey:FileID"`
}

func (MessageAttachment) TableName() string {
	return "message_attachments"
}

type MessageTextPin struct {
	ConversationID ids.Conversation `gorm:"primaryKey"`
	MessageTextID  ids.Message      `gorm:"primaryKey"`
	PinnedBy       ids.User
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
	MessageID ids.Message `gorm:"primaryKey"`
	Event     string
	Data      *string

	// relations
	Message *Message `gorm:"foreignKey:MessageID"`
}

func (MessageSystem) TableName() string {
	return "message_systems"
}

type MessageReaction struct {
	ID        ids.Reaction
	MessageID ids.Message
	UserID    ids.User
	Emoji     string
	CreatedAt timer.Millis `gorm:"autoCreateTime:false"`

	// relations
	Message *Message `gorm:"foreignKey:MessageID"`
	User    *User    `gorm:"foreignKey:UserID"`
}

func (MessageReaction) TableName() string {
	return "message_reactions"
}
