package model

type User struct {
	ID           int64
	Username     string
	Email        string
	PasswordHash string
	DisplayName  string
	AvatarFileID *int64
	Status       string
	LastSeenAt   *int64
	CreatedAt    int64
	UpdatedAt    int64
	DeletedAt    *int64

	// relations
	AvatarFile *File
}

func (User) TableName() string {
	return "users"
}

type UserRefreshToken struct {
	ID         int64
	UserID     int64
	TokenHash  string
	DeviceName *string
	CreatedAt  int64
	ExpiresAt  int64
	RevokedAt  *int64

	// relations
	User *User
}

func (UserRefreshToken) TableName() string {
	return "user_refresh_tokens"
}

type UserFriendship struct {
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

func (UserFriendship) TableName() string {
	return "user_friendships"
}

type UserBlock struct {
	BlockerID int64 `gorm:"primaryKey"`
	BlockedID int64 `gorm:"primaryKey"`
	BlockedAt int64

	// relations
	Blocker *User `gorm:"foreignKey:BlockerID"`
	Blocked *User `gorm:"foreignKey:BlockedID"`
}

func (UserBlock) TableName() string {
	return "user_blocks"
}
