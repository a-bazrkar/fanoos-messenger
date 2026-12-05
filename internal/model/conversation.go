package model

type Conversation struct {
	ID        int64
	Type      string
	CreatedBy int64
	CreatedAt int64
	UpdatedAt int64
	DeletedAt *int64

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
	ConversationID int64 `gorm:"primaryKey"`
	UserAID        int64
	UserBID        int64

	// relations
	Conversation *Conversation `gorm:"foreignKey:ConversationID"`
	UserA        *User         `gorm:"foreignKey:UserAID"`
	UserB        *User         `gorm:"foreignKey:UserBID"`
}

func (ConversationDirect) TableName() string {
	return "conversation_directs"
}

type ConversationGroup struct {
	ConversationID   int64 `gorm:"primaryKey"`
	Name             string
	Description      *string
	AvatarFileID     *int64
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
	ConversationGroupID int64
	CreatedBy           int64
	MaxUses             *int64
	UseCount            int64
	ExpiresAt           *int64
	RevokedAt           *int64
	CreatedAt           int64

	// relations
	Group   *ConversationGroup `gorm:"foreignKey:ConversationGroupID"`
	Creator *User              `gorm:"foreignKey:CreatedBy"`
}

func (ConversationGroupInvite) TableName() string {
	return "conversation_group_invites"
}

type ConversationGroupMembershipRequest struct {
	ID                  int64
	ConversationGroupID int64
	UserID              int64
	Status              string
	CreatedAt           int64
	UpdatedAt           int64

	// relations
	Group *ConversationGroup `gorm:"foreignKey:ConversationGroupID"`
	User  *User
}

func (ConversationGroupMembershipRequest) TableName() string {
	return "conversation_group_membership_requests"
}
