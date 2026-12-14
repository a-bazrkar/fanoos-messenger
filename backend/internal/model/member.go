package model

import (
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/constant"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/ids"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/timer"
)

type Member struct {
	ID                     ids.Member
	ConversationID         ids.Conversation
	UserID                 ids.User
	LastReadAt             timer.Millis
	LastReadMessageID      *ids.Message
	ClearedBeforeMessageID *ids.Message
	UpdatedAt              timer.Millis `gorm:"autoUpdateTime:false"`

	// relations
	Conversation         *Conversation `gorm:"foreignKey:ConversationID"`
	User                 *User         `gorm:"foreignKey:UserID"`
	LastReadMessage      *Message      `gorm:"foreignKey:LastReadMessageID"`
	ClearedBeforeMessage *Message      `gorm:"foreignKey:ClearedBeforeMessageID"`
	Direct               *MemberDirect `gorm:"foreignKey:MemberID"`
	Group                *MemberGroup  `gorm:"foreignKey:MemberID"`
}

func (Member) TableName() string {
	return "members"
}

type MemberDirect struct {
	MemberID ids.Member `gorm:"primaryKey"`
	IsClosed bool
	IsMuted  bool

	// relations
	Member *Member `gorm:"foreignKey:MemberID"`
}

func (MemberDirect) TableName() string {
	return "member_directs"
}

type MemberGroup struct {
	MemberID                ids.Member `gorm:"primaryKey"`
	Role                    constant.MemberRole
	NotificationLevel       constant.NotificationLevel
	NotificationsMutedUntil *timer.Millis
	JoinedAt                timer.Millis
	LeftAt                  *timer.Millis
	LeftReason              *constant.LeftReason
	IsSilenced              bool
	SilencedUntil           *timer.Millis

	// relations
	Member *Member `gorm:"foreignKey:MemberID"`
}

func (MemberGroup) TableName() string {
	return "member_groups"
}
