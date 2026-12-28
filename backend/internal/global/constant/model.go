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

type WhoCanFriendRequest string

const (
	WhoCanFriendRequestEveryone WhoCanFriendRequest = "everyone"
	WhoCanFriendRequestNobody   WhoCanFriendRequest = "nobody"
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

type SessionLogKind string

const (
	SessionLogKindLogin         SessionLogKind = "login"
	SessionLogKindRotate        SessionLogKind = "rotate"
	SessionLogKindRevoke        SessionLogKind = "revoke"
	SessionLogKindReuseDetected SessionLogKind = "reuse_detected"
)

type SessionRevokeReason string

const (
	SessionRevokeReasonLogout         SessionRevokeReason = "logout"
	SessionRevokeReasonLogoutAll      SessionRevokeReason = "logout_all"
	SessionRevokeReasonLogoutSession  SessionRevokeReason = "logout_session"
	SessionRevokeReasonLogoutOthers   SessionRevokeReason = "logout_others"
	SessionRevokeReasonPasswordChange SessionRevokeReason = "password_change"
	SessionRevokeReasonReplaced       SessionRevokeReason = "replaced"
	SessionRevokeReasonReuse          SessionRevokeReason = "reuse"
)

const SessionUserAgentMaxRunes = 512
