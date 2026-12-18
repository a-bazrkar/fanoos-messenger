package model

import (
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/constant"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/id"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/timer"
)

type Conversation struct {
	ID             id.Conversation
	Type           constant.ConversationType
	CreatedBy      id.User
	IdempotencyKey *string
	CreatedAt      timer.Millis `gorm:"autoCreateTime:false"`
	UpdatedAt      timer.Millis `gorm:"autoUpdateTime:false"`
	DeletedAt      *timer.Millis

	// relations
	Creator *User               `gorm:"foreignKey:CreatedBy"`
	Direct  *ConversationDirect `gorm:"foreignKey:ConversationID"`
	Group   *ConversationGroup  `gorm:"foreignKey:ConversationID"`
	Members []Member
}

func (Conversation) TableName() string {
	return "conversations"
}

type ConversationDirect struct {
	ConversationID id.Conversation `gorm:"primaryKey"`
	UserAID        id.User
	UserBID        id.User

	// relations
	Conversation *Conversation `gorm:"foreignKey:ConversationID"`
	UserA        *User         `gorm:"foreignKey:UserAID"`
	UserB        *User         `gorm:"foreignKey:UserBID"`
}

func (ConversationDirect) TableName() string {
	return "conversation_directs"
}

type ConversationGroup struct {
	ConversationID   id.Conversation `gorm:"primaryKey"`
	Name             string
	Description      *string
	AvatarFileID     *id.File
	IsHistoryVisible bool

	// relations
	Conversation *Conversation `gorm:"foreignKey:ConversationID"`
	AvatarFile   *File         `gorm:"foreignKey:AvatarFileID"`
}

func (ConversationGroup) TableName() string {
	return "conversation_groups"
}

type ConversationGroupInvite struct {
	Code                string `gorm:"primaryKey"`
	ConversationGroupID id.Conversation
	CreatedBy           id.User
	MaxUses             *int64
	UseCount            int64
	ExpiresAt           *timer.Millis
	RevokedAt           *timer.Millis
	CreatedAt           timer.Millis `gorm:"autoCreateTime:false"`

	// relations
	Group   *ConversationGroup `gorm:"foreignKey:ConversationGroupID"`
	Creator *User              `gorm:"foreignKey:CreatedBy"`
}

func (ConversationGroupInvite) TableName() string {
	return "conversation_group_invites"
}

type ConversationGroupMembershipRequest struct {
	ID                  id.JoinRequest
	ConversationGroupID id.Conversation
	UserID              id.User
	Status              constant.JoinRequestStatus
	CreatedAt           timer.Millis `gorm:"autoCreateTime:false"`
	UpdatedAt           timer.Millis `gorm:"autoUpdateTime:false"`

	// relations
	Group *ConversationGroup `gorm:"foreignKey:ConversationGroupID"`
	User  *User
}

func (ConversationGroupMembershipRequest) TableName() string {
	return "conversation_group_membership_requests"
}
