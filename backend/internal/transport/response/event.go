package response

import (
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/id"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/model"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/timer"
)

// ================================================
//
//				Payload Types
//
// ================================================

// MessageRef is the payload of message.deleted and message.hidden.
type MessageRef struct {
	ConversationID id.Conversation `json:"conversation_id"`
	MessageID      id.Message      `json:"message_id"`
}

// PinData is the payload of message.pinned and message.unpinned.
type PinData struct {
	ConversationID id.Conversation `json:"conversation_id"`
	MessageID      id.Message      `json:"message_id"`
	Scope          string          `json:"scope"`
	PinnedBy       *id.User        `json:"pinned_by,omitempty"`
	PinnedAt       *timer.Millis   `json:"pinned_at,omitempty"`
}

// ReactionAdded is the payload of reaction.added.
type ReactionAdded struct {
	ConversationID id.Conversation `json:"conversation_id"`
	MessageID      id.Message      `json:"message_id"`
	UserID         id.User         `json:"user_id"`
	Emoji          string          `json:"emoji"`
}

// ReactionRemoved is the payload of reaction.removed.
type ReactionRemoved struct {
	ConversationID id.Conversation `json:"conversation_id"`
	MessageID      id.Message      `json:"message_id"`
	UserID         id.User         `json:"user_id"`
}

// ConversationRef is the payload of conversation.deleted.
type ConversationRef struct {
	ConversationID id.Conversation `json:"conversation_id"`
}

// ConversationRead is the payload of conversation.read.
type ConversationRead struct {
	ConversationID    id.Conversation `json:"conversation_id"`
	UserID            id.User         `json:"user_id"`
	LastReadMessageID *id.Message     `json:"last_read_message_id"`
}

// ConversationCleared is the payload of conversation.cleared.
type ConversationCleared struct {
	ConversationID         id.Conversation `json:"conversation_id"`
	ClearedBeforeMessageID *id.Message     `json:"cleared_before_message_id"`
}

// InviteDeleted is the payload of invite.deleted.
type InviteDeleted struct {
	ConversationID id.Conversation `json:"conversation_id"`
	Code           string          `json:"code"`
}

// FriendshipDeleted is the payload of friendship.deleted.
type FriendshipDeleted struct {
	ID          id.Friendship `json:"id"`
	RequesterID id.User       `json:"requester_id"`
	AddresseeID id.User       `json:"addressee_id"`
}

// BlockRemoved is the payload of block.removed.
type BlockRemoved struct {
	BlockedID id.User `json:"blocked_id"`
}

// UserPresence is the payload of user.presence_changed.
// Status is nil when presence becomes hidden from the recipient.
type UserPresence struct {
	UserID id.User `json:"user_id"`
	Status *string `json:"status"`
}

// UserLastSeen is the payload of user.last_seen_updated.
// LastSeenAt is nil when last seen becomes hidden from the recipient.
type UserLastSeen struct {
	UserID     id.User       `json:"user_id"`
	LastSeenAt *timer.Millis `json:"last_seen_at"`
}

// SessionRevoked is the payload of session.revoked.
type SessionRevoked struct {
	SessionID id.Session `json:"session_id"`
}

// TypingData is the payload of typing.
type TypingData struct {
	ConversationID id.Conversation `json:"conversation_id"`
	UserID         id.User         `json:"user_id"`
}

// ================================================
//
//				Builder Methods
//
// ================================================

// MessageRef builds the payload of message.deleted and message.hidden.
func (b *Builder) MessageRef(conv id.Conversation, msg id.Message) MessageRef {
	return MessageRef{ConversationID: conv, MessageID: msg}
}

// PinData builds the payload of message.pinned and message.unpinned.
func (b *Builder) PinData(conv id.Conversation, msg id.Message, scope string, pinnedBy *id.User, pinnedAt *timer.Millis) PinData {
	return PinData{
		ConversationID: conv,
		MessageID:      msg,
		Scope:          scope,
		PinnedBy:       pinnedBy,
		PinnedAt:       pinnedAt,
	}
}

// ReactionAdded builds the payload of reaction.added.
func (b *Builder) ReactionAdded(conv id.Conversation, msg id.Message, user id.User, emoji string) ReactionAdded {
	return ReactionAdded{
		ConversationID: conv,
		MessageID:      msg,
		UserID:         user,
		Emoji:          emoji,
	}
}

// ReactionRemoved builds the payload of reaction.removed.
func (b *Builder) ReactionRemoved(conv id.Conversation, msg id.Message, user id.User) ReactionRemoved {
	return ReactionRemoved{
		ConversationID: conv,
		MessageID:      msg,
		UserID:         user,
	}
}

// ConversationRef builds the payload of conversation.deleted.
func (b *Builder) ConversationRef(conv id.Conversation) ConversationRef {
	return ConversationRef{ConversationID: conv}
}

// ConversationRead builds the payload of conversation.read.
func (b *Builder) ConversationRead(conv id.Conversation, user id.User, lastRead *id.Message) ConversationRead {
	return ConversationRead{
		ConversationID:    conv,
		UserID:            user,
		LastReadMessageID: lastRead,
	}
}

// ConversationCleared builds the payload of conversation.cleared.
func (b *Builder) ConversationCleared(conv id.Conversation, clearedBefore *id.Message) ConversationCleared {
	return ConversationCleared{
		ConversationID:         conv,
		ClearedBeforeMessageID: clearedBefore,
	}
}

// InviteDeleted builds the payload of invite.deleted.
func (b *Builder) InviteDeleted(conv id.Conversation, code string) InviteDeleted {
	return InviteDeleted{ConversationID: conv, Code: code}
}

// FriendshipDeleted builds the payload of friendship.deleted.
func (b *Builder) FriendshipDeleted(row model.UserFriendship) FriendshipDeleted {
	return FriendshipDeleted{
		ID:          row.ID,
		RequesterID: row.RequesterID,
		AddresseeID: row.AddresseeID,
	}
}

// BlockRemoved builds the payload of block.removed.
func (b *Builder) BlockRemoved(blocked id.User) BlockRemoved {
	return BlockRemoved{BlockedID: blocked}
}

// UserPresence builds the payload of user.presence_changed.
func (b *Builder) UserPresence(userID id.User, status *string) UserPresence {
	return UserPresence{UserID: userID, Status: status}
}

// UserLastSeen builds the payload of user.last_seen_updated.
func (b *Builder) UserLastSeen(userID id.User, lastSeenAt *timer.Millis) UserLastSeen {
	return UserLastSeen{UserID: userID, LastSeenAt: lastSeenAt}
}

// SessionRevoked builds the payload of session.revoked.
func (b *Builder) SessionRevoked(session id.Session) SessionRevoked {
	return SessionRevoked{SessionID: session}
}

// TypingData builds the payload of typing.
func (b *Builder) TypingData(conv id.Conversation, user id.User) TypingData {
	return TypingData{ConversationID: conv, UserID: user}
}
