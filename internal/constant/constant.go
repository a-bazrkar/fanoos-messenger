package constant

import "time"

const (
	ReadHeaderTimeout = 10 * time.Second
	ShutdownTimeout   = 5 * time.Second
)

const (
	UsernameMinLength = 3
	UsernameMaxLength = 32
	EmojiMinLength    = 1
	EmojiMaxLength    = 32
)

type UserStatus string

const (
	UserStatusOnline  UserStatus = "online"
	UserStatusDND     UserStatus = "dnd"
	UserStatusOffline UserStatus = "offline"
)

type FriendStatus string

const (
	FriendStatusPending  FriendStatus = "pending"
	FriendStatusAccepted FriendStatus = "accepted"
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

type ConversationGroupMembershipRequestStatus string

const (
	ConversationGroupMembershipRequestStatusPending  ConversationGroupMembershipRequestStatus = "pending"
	ConversationGroupMembershipRequestStatusApproved ConversationGroupMembershipRequestStatus = "approved"
	ConversationGroupMembershipRequestStatusRejected ConversationGroupMembershipRequestStatus = "rejected"
)

type MessageKind string

const (
	MessageKindText   MessageKind = "text"
	MessageKindSystem MessageKind = "system"
)
