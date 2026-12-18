package model

import (
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/constant"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/id"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/timer"
)

type File struct {
	ID         id.File
	UploaderID id.User
	StorageKey string
	FileName   string
	MimeType   string
	SizeBytes  int64
	SHA256     []byte
	Width      *int64
	Height     *int64
	DurationMs *int64
	Status     constant.FileStatus
	CreatedAt  timer.Millis `gorm:"autoCreateTime:false"`
	UpdatedAt  timer.Millis `gorm:"autoUpdateTime:false"`

	// relations
	Uploader *User
}

func (File) TableName() string {
	return "files"
}
