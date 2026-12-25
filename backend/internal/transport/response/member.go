package response

import (
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/id"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/model"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/timer"
)

// Member is the shape of a conversation member a client sees.
type Member struct {
	ID                     id.Member       `json:"id"`
	ConversationID         id.Conversation `json:"conversation_id"`
	UserID                 id.User         `json:"user_id"`
	LastReadAt             timer.Millis    `json:"last_read_at"`
	LastReadMessageID      *id.Message     `json:"last_read_message_id"`
	ClearedBeforeMessageID *id.Message     `json:"cleared_before_message_id"`
	UpdatedAt              timer.Millis    `json:"updated_at"`
	User                   *User           `json:"user"`
	Direct                 *MemberDirect   `json:"direct"`
	Group                  *MemberGroup    `json:"group"`
}

// MemberDirect is the direct-chat payload nested on a member.
type MemberDirect struct {
	IsClosed bool `json:"is_closed"`
	IsMuted  bool `json:"is_muted"`
}

// MemberGroup is the group payload nested on a member.
type MemberGroup struct {
	Role                    string        `json:"role"`
	NotificationLevel       string        `json:"notification_level"`
	NotificationsMutedUntil *timer.Millis `json:"notifications_muted_until"`
	JoinedAt                timer.Millis  `json:"joined_at"`
	LeftAt                  *timer.Millis `json:"left_at"`
	LeftReason              *string       `json:"left_reason"`
	IsSilenced              bool          `json:"is_silenced"`
	SilencedUntil           *timer.Millis `json:"silenced_until"`
}

// MessagePin is a conversation-level text pin a client sees.
type MessagePin struct {
	ConversationID id.Conversation `json:"conversation_id"`
	MessageID      id.Message      `json:"message_id"`
	PinnedBy       id.User         `json:"pinned_by"`
	PinnedAt       timer.Millis    `json:"pinned_at"`
}

// MemberPin is a per-member text pin a client sees.
type MemberPin struct {
	MessageID id.Message   `json:"message_id"`
	PinnedAt  timer.Millis `json:"pinned_at"`
}

// Member builds a client member from fields already loaded on m.
func (b *Builder) Member(m model.Member, now timer.Millis) Member {
	out := Member{
		ID:                     m.ID,
		ConversationID:         m.ConversationID,
		UserID:                 m.UserID,
		LastReadAt:             m.LastReadAt,
		LastReadMessageID:      m.LastReadMessageID,
		ClearedBeforeMessageID: m.ClearedBeforeMessageID,
		UpdatedAt:              m.UpdatedAt,
	}
	if m.User != nil {
		user := b.User(*m.User)
		out.User = &user
	}
	if m.Direct != nil {
		out.Direct = &MemberDirect{
			IsClosed: m.Direct.IsClosed,
			IsMuted:  m.Direct.IsMuted,
		}
	}
	if m.Group != nil {
		var leftReason *string
		if m.Group.LeftReason != nil {
			reason := string(*m.Group.LeftReason)
			leftReason = &reason
		}
		out.Group = &MemberGroup{
			Role:                    string(m.Group.Role),
			NotificationLevel:       string(m.Group.NotificationLevel),
			NotificationsMutedUntil: m.Group.NotificationsMutedUntil,
			JoinedAt:                m.Group.JoinedAt,
			LeftAt:                  m.Group.LeftAt,
			LeftReason:              leftReason,
			IsSilenced:              m.Group.Silenced(now),
			SilencedUntil:           m.Group.SilencedUntil,
		}
	}
	return out
}

// MessagePin builds a client conversation pin from fields already loaded on p.
func (b *Builder) MessagePin(p model.MessageTextPin) MessagePin {
	return MessagePin{
		ConversationID: p.ConversationID,
		MessageID:      p.MessageTextID,
		PinnedBy:       p.PinnedBy,
		PinnedAt:       p.PinnedAt,
	}
}

// MemberPin builds a client member pin from fields already loaded on p.
func (b *Builder) MemberPin(p model.MemberMessageTextPin) MemberPin {
	return MemberPin{
		MessageID: p.MessageTextID,
		PinnedAt:  p.PinnedAt,
	}
}
