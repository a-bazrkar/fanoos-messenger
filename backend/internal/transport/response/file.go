package response

import (
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/id"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/model"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/timer"
)

// File is the shape of a file a client sees.
type File struct {
	ID         id.File      `json:"id"`
	UploaderID id.User      `json:"uploader_id"`
	FileName   string       `json:"file_name"`
	MimeType   string       `json:"mime_type"`
	SizeBytes  int64        `json:"size_bytes"`
	Width      *int64       `json:"width"`
	Height     *int64       `json:"height"`
	DurationMs *int64       `json:"duration_ms"`
	Status     string       `json:"status"`
	CreatedAt  timer.Millis `json:"created_at"`
	UpdatedAt  timer.Millis `json:"updated_at"`
}

// File builds a client file from fields already loaded on f.
func (b *Builder) File(f model.File) File {
	return File{
		ID:         f.ID,
		UploaderID: f.UploaderID,
		FileName:   f.FileName,
		MimeType:   f.MimeType,
		SizeBytes:  f.SizeBytes,
		Width:      f.Width,
		Height:     f.Height,
		DurationMs: f.DurationMs,
		Status:     string(f.Status),
		CreatedAt:  f.CreatedAt,
		UpdatedAt:  f.UpdatedAt,
	}
}
