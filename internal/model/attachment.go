package model

type Attachment struct {
	TextMessageID int64 `gorm:"primaryKey"`
	FileID        int64 `gorm:"primaryKey"`
	Position      int64

	// relations
	File *File `gorm:"foreignKey:FileID"`
}

func (Attachment) TableName() string {
	return "attachments"
}
