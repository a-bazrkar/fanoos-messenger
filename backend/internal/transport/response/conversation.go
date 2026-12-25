package response

import (
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/id"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/model"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/timer"
)

// Conversation is the shape of a conversation a client sees.
type Conversation struct {
	ID        id.Conversation     `json:"id"`
	Type      string              `json:"type"`
	CreatedBy id.User             `json:"created_by"`
	CreatedAt timer.Millis        `json:"created_at"`
	UpdatedAt timer.Millis        `json:"updated_at"`
	DeletedAt *timer.Millis       `json:"deleted_at"`
	Direct    *ConversationDirect `json:"direct"`
	Group     *ConversationGroup  `json:"group"`
	Members   []Member            `json:"members"`
}

// ConversationDirect is the direct-pair payload nested on a conversation.
type ConversationDirect struct {
	UserAID id.User `json:"user_a_id"`
	UserBID id.User `json:"user_b_id"`
}

// ConversationGroup is the group payload nested on a conversation.
type ConversationGroup struct {
	Name             string   `json:"name"`
	Description      *string  `json:"description"`
	AvatarFileID     *id.File `json:"avatar_file_id"`
	IsHistoryVisible bool     `json:"is_history_visible"`
}

// Invite is the shape of a group invite a client sees.
type Invite struct {
	Code           string          `json:"code"`
	ConversationID id.Conversation `json:"conversation_id"`
	CreatedBy      id.User         `json:"created_by"`
	MaxUses        *int64          `json:"max_uses"`
	UseCount       int64           `json:"use_count"`
	ExpiresAt      *timer.Millis   `json:"expires_at"`
	RevokedAt      *timer.Millis   `json:"revoked_at"`
	CreatedAt      timer.Millis    `json:"created_at"`
}

// JoinRequest is the shape of a group join request a client sees.
type JoinRequest struct {
	ID             id.JoinRequest  `json:"id"`
	ConversationID id.Conversation `json:"conversation_id"`
	UserID         id.User         `json:"user_id"`
	Status         string          `json:"status"`
	CreatedAt      timer.Millis    `json:"created_at"`
	UpdatedAt      timer.Millis    `json:"updated_at"`
	User           *User           `json:"user"`
}

// Conversation builds a client conversation from fields already loaded on c.
func (b *Builder) Conversation(c model.Conversation, now timer.Millis) Conversation {
	out := Conversation{
		ID:        c.ID,
		Type:      string(c.Type),
		CreatedBy: c.CreatedBy,
		CreatedAt: c.CreatedAt,
		UpdatedAt: c.UpdatedAt,
		DeletedAt: c.DeletedAt,
	}
	if c.Direct != nil {
		out.Direct = &ConversationDirect{
			UserAID: c.Direct.UserAID,
			UserBID: c.Direct.UserBID,
		}
	}
	if c.Group != nil {
		out.Group = &ConversationGroup{
			Name:             c.Group.Name,
			Description:      c.Group.Description,
			AvatarFileID:     c.Group.AvatarFileID,
			IsHistoryVisible: c.Group.IsHistoryVisible,
		}
	}
	if c.Members != nil {
		out.Members = make([]Member, 0, len(c.Members))
		for _, member := range c.Members {
			out.Members = append(out.Members, b.Member(member, now))
		}
	}
	return out
}

// Invite builds a client invite from fields already loaded on invite.
func (b *Builder) Invite(invite model.ConversationGroupInvite) Invite {
	return Invite{
		Code:           invite.Code,
		ConversationID: invite.ConversationGroupID,
		CreatedBy:      invite.CreatedBy,
		MaxUses:        invite.MaxUses,
		UseCount:       invite.UseCount,
		ExpiresAt:      invite.ExpiresAt,
		RevokedAt:      invite.RevokedAt,
		CreatedAt:      invite.CreatedAt,
	}
}

// JoinRequest builds a client join request from fields already loaded on r.
func (b *Builder) JoinRequest(r model.ConversationGroupMembershipRequest) JoinRequest {
	out := JoinRequest{
		ID:             r.ID,
		ConversationID: r.ConversationGroupID,
		UserID:         r.UserID,
		Status:         string(r.Status),
		CreatedAt:      r.CreatedAt,
		UpdatedAt:      r.UpdatedAt,
	}
	if r.User != nil {
		user := b.User(*r.User)
		out.User = &user
	}
	return out
}
