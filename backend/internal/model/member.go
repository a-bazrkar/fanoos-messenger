package model

type Member struct {
	ID                     int64
	ConversationID         int64
	UserID                 int64
	LastReadAt             int64
	LastReadMessageID      *int64
	ClearedBeforeMessageID *int64
	UpdatedAt              int64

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
	MemberID int64 `gorm:"primaryKey"`
	IsClosed bool
	IsMuted  bool

	// relations
	Member *Member `gorm:"foreignKey:MemberID"`
}

func (MemberDirect) TableName() string {
	return "member_directs"
}

type MemberGroup struct {
	MemberID                int64 `gorm:"primaryKey"`
	Role                    string
	NotificationLevel       string
	NotificationsMutedUntil *int64
	JoinedAt                int64
	LeftAt                  *int64
	LeftReason              *string
	IsSilenced              bool
	SilencedUntil           *int64

	// relations
	Member *Member `gorm:"foreignKey:MemberID"`
}

func (MemberGroup) TableName() string {
	return "member_groups"
}
