package model

type Invite struct {
	Code                string `gorm:"primaryKey"`
	GroupConversationID int64
	CreatedBy           int64
	MaxUses             *int64
	UseCount            int64
	ExpiresAt           *int64
	RevokedAt           *int64
	CreatedAt           int64

	// relations
	Group   *GroupConversation `gorm:"foreignKey:GroupConversationID"`
	Creator *User              `gorm:"foreignKey:CreatedBy"`
}

func (Invite) TableName() string {
	return "invites"
}
