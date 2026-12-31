package model

import (
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/constant"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/id"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/timer"
)

type User struct {
	ID           id.User
	Username     string
	Email        string
	PasswordHash string
	DisplayName  string
	AvatarFileID *id.File
	CreatedAt    timer.Millis `gorm:"autoCreateTime:false"`
	UpdatedAt    timer.Millis `gorm:"autoUpdateTime:false"`
	DeletedAt    *timer.Millis

	// relations
	AvatarFile *File
}

func (User) TableName() string {
	return "users"
}

type UserSettings struct {
	UserID                   id.User `gorm:"primaryKey"`
	PresenceMode             constant.PresenceMode
	PresenceVisibility       constant.Visibility
	LastSeenVisibility       constant.Visibility
	WhoCanMessage            constant.WhoCanMessage
	WhoCanSendFriendRequests constant.WhoCanSendFriendRequests
	WhoCanAddToGroups        constant.WhoCanAddToGroups
	UpdatedAt                timer.Millis `gorm:"autoUpdateTime:false"`

	// relations
	User *User
}

func (UserSettings) TableName() string {
	return "user_settings"
}

type UserPresence struct {
	UserID     id.User `gorm:"primaryKey"`
	LastSeenAt *timer.Millis

	// relations
	User *User
}

func (UserPresence) TableName() string {
	return "user_presence"
}

type UserSession struct {
	ID         id.Session
	UserID     id.User
	SessionKey string
	Name       *string
	UserAgent  *string
	Platform   *string
	AppVersion *string
	IP         *string
	Country    *string
	City       *string
	CreatedAt  timer.Millis `gorm:"autoCreateTime:false"`
	LastSeenAt timer.Millis
	RevokedAt  *timer.Millis

	// relations
	User *User
}

func (UserSession) TableName() string {
	return "user_sessions"
}

type UserSessionToken struct {
	SessionID        id.Session `gorm:"primaryKey;autoIncrement:false"`
	RefreshTokenHash string
	CreatedAt        timer.Millis `gorm:"autoCreateTime:false"`
	ExpiresAt        timer.Millis
	RotatedAt        *timer.Millis

	// relations
	Session *UserSession
}

func (UserSessionToken) TableName() string {
	return "user_session_tokens"
}

type UserSessionLog struct {
	ID        int64
	SessionID id.Session
	UserID    id.User
	Event     constant.SessionLogEvent
	ReasonKey *constant.SessionLogReasonKey
	TokenHash *string
	IP        *string
	Country   *string
	City      *string
	UserAgent *string
	CreatedAt timer.Millis `gorm:"autoCreateTime:false"`
}

func (UserSessionLog) TableName() string {
	return "user_session_logs"
}

type UserFriendship struct {
	ID          id.Friendship
	RequesterID id.User
	AddresseeID id.User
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
	BlockerID id.User `gorm:"primaryKey"`
	BlockedID id.User `gorm:"primaryKey"`
	BlockedAt timer.Millis

	// relations
	Blocker *User `gorm:"foreignKey:BlockerID"`
	Blocked *User `gorm:"foreignKey:BlockedID"`
}

func (UserBlock) TableName() string {
	return "user_blocks"
}
