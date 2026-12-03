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
	Direct               *DirectMember `gorm:"foreignKey:MemberID"`
	Group                *GroupMember  `gorm:"foreignKey:MemberID"`
}

func (Member) TableName() string {
	return "members"
}

type DirectMember struct {
	MemberID  int64 `gorm:"primaryKey"`
	HasClosed bool
	HasMuted  bool

	// relations
	Member *Member `gorm:"foreignKey:MemberID"`
}

func (DirectMember) TableName() string {
	return "direct_members"
}

type GroupMember struct {
	MemberID                int64 `gorm:"primaryKey"`
	Role                    string
	NotificationLevel       string
	NotificationsMutedUntil *int64
	JoinedAt                int64
	LeftAt                  *int64
	LeftReason              *string
	IsMemberMuted           bool
	MemberMutedUntil        *int64

	// relations
	Member *Member `gorm:"foreignKey:MemberID"`
}

func (GroupMember) TableName() string {
	return "group_members"
}
