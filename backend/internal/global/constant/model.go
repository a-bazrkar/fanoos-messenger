package constant

type PresenceMode string

const (
	PresenceModeOnline  PresenceMode = "online"
	PresenceModeDND     PresenceMode = "dnd"
	PresenceModeOffline PresenceMode = "offline"
)

type Visibility string

const (
	VisibilityEveryone Visibility = "everyone"
	VisibilityFriends  Visibility = "friends"
	VisibilityNobody   Visibility = "nobody"
)

type WhoCanMessage string

const (
	WhoCanMessageEveryone WhoCanMessage = "everyone"
	WhoCanMessageFriends  WhoCanMessage = "friends"
)

type WhoCanSendFriendRequests string

const (
	WhoCanSendFriendRequestsEveryone WhoCanSendFriendRequests = "everyone"
	WhoCanSendFriendRequestsNobody   WhoCanSendFriendRequests = "nobody"
)

type WhoCanAddToGroups string

const (
	WhoCanAddToGroupsEveryone WhoCanAddToGroups = "everyone"
	WhoCanAddToGroupsFriends  WhoCanAddToGroups = "friends"
	WhoCanAddToGroupsNobody   WhoCanAddToGroups = "nobody"
)

type FriendshipStatus string

const (
	FriendshipStatusPending  FriendshipStatus = "pending"
	FriendshipStatusAccepted FriendshipStatus = "accepted"
)

type FileStatus string

const (
	FileStatusPending  FileStatus = "pending"
	FileStatusVerified FileStatus = "verified"
)

type ConversationType string

const (
	ConversationTypeSelf   ConversationType = "self"
	ConversationTypeDirect ConversationType = "direct"
	ConversationTypeGroup  ConversationType = "group"
)

type MemberRole string

const (
	MemberRoleOwner  MemberRole = "owner"
	MemberRoleAdmin  MemberRole = "admin"
	MemberRoleMember MemberRole = "member"
)

type NotificationLevel string

const (
	NotificationLevelAll      NotificationLevel = "all"
	NotificationLevelMentions NotificationLevel = "mentions"
	NotificationLevelNone     NotificationLevel = "none"
)

type LeftReason string

const (
	LeftReasonLeft   LeftReason = "left"
	LeftReasonKicked LeftReason = "kicked"
	LeftReasonBanned LeftReason = "banned"
)

type JoinRequestStatus string

const (
	JoinRequestStatusPending  JoinRequestStatus = "pending"
	JoinRequestStatusApproved JoinRequestStatus = "approved"
	JoinRequestStatusRejected JoinRequestStatus = "rejected"
)

type MessageKind string

const (
	MessageKindText   MessageKind = "text"
	MessageKindSystem MessageKind = "system"
)

type SessionLogEvent string

const (
	SessionLogEventLogin  SessionLogEvent = "login"
	SessionLogEventRotate SessionLogEvent = "rotate"
	SessionLogEventRevoke SessionLogEvent = "revoke"
	SessionLogEventExpire SessionLogEvent = "expire"
)

func DefaultSessionLogEvents() map[SessionLogEvent]struct{} {
	return map[SessionLogEvent]struct{}{
		SessionLogEventLogin:  {},
		SessionLogEventRotate: {},
		SessionLogEventRevoke: {},
		SessionLogEventExpire: {},
	}
}

type SessionLogReasonKey string

const (
	SessionLogReasonKeyLogout            SessionLogReasonKey = "logout"
	SessionLogReasonKeyReplaced          SessionLogReasonKey = "replaced"
	SessionLogReasonKeyPasswordChanged   SessionLogReasonKey = "password_changed"
	SessionLogReasonKeyRefreshTokenReuse SessionLogReasonKey = "refresh_token_reuse"
	SessionLogReasonKeyAdminAction       SessionLogReasonKey = "admin_action"
)

const SessionUserAgentMaxRunes = 512
