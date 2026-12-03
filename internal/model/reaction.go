package model

type Reaction struct {
	MessageID int64  `gorm:"primaryKey"`
	UserID    int64  `gorm:"primaryKey"`
	Emoji     string `gorm:"primaryKey"`
	CreatedAt int64

	// relations
	Message *Message `gorm:"foreignKey:MessageID"`
	User    *User    `gorm:"foreignKey:UserID"`
}

func (Reaction) TableName() string {
	return "reactions"
}
