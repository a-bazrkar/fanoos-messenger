package model

type Block struct {
	BlockerID int64 `gorm:"primaryKey"`
	BlockedID int64 `gorm:"primaryKey"`
	BlockedAt int64

	// relations
	Blocker *User `gorm:"foreignKey:BlockerID"`
	Blocked *User `gorm:"foreignKey:BlockedID"`
}

func (Block) TableName() string {
	return "blocks"
}
