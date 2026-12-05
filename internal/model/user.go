package model

type User struct {
	ID           int64
	Username     string
	Email        string
	PasswordHash string
	DisplayName  string
	AvatarFileID *int64
	Status       string
	LastSeenAt   *int64
	CreatedAt    int64
	UpdatedAt    int64
	DeletedAt    *int64

	// relations
	AvatarFile *File
}

func (User) TableName() string {
	return "users"
}
