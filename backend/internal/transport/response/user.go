package response

import (
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/id"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/model"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/timer"
)

// User is the public profile a client sees.
type User struct {
	ID           id.User       `json:"id"`
	Username     string        `json:"username"`
	DisplayName  string        `json:"display_name"`
	AvatarFileID *id.File      `json:"avatar_file_id"`
	Status       string        `json:"status"`
	LastSeenAt   *timer.Millis `json:"last_seen_at"`
	Avatar       *File         `json:"avatar"`
}

// Account is the authenticated user's own profile.
type Account struct {
	ID           id.User       `json:"id"`
	Username     string        `json:"username"`
	DisplayName  string        `json:"display_name"`
	AvatarFileID *id.File      `json:"avatar_file_id"`
	Status       string        `json:"status"`
	LastSeenAt   *timer.Millis `json:"last_seen_at"`
	Email        string        `json:"email"`
	CreatedAt    timer.Millis  `json:"created_at"`
	UpdatedAt    timer.Millis  `json:"updated_at"`
	Avatar       *File         `json:"avatar"`
}

// Friendship is the shape of a friendship a client sees.
type Friendship struct {
	ID          id.Friendship `json:"id"`
	RequesterID id.User       `json:"requester_id"`
	AddresseeID id.User       `json:"addressee_id"`
	Status      string        `json:"status"`
	CreatedAt   timer.Millis  `json:"created_at"`
	UpdatedAt   timer.Millis  `json:"updated_at"`
	Requester   *User         `json:"requester"`
	Addressee   *User         `json:"addressee"`
}

// Block is the shape of a block a client sees.
type Block struct {
	BlockerID id.User      `json:"blocker_id"`
	BlockedID id.User      `json:"blocked_id"`
	BlockedAt timer.Millis `json:"blocked_at"`
	Blocked   *User        `json:"blocked"`
}

// Session is a refresh-token session a client sees.
type Session struct {
	ID         id.RefreshToken `json:"id"`
	DeviceName *string         `json:"device_name"`
	CreatedAt  timer.Millis    `json:"created_at"`
	ExpiresAt  timer.Millis    `json:"expires_at"`
	RevokedAt  *timer.Millis   `json:"revoked_at"`
}

// User builds a public profile from fields already loaded on u.
func (b *Builder) User(u model.User) User {
	out := User{
		ID:           u.ID,
		Username:     u.Username,
		DisplayName:  u.DisplayName,
		AvatarFileID: u.AvatarFileID,
		Status:       string(u.Status),
		LastSeenAt:   u.LastSeenAt,
	}
	if u.AvatarFile != nil {
		avatar := b.File(*u.AvatarFile)
		out.Avatar = &avatar
	}
	return out
}

// Account builds the authenticated user's profile from fields already loaded on u.
func (b *Builder) Account(u model.User) Account {
	out := Account{
		ID:           u.ID,
		Username:     u.Username,
		DisplayName:  u.DisplayName,
		AvatarFileID: u.AvatarFileID,
		Status:       string(u.Status),
		LastSeenAt:   u.LastSeenAt,
		Email:        u.Email,
		CreatedAt:    u.CreatedAt,
		UpdatedAt:    u.UpdatedAt,
	}
	if u.AvatarFile != nil {
		avatar := b.File(*u.AvatarFile)
		out.Avatar = &avatar
	}
	return out
}

// Friendship builds a client friendship from fields already loaded on f.
func (b *Builder) Friendship(f model.UserFriendship) Friendship {
	out := Friendship{
		ID:          f.ID,
		RequesterID: f.RequesterID,
		AddresseeID: f.AddresseeID,
		Status:      string(f.Status),
		CreatedAt:   f.CreatedAt,
		UpdatedAt:   f.UpdatedAt,
	}
	if f.Requester != nil {
		requester := b.User(*f.Requester)
		out.Requester = &requester
	}
	if f.Addressee != nil {
		addressee := b.User(*f.Addressee)
		out.Addressee = &addressee
	}
	return out
}

// Block builds a client block from fields already loaded on block.
func (b *Builder) Block(block model.UserBlock) Block {
	out := Block{
		BlockerID: block.BlockerID,
		BlockedID: block.BlockedID,
		BlockedAt: block.BlockedAt,
	}
	if block.Blocked != nil {
		blocked := b.User(*block.Blocked)
		out.Blocked = &blocked
	}
	return out
}

// Session builds a client session from fields already loaded on s.
func (b *Builder) Session(s model.UserRefreshToken) Session {
	return Session{
		ID:         s.ID,
		DeviceName: s.DeviceName,
		CreatedAt:  s.CreatedAt,
		ExpiresAt:  s.ExpiresAt,
		RevokedAt:  s.RevokedAt,
	}
}
