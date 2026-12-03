package model

type Message struct {
	ID             int64
	ConversationID int64
	SenderID       int64
	IdempotencyKey *string
	Kind           string
	CreatedAt      int64
	UpdatedAt      int64
	DeletedAt      *int64

	// relations
	Conversation *Conversation  `gorm:"foreignKey:ConversationID"`
	Sender       *User          `gorm:"foreignKey:SenderID"`
	Text         *TextMessage   `gorm:"foreignKey:MessageID"`
	System       *SystemMessage `gorm:"foreignKey:MessageID"`
	Reactions    []Reaction
}

func (Message) TableName() string {
	return "messages"
}

type TextMessage struct {
	MessageID           int64 `gorm:"primaryKey"`
	Content             *string
	ReplyToMessageID    *int64
	ForwardedFromUserID *int64
	EditedAt            *int64

	// relations
	Message           *Message `gorm:"foreignKey:MessageID"`
	ReplyToMessage    *Message `gorm:"foreignKey:ReplyToMessageID"`
	ForwardedFromUser *User    `gorm:"foreignKey:ForwardedFromUserID"`
	Attachments       []Attachment
}

func (TextMessage) TableName() string {
	return "text_messages"
}

type SystemMessage struct {
	MessageID int64 `gorm:"primaryKey"`
	Event     string
	Data      *string

	// relations
	Message *Message `gorm:"foreignKey:MessageID"`
}

func (SystemMessage) TableName() string {
	return "system_messages"
}
