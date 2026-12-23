package constant

type EventName string

const (
	EventMessageCreated  EventName = "message.created"
	EventMessageUpdated  EventName = "message.updated"
	EventMessageDeleted  EventName = "message.deleted"
	EventMessageHidden   EventName = "message.hidden"
	EventMessagePinned   EventName = "message.pinned"
	EventMessageUnpinned EventName = "message.unpinned"

	EventReactionAdded   EventName = "reaction.added"
	EventReactionRemoved EventName = "reaction.removed"

	EventConversationCreated EventName = "conversation.created"
	EventConversationUpdated EventName = "conversation.updated"
	EventConversationDeleted EventName = "conversation.deleted"
	EventConversationRead    EventName = "conversation.read"
	EventConversationCleared EventName = "conversation.cleared"

	EventMemberJoined             EventName = "member.joined"
	EventMemberUpdated            EventName = "member.updated"
	EventMemberLeft               EventName = "member.left"
	EventMemberPreferencesUpdated EventName = "member.preferences_updated"

	EventJoinRequestSent     EventName = "join_request.sent"
	EventJoinRequestResolved EventName = "join_request.resolved"

	EventInviteCreated EventName = "invite.created"
	EventInviteRevoked EventName = "invite.revoked"
	EventInviteDeleted EventName = "invite.deleted"

	EventFriendshipCreated EventName = "friendship.created"
	EventFriendshipUpdated EventName = "friendship.updated"
	EventFriendshipDeleted EventName = "friendship.deleted"

	EventBlockAdded   EventName = "block.added"
	EventBlockRemoved EventName = "block.removed"

	EventUserUpdated         EventName = "user.updated"
	EventUserPresenceChanged EventName = "user.presence_changed"
	EventUserLastSeenUpdated EventName = "user.last_seen_updated"
	EventUserSettingsUpdated EventName = "user.settings_updated"

	EventSessionRevoked EventName = "session.revoked"

	EventTyping EventName = "typing"
)

type Scope string

const (
	ScopeEveryone Scope = "everyone"
	ScopeSelf     Scope = "self"
)
