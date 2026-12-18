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

type MemberMessageDelete struct {
	MessageID ids.Message `gorm:"primaryKey"`
	MemberID  ids.Member  `gorm:"primaryKey"`
	DeletedAt timer.Millis

	// relations
	Message *Message `gorm:"foreignKey:MessageID"`
	Member  *Member  `gorm:"foreignKey:MemberID"`
}

func (MemberMessageDelete) TableName() string {
	return "member_message_deletes"
}

type MemberMessageTextPin struct {
	MessageTextID ids.Message `gorm:"primaryKey"`
	MemberID      ids.Member  `gorm:"primaryKey"`
	PinnedAt      timer.Millis

	// relations
	MessageText *MessageText `gorm:"foreignKey:MessageTextID"`
	Member      *Member      `gorm:"foreignKey:MemberID"`
}

func (MemberMessageTextPin) TableName() string {
	return "member_message_text_pins"
}

type MemberUnreadMention struct {
	MemberID  ids.Member  `gorm:"primaryKey"`
	MessageID ids.Message `gorm:"primaryKey"`

	// relations
	Member  *Member  `gorm:"foreignKey:MemberID"`
	Message *Message `gorm:"foreignKey:MessageID"`
}

func (MemberUnreadMention) TableName() string {
	return "member_unread_mentions"
}

type MemberUnreadReaction struct {
	ReactionID ids.Reaction `gorm:"primaryKey"`
	MemberID   ids.Member
	MessageID  ids.Message

	// relations
	Reaction *MessageReaction `gorm:"foreignKey:ReactionID"`
	Member   *Member          `gorm:"foreignKey:MemberID"`
	Message  *Message         `gorm:"foreignKey:MessageID"`
}

func (MemberUnreadReaction) TableName() string {
	return "member_unread_reactions"
}
