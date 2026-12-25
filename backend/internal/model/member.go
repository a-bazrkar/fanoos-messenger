package model

import (
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/constant"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/id"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/timer"
)

type Member struct {
	ID                     id.Member
	ConversationID         id.Conversation
	UserID                 id.User
	LastReadAt             timer.Millis
	LastReadMessageID      *id.Message
	ClearedBeforeMessageID *id.Message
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
	MemberID id.Member `gorm:"primaryKey"`
	IsClosed bool
	IsMuted  bool

	// relations
	Member *Member `gorm:"foreignKey:MemberID"`
}

func (MemberDirect) TableName() string {
	return "member_directs"
}

type MemberGroup struct {
	MemberID                id.Member `gorm:"primaryKey"`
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

// Silenced reports whether this group member is silenced at now.
func (g MemberGroup) Silenced(now timer.Millis) bool {
	return g.IsSilenced && (g.SilencedUntil == nil || *g.SilencedUntil > now)
}

type MemberMessageDelete struct {
	MessageID id.Message `gorm:"primaryKey"`
	MemberID  id.Member  `gorm:"primaryKey"`
	DeletedAt timer.Millis

	// relations
	Message *Message `gorm:"foreignKey:MessageID"`
	Member  *Member  `gorm:"foreignKey:MemberID"`
}

func (MemberMessageDelete) TableName() string {
	return "member_message_deletes"
}

type MemberMessageTextPin struct {
	MessageTextID id.Message `gorm:"primaryKey"`
	MemberID      id.Member  `gorm:"primaryKey"`
	PinnedAt      timer.Millis

	// relations
	MessageText *MessageText `gorm:"foreignKey:MessageTextID"`
	Member      *Member      `gorm:"foreignKey:MemberID"`
}

func (MemberMessageTextPin) TableName() string {
	return "member_message_text_pins"
}

type MemberUnreadMention struct {
	MemberID  id.Member  `gorm:"primaryKey"`
	MessageID id.Message `gorm:"primaryKey"`

	// relations
	Member  *Member  `gorm:"foreignKey:MemberID"`
	Message *Message `gorm:"foreignKey:MessageID"`
}

func (MemberUnreadMention) TableName() string {
	return "member_unread_mentions"
}

type MemberUnreadReaction struct {
	ReactionID id.Reaction `gorm:"primaryKey"`
	MemberID   id.Member
	MessageID  id.Message

	// relations
	Reaction *MessageReaction `gorm:"foreignKey:ReactionID"`
	Member   *Member          `gorm:"foreignKey:MemberID"`
	Message  *Message         `gorm:"foreignKey:MessageID"`
}

func (MemberUnreadReaction) TableName() string {
	return "member_unread_reactions"
}
