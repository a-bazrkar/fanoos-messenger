package event

import (
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/constant"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/id"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/model"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/timer"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/transport/response"
)

// Event is a named push payload. Name is the client event type.
type Event struct {
	Name constant.EventName
	Data any
}

// Factory builds push events from loaded models.
type Factory struct {
	b *response.Builder
}

// NewFactory returns an event factory backed by b.
func NewFactory(b *response.Builder) *Factory {
	return &Factory{b: b}
}

// MessageCreated builds a message.created event.
func (f *Factory) MessageCreated(m model.Message) Event {
	return Event{Name: constant.EventMessageCreated, Data: f.b.Message(m)}
}

// MessageUpdated builds a message.updated event.
func (f *Factory) MessageUpdated(m model.Message) Event {
	return Event{Name: constant.EventMessageUpdated, Data: f.b.Message(m)}
}

// MessageDeleted builds a message.deleted event.
func (f *Factory) MessageDeleted(conv id.Conversation, msg id.Message) Event {
	return Event{Name: constant.EventMessageDeleted, Data: f.b.MessageRef(conv, msg)}
}

// MessageHidden builds a message.hidden event.
func (f *Factory) MessageHidden(conv id.Conversation, msg id.Message) Event {
	return Event{Name: constant.EventMessageHidden, Data: f.b.MessageRef(conv, msg)}
}

// MessagePinned builds a message.pinned event.
func (f *Factory) MessagePinned(conv id.Conversation, msg id.Message, scope constant.Scope, pinnedBy *id.User, pinnedAt *timer.Millis) Event {
	return Event{Name: constant.EventMessagePinned, Data: f.b.PinData(conv, msg, string(scope), pinnedBy, pinnedAt)}
}

// MessageUnpinned builds a message.unpinned event.
func (f *Factory) MessageUnpinned(conv id.Conversation, msg id.Message, scope constant.Scope) Event {
	return Event{Name: constant.EventMessageUnpinned, Data: f.b.PinData(conv, msg, string(scope), nil, nil)}
}

// ReactionAdded builds a reaction.added event.
func (f *Factory) ReactionAdded(conv id.Conversation, msg id.Message, user id.User, emoji string) Event {
	return Event{Name: constant.EventReactionAdded, Data: f.b.ReactionAdded(conv, msg, user, emoji)}
}

// ReactionRemoved builds a reaction.removed event.
func (f *Factory) ReactionRemoved(conv id.Conversation, msg id.Message, user id.User) Event {
	return Event{Name: constant.EventReactionRemoved, Data: f.b.ReactionRemoved(conv, msg, user)}
}

// ConversationCreated builds a conversation.created event.
func (f *Factory) ConversationCreated(c model.Conversation, now timer.Millis) Event {
	return Event{Name: constant.EventConversationCreated, Data: f.b.Conversation(c, now)}
}

// ConversationUpdated builds a conversation.updated event.
func (f *Factory) ConversationUpdated(c model.Conversation, now timer.Millis) Event {
	return Event{Name: constant.EventConversationUpdated, Data: f.b.Conversation(c, now)}
}

// ConversationDeleted builds a conversation.deleted event.
func (f *Factory) ConversationDeleted(conv id.Conversation) Event {
	return Event{Name: constant.EventConversationDeleted, Data: f.b.ConversationRef(conv)}
}

// ConversationRead builds a conversation.read event.
func (f *Factory) ConversationRead(conv id.Conversation, user id.User, lastRead *id.Message) Event {
	return Event{Name: constant.EventConversationRead, Data: f.b.ConversationRead(conv, user, lastRead)}
}

// ConversationCleared builds a conversation.cleared event.
func (f *Factory) ConversationCleared(conv id.Conversation, clearedBefore *id.Message) Event {
	return Event{Name: constant.EventConversationCleared, Data: f.b.ConversationCleared(conv, clearedBefore)}
}

// MemberJoined builds a member.joined event.
func (f *Factory) MemberJoined(m model.Member, now timer.Millis) Event {
	return Event{Name: constant.EventMemberJoined, Data: f.b.Member(m, now)}
}

// MemberUpdated builds a member.updated event.
func (f *Factory) MemberUpdated(m model.Member, now timer.Millis) Event {
	return Event{Name: constant.EventMemberUpdated, Data: f.b.Member(m, now)}
}

// MemberLeft builds a member.left event.
func (f *Factory) MemberLeft(m model.Member, now timer.Millis) Event {
	return Event{Name: constant.EventMemberLeft, Data: f.b.Member(m, now)}
}

// MemberPreferencesUpdated builds a member.preferences_updated event.
func (f *Factory) MemberPreferencesUpdated(m model.Member, now timer.Millis) Event {
	return Event{Name: constant.EventMemberPreferencesUpdated, Data: f.b.Member(m, now)}
}

// JoinRequestSent builds a join_request.sent event.
func (f *Factory) JoinRequestSent(r model.ConversationGroupJoinRequest) Event {
	return Event{Name: constant.EventJoinRequestSent, Data: f.b.JoinRequest(r)}
}

// JoinRequestResolved builds a join_request.resolved event.
func (f *Factory) JoinRequestResolved(r model.ConversationGroupJoinRequest) Event {
	return Event{Name: constant.EventJoinRequestResolved, Data: f.b.JoinRequest(r)}
}

// InviteCreated builds an invite.created event.
func (f *Factory) InviteCreated(invite model.ConversationGroupInvite) Event {
	return Event{Name: constant.EventInviteCreated, Data: f.b.Invite(invite)}
}

// InviteRevoked builds an invite.revoked event.
func (f *Factory) InviteRevoked(invite model.ConversationGroupInvite) Event {
	return Event{Name: constant.EventInviteRevoked, Data: f.b.Invite(invite)}
}

// InviteDeleted builds an invite.deleted event.
func (f *Factory) InviteDeleted(conv id.Conversation, code string) Event {
	return Event{Name: constant.EventInviteDeleted, Data: f.b.InviteDeleted(conv, code)}
}

// FriendshipCreated builds a friendship.created event.
func (f *Factory) FriendshipCreated(row model.UserFriendship) Event {
	return Event{Name: constant.EventFriendshipCreated, Data: f.b.Friendship(row)}
}

// FriendshipUpdated builds a friendship.updated event.
func (f *Factory) FriendshipUpdated(row model.UserFriendship) Event {
	return Event{Name: constant.EventFriendshipUpdated, Data: f.b.Friendship(row)}
}

// FriendshipDeleted builds a friendship.deleted event.
func (f *Factory) FriendshipDeleted(row model.UserFriendship) Event {
	return Event{Name: constant.EventFriendshipDeleted, Data: f.b.FriendshipDeleted(row)}
}

// BlockAdded builds a block.added event.
func (f *Factory) BlockAdded(block model.UserBlock) Event {
	return Event{Name: constant.EventBlockAdded, Data: f.b.Block(block)}
}

// BlockRemoved builds a block.removed event.
func (f *Factory) BlockRemoved(blocked id.User) Event {
	return Event{Name: constant.EventBlockRemoved, Data: f.b.BlockRemoved(blocked)}
}

// UserUpdated builds a user.updated event.
func (f *Factory) UserUpdated(u model.User) Event {
	return Event{Name: constant.EventUserUpdated, Data: f.b.User(u)}
}

// UserPresenceChanged builds a user.presence_changed event.
// A nil status signals that the target's presence is now hidden from the recipient.
func (f *Factory) UserPresenceChanged(userID id.User, status *constant.PresenceMode) Event {
	var raw *string
	if status != nil {
		s := string(*status)
		raw = &s
	}
	return Event{Name: constant.EventUserPresenceChanged, Data: f.b.UserPresence(userID, raw)}
}

// UserLastSeenUpdated builds a user.last_seen_updated event.
// A nil lastSeenAt signals that the target's last seen is now hidden from the recipient.
func (f *Factory) UserLastSeenUpdated(userID id.User, lastSeenAt *timer.Millis) Event {
	return Event{Name: constant.EventUserLastSeenUpdated, Data: f.b.UserLastSeen(userID, lastSeenAt)}
}

// UserSettingsUpdated builds a user.settings_updated event.
func (f *Factory) UserSettingsUpdated(settings model.UserSettings) Event {
	return Event{Name: constant.EventUserSettingsUpdated, Data: f.b.Settings(settings)}
}

// SessionRevoked builds a session.revoked event.
func (f *Factory) SessionRevoked(session id.Session) Event {
	return Event{Name: constant.EventSessionRevoked, Data: f.b.SessionRevoked(session)}
}

// Typing builds a typing event.
func (f *Factory) Typing(conv id.Conversation, user id.User) Event {
	return Event{Name: constant.EventTyping, Data: f.b.TypingData(conv, user)}
}
