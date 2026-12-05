package model

type JoinRequest struct {
	ID                  int64
	GroupConversationID int64
	UserID              int64
	Status              string
	CreatedAt           int64
	UpdatedAt           int64

	// relations
	Group *GroupConversation `gorm:"foreignKey:GroupConversationID"`
	User  *User
}

func (JoinRequest) TableName() string {
	return "join_requests"
}
