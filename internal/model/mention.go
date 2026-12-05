package model

type MessageMention struct {
	MessageID int64 `gorm:"primaryKey"`
	UserID    int64 `gorm:"primaryKey"`

	// relations
	Message *TextMessage `gorm:"foreignKey:MessageID"`
	User    *User
}

func (MessageMention) TableName() string {
	return "message_mentions"
}
