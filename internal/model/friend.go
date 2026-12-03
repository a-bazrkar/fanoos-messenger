package model

type Friendship struct {
	ID          int64
	RequesterID int64
	AddresseeID int64
	Status      string
	CreatedAt   int64
	UpdatedAt   int64

	// relations
	Requester *User `gorm:"foreignKey:RequesterID"`
	Addressee *User `gorm:"foreignKey:AddresseeID"`
}

func (Friendship) TableName() string {
	return "friendships"
}
