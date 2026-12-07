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
	Text         *MessageText   `gorm:"foreignKey:MessageID"`
	System       *MessageSystem `gorm:"foreignKey:MessageID"`
	Reactions    []MessageReaction
}

func (Message) TableName() string {
	return "messages"
}

type MessageText struct {
	MessageID            int64 `gorm:"primaryKey"`
	Content              *string
	ReplyToMessageTextID *int64
	ForwardedFromUserID  *int64
	EditedAt             *int64

	// relations
	Message            *Message     `gorm:"foreignKey:MessageID"`
	ReplyToMessageText *MessageText `gorm:"foreignKey:ReplyToMessageTextID"`
	ForwardedFromUser  *User        `gorm:"foreignKey:ForwardedFromUserID"`
	Attachments        []MessageTextAttachment
}

func (MessageText) TableName() string {
	return "message_texts"
}

type MessageTextAttachment struct {
	MessageTextID int64 `gorm:"primaryKey"`
	FileID        int64 `gorm:"primaryKey"`
	Position      int64

	// relations
	File *File `gorm:"foreignKey:FileID"`
}

func (MessageTextAttachment) TableName() string {
	return "message_text_attachments"
}

type MessageTextMention struct {
	MessageTextID int64 `gorm:"primaryKey"`
	UserID        int64 `gorm:"primaryKey"`

	// relations
	MessageText *MessageText `gorm:"foreignKey:MessageTextID"`
	User        *User
}

func (MessageTextMention) TableName() string {
	return "message_text_mentions"
}

type MessageTextPin struct {
	ConversationID int64 `gorm:"primaryKey"`
	MessageTextID  int64 `gorm:"primaryKey"`
	PinnedBy       int64
	PinnedAt       int64

	// relations
	Conversation *Conversation `gorm:"foreignKey:ConversationID"`
	MessageText  *MessageText  `gorm:"foreignKey:MessageTextID"`
	PinnedByUser *User         `gorm:"foreignKey:PinnedBy"`
}

func (MessageTextPin) TableName() string {
	return "message_text_pins"
}

type MessageTextMemberDelete struct {
	MessageTextID int64 `gorm:"primaryKey"`
	MemberID      int64 `gorm:"primaryKey"`
	DeletedAt     int64

	// relations
	MessageText *MessageText `gorm:"foreignKey:MessageTextID"`
	Member      *Member      `gorm:"foreignKey:MemberID"`
}

func (MessageTextMemberDelete) TableName() string {
	return "message_text_member_deletes"
}

type MessageSystem struct {
	MessageID int64 `gorm:"primaryKey"`
	Event     string
	Data      *string

	// relations
	Message *Message `gorm:"foreignKey:MessageID"`
}

func (MessageSystem) TableName() string {
	return "message_systems"
}

type MessageReaction struct {
	MessageID int64  `gorm:"primaryKey"`
	UserID    int64  `gorm:"primaryKey"`
	Emoji     string `gorm:"primaryKey"`
	CreatedAt int64

	// relations
	Message *Message `gorm:"foreignKey:MessageID"`
	User    *User    `gorm:"foreignKey:UserID"`
}

func (MessageReaction) TableName() string {
	return "message_reactions"
}
