package model

import (
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/constant"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/ids"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/timer"
)

type User struct {
	ID           ids.User
	Username     string
	Email        string
	PasswordHash string
	DisplayName  string
	AvatarFileID *ids.File
	Status       constant.UserStatus
	LastSeenAt   *timer.Millis
	CreatedAt    timer.Millis `gorm:"autoCreateTime:false"`
	UpdatedAt    timer.Millis `gorm:"autoUpdateTime:false"`
	DeletedAt    *timer.Millis

	// relations
	AvatarFile *File
}

func (User) TableName() string {
	return "users"
}

type UserRefreshToken struct {
	ID         ids.RefreshToken
	UserID     ids.User
	TokenHash  string
	DeviceName *string
	CreatedAt  timer.Millis `gorm:"autoCreateTime:false"`
	ExpiresAt  timer.Millis
	RevokedAt  *timer.Millis

	// relations
	User *User
}

func (UserRefreshToken) TableName() string {
	return "user_refresh_tokens"
}

type UserFriendship struct {
	ID          ids.Friendship
	RequesterID ids.User
	AddresseeID ids.User
	Status      constant.FriendshipStatus
	CreatedAt   timer.Millis `gorm:"autoCreateTime:false"`
	UpdatedAt   timer.Millis `gorm:"autoUpdateTime:false"`

	// relations
	Requester *User `gorm:"foreignKey:RequesterID"`
	Addressee *User `gorm:"foreignKey:AddresseeID"`
}

func (UserFriendship) TableName() string {
	return "user_friendships"
}

type UserBlock struct {
	BlockerID ids.User `gorm:"primaryKey"`
	BlockedID ids.User `gorm:"primaryKey"`
	BlockedAt timer.Millis

	// relations
	Blocker *User `gorm:"foreignKey:BlockerID"`
	Blocked *User `gorm:"foreignKey:BlockedID"`
}

func (UserBlock) TableName() string {
	return "user_blocks"
}
