package constant

type UserStatus string

const (
	UserStatusOnline  UserStatus = "online"
	UserStatusDND     UserStatus = "dnd"
	UserStatusOffline UserStatus = "offline"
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
	ConversationGroupMembershipRequestStatusPending  JoinRequestStatus = "pending"
	ConversationGroupMembershipRequestStatusApproved JoinRequestStatus = "approved"
	ConversationGroupMembershipRequestStatusRejected JoinRequestStatus = "rejected"
)

type MessageKind string

const (
	MessageKindText   MessageKind = "text"
	MessageKindSystem MessageKind = "system"
)
