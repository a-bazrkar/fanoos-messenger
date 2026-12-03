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
	Direct  *DirectConversation `gorm:"foreignKey:ConversationID"`
	Group   *GroupConversation  `gorm:"foreignKey:ConversationID"`
	Members []Member
}

func (Conversation) TableName() string {
	return "conversations"
}

type DirectConversation struct {
	ConversationID int64 `gorm:"primaryKey"`
	UserAID        int64
	UserBID        int64

	// relations
	Conversation *Conversation `gorm:"foreignKey:ConversationID"`
	UserA        *User         `gorm:"foreignKey:UserAID"`
	UserB        *User         `gorm:"foreignKey:UserBID"`
}

func (DirectConversation) TableName() string {
	return "direct_conversations"
}

type GroupConversation struct {
	ConversationID int64 `gorm:"primaryKey"`
	Name           string
	Description    *string
	AvatarFileID   *int64
	ViewHistory    bool

	// relations
	Conversation *Conversation `gorm:"foreignKey:ConversationID"`
	AvatarFile   *File         `gorm:"foreignKey:AvatarFileID"`
}

func (GroupConversation) TableName() string {
	return "group_conversations"
}
