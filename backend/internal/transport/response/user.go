package response

import (
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/domain/output"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/constant"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/id"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/model"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/timer"
)

// User is the public profile a client sees.
type User struct {
	ID           id.User  `json:"id"`
	Username     string   `json:"username"`
	DisplayName  string   `json:"display_name"`
	AvatarFileID *id.File `json:"avatar_file_id"`
	Avatar       *File    `json:"avatar"`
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

// Settings is the authenticated user's privacy and notification settings.
type Settings struct {
	PresenceMode             string       `json:"presence_mode"`
	PresenceVisibility       string       `json:"presence_visibility"`
	LastSeenVisibility       string       `json:"last_seen_visibility"`
	WhoCanMessage            string       `json:"who_can_message"`
	WhoCanSendFriendRequests string       `json:"who_can_send_friend_requests"`
	WhoCanAddToGroups        string       `json:"who_can_add_to_groups"`
	UpdatedAt                timer.Millis `json:"updated_at"`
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

// Auth is the token pair and account returned by register, login, and refresh.
type Auth struct {
	AccessToken  string       `json:"access_token"`
	RefreshToken string       `json:"refresh_token"`
	ExpiresAt    timer.Millis `json:"expires_at"`
	TokenType    string       `json:"token_type"`
	User         Account      `json:"user"`
}

// Session is a client session a client sees.
type Session struct {
	ID         id.Session   `json:"id"`
	Name       *string      `json:"name"`
	LastSeenAt timer.Millis `json:"last_seen_at"`
	CreatedAt  timer.Millis `json:"created_at"`
	Current    bool         `json:"current"`
}

// SessionList is the authenticated user's active sessions.
type SessionList struct {
	Items []Session `json:"items"`
}

// WatchSnapshot is one watched user's visible presence and last seen inside a user.subscribe reply.
type WatchSnapshot struct {
	UserID     id.User       `json:"user_id"`
	Status     *string       `json:"status"`
	LastSeenAt *timer.Millis `json:"last_seen_at"`
}

// UserSubscribeReply is the reply for user.subscribe.
type UserSubscribeReply struct {
	Count int             `json:"count"`
	Limit int             `json:"limit"`
	Items []WatchSnapshot `json:"items"`
}

// UserWatchCount is the reply for user.unsubscribe and user.clear.
type UserWatchCount struct {
	Count int `json:"count"`
	Limit int `json:"limit"`
}

// UserWatchList is the reply for user.list.
type UserWatchList struct {
	Count   int       `json:"count"`
	Limit   int       `json:"limit"`
	UserIDs []id.User `json:"user_ids"`
}

// User builds a public profile from fields already loaded on u.
func (b *Builder) User(u model.User) User {
	out := User{
		ID:           u.ID,
		Username:     u.Username,
		DisplayName:  u.DisplayName,
		AvatarFileID: u.AvatarFileID,
	}
	if u.AvatarFile != nil {
		avatar := b.File(*u.AvatarFile)
		out.Avatar = &avatar
	}
	return out
}

// Account builds the authenticated user's profile from fields already loaded on u.
func (b *Builder) Account(u model.User, status constant.PresenceMode, lastSeenAt *timer.Millis) Account {
	out := Account{
		ID:           u.ID,
		Username:     u.Username,
		DisplayName:  u.DisplayName,
		AvatarFileID: u.AvatarFileID,
		Status:       string(status),
		LastSeenAt:   lastSeenAt,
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

// Auth builds the token response from a successful register, login, or refresh.
func (b *Builder) Auth(a output.Auth) Auth {
	return Auth{
		AccessToken:  a.AccessToken,
		RefreshToken: a.RefreshToken,
		ExpiresAt:    timer.Millis(a.ExpiresAt.UnixMilli()),
		TokenType:    "Bearer",
		User:         b.Account(a.User, a.Status, a.LastSeenAt),
	}
}

// Settings builds the authenticated user's settings from fields already loaded on s.
func (b *Builder) Settings(s model.UserSettings) Settings {
	return Settings{
		PresenceMode:             string(s.PresenceMode),
		PresenceVisibility:       string(s.PresenceVisibility),
		LastSeenVisibility:       string(s.LastSeenVisibility),
		WhoCanMessage:            string(s.WhoCanMessage),
		WhoCanSendFriendRequests: string(s.WhoCanSendFriendRequests),
		WhoCanAddToGroups:        string(s.WhoCanAddToGroups),
		UpdatedAt:                s.UpdatedAt,
	}
}

// Session builds a client session from fields already loaded on s.
func (b *Builder) Session(s model.UserSession) Session {
	name := s.Name
	if name == nil {
		name = s.UserAgent
	}
	return Session{
		ID:         s.ID,
		Name:       name,
		LastSeenAt: s.LastSeenAt,
		CreatedAt:  s.CreatedAt,
	}
}

// Sessions builds the session list, marking the current session.
func (b *Builder) Sessions(rows []output.Session) SessionList {
	items := make([]Session, 0, len(rows))
	for _, row := range rows {
		item := b.Session(row.Session)
		item.Current = row.Current
		items = append(items, item)
	}
	return SessionList{Items: items}
}

// WatchResult builds a user.subscribe reply from a service WatchResult.
func (b *Builder) WatchResult(res output.WatchResult) UserSubscribeReply {
	items := make([]WatchSnapshot, 0, len(res.Items))
	for _, item := range res.Items {
		var status *string
		if item.Status != nil {
			s := string(*item.Status)
			status = &s
		}
		items = append(items, WatchSnapshot{
			UserID:     item.UserID,
			Status:     status,
			LastSeenAt: item.LastSeenAt,
		})
	}
	return UserSubscribeReply{
		Count: res.Count,
		Limit: res.Limit,
		Items: items,
	}
}

// WatchCount builds a user.unsubscribe or user.clear reply.
func (b *Builder) WatchCount(res output.WatchCount) UserWatchCount {
	return UserWatchCount{Count: res.Count, Limit: res.Limit}
}

// WatchList builds a user.list reply.
func (b *Builder) WatchList(res output.WatchList) UserWatchList {
	ids := res.UserIDs
	if ids == nil {
		ids = []id.User{}
	}
	return UserWatchList{Count: res.Count, Limit: res.Limit, UserIDs: ids}
}
