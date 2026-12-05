package errs

import "github.com/a-bazrkar/love-backend-go/internal/packages/errcore"

// User codes
const (
	UserNotFoundCode errcore.Code = 10011
	UserNotFoundKey  errcore.Key  = "user.not_found"

	UserAlreadyExistsCode errcore.Code = 10012
	UserAlreadyExistsKey  errcore.Key  = "user.already_exists"

	UserInvalidCredentialsCode errcore.Code = 10013
	UserInvalidCredentialsKey  errcore.Key  = "user.invalid_credentials"

	UserAccountDisabledCode errcore.Code = 10014
	UserAccountDisabledKey  errcore.Key  = "user.account_disabled"
)

// Auth codes
const (
	AuthUnauthorizedCode errcore.Code = 10021
	AuthUnauthorizedKey  errcore.Key  = "auth.unauthorized"

	AuthForbiddenCode errcore.Code = 10022
	AuthForbiddenKey  errcore.Key  = "auth.forbidden"

	AuthTokenExpiredCode errcore.Code = 10023
	AuthTokenExpiredKey  errcore.Key  = "auth.token_expired"

	AuthInvalidTokenCode errcore.Code = 10024
	AuthInvalidTokenKey  errcore.Key  = "auth.invalid_token"
)

// Friend codes
const (
	FriendNotFoundCode errcore.Code = 10031
	FriendNotFoundKey  errcore.Key  = "friend.not_found"

	FriendAlreadyExistsCode errcore.Code = 10032
	FriendAlreadyExistsKey  errcore.Key  = "friend.already_exists"

	FriendAccessDeniedCode errcore.Code = 10033
	FriendAccessDeniedKey  errcore.Key  = "friend.access_denied"
)

// Block codes
const (
	BlockNotFoundCode errcore.Code = 10041
	BlockNotFoundKey  errcore.Key  = "block.not_found"

	BlockAlreadyExistsCode errcore.Code = 10042
	BlockAlreadyExistsKey  errcore.Key  = "block.already_exists"

	BlockAccessDeniedCode errcore.Code = 10043
	BlockAccessDeniedKey  errcore.Key  = "block.access_denied"
)

// File codes
const (
	FileNotFoundCode errcore.Code = 10051
	FileNotFoundKey  errcore.Key  = "file.not_found"

	FileAlreadyExistsCode errcore.Code = 10052
	FileAlreadyExistsKey  errcore.Key  = "file.already_exists"

	FileAccessDeniedCode errcore.Code = 10053
	FileAccessDeniedKey  errcore.Key  = "file.access_denied"
)

// Conversation codes
const (
	ConversationNotFoundCode errcore.Code = 10061
	ConversationNotFoundKey  errcore.Key  = "conversation.not_found"

	ConversationAlreadyExistsCode errcore.Code = 10062
	ConversationAlreadyExistsKey  errcore.Key  = "conversation.already_exists"

	ConversationAccessDeniedCode errcore.Code = 10063
	ConversationAccessDeniedKey  errcore.Key  = "conversation.access_denied"
)

// Message codes
const (
	MessageNotFoundCode errcore.Code = 10071
	MessageNotFoundKey  errcore.Key  = "message.not_found"

	MessageSendFailedCode errcore.Code = 10072
	MessageSendFailedKey  errcore.Key  = "message.send_failed"

	MessageInvalidContentCode errcore.Code = 10073
	MessageInvalidContentKey  errcore.Key  = "message.invalid_content"

	MessageAccessDeniedCode errcore.Code = 10074
	MessageAccessDeniedKey  errcore.Key  = "message.access_denied"
)

// Member codes
const (
	MemberDirectNotFoundCode errcore.Code = 10081
	MemberDirectNotFoundKey  errcore.Key  = "member.direct.not_found"

	MemberDirectAlreadyExistsCode errcore.Code = 10082
	MemberDirectAlreadyExistsKey  errcore.Key  = "member.direct.already_exists"

	MemberDirectAccessDeniedCode errcore.Code = 10083
	MemberDirectAccessDeniedKey  errcore.Key  = "member.direct.access_denied"

	MemberGroupNotFoundCode errcore.Code = 10091
	MemberGroupNotFoundKey  errcore.Key  = "member.group.not_found"

	MemberGroupAlreadyExistsCode errcore.Code = 10092
	MemberGroupAlreadyExistsKey  errcore.Key  = "member.group.already_exists"

	MemberGroupAccessDeniedCode errcore.Code = 10093
	MemberGroupAccessDeniedKey  errcore.Key  = "member.group.access_denied"
)

// Reaction codes
const (
	ReactionNotFoundCode errcore.Code = 10101
	ReactionNotFoundKey  errcore.Key  = "reaction.not_found"

	ReactionAlreadyExistsCode errcore.Code = 10102
	ReactionAlreadyExistsKey  errcore.Key  = "reaction.already_exists"

	ReactionAccessDeniedCode errcore.Code = 10103
	ReactionAccessDeniedKey  errcore.Key  = "reaction.access_denied"
)

// Invite codes
const (
	InviteNotFoundCode errcore.Code = 10111
	InviteNotFoundKey  errcore.Key  = "invite.not_found"

	InviteAlreadyExistsCode errcore.Code = 10112
	InviteAlreadyExistsKey  errcore.Key  = "invite.already_exists"

	InviteAccessDeniedCode errcore.Code = 10113
	InviteAccessDeniedKey  errcore.Key  = "invite.access_denied"
)

// Validation codes
const (
	ValidationInvalidInputCode errcore.Code = 10121
	ValidationInvalidInputKey  errcore.Key  = "validation.invalid_input"

	ValidationMissingFieldCode errcore.Code = 10122
	ValidationMissingFieldKey  errcore.Key  = "validation.missing_field"
)

// Rate limit codes
const (
	RateLimitExceededCode errcore.Code = 10131
	RateLimitExceededKey  errcore.Key  = "rate_limit.exceeded"
)

// Database codes
const (
	DatabaseQueryFailedCode errcore.Code = 10141
	DatabaseQueryFailedKey  errcore.Key  = "database.query_failed"

	DatabaseConnectionFailedCode errcore.Code = 10142
	DatabaseConnectionFailedKey  errcore.Key  = "database.connection_failed"

	DatabaseNotFoundCode errcore.Code = 10144
	DatabaseNotFoundKey  errcore.Key  = "database.not_found"

	DatabaseConflictCode errcore.Code = 10145
	DatabaseConflictKey  errcore.Key  = "database.conflict"
)

// External codes
const (
	ExternalServiceUnavailableCode errcore.Code = 10143
	ExternalServiceUnavailableKey  errcore.Key  = "external.service_unavailable"
)

// Websocket codes
const (
	WebsocketMethodNotFoundCode errcore.Code = 10151
	WebsocketMethodNotFoundKey  errcore.Key  = "websocket.method_not_found"

	WebsocketInvalidMessageCode errcore.Code = 10152
	WebsocketInvalidMessageKey  errcore.Key  = "websocket.invalid_message"

	WebsocketConnectionLimitCode errcore.Code = 10153
	WebsocketConnectionLimitKey  errcore.Key  = "websocket.connection_limit"
)

// Internal codes
const (
	InternalUnexpectedErrorCode errcore.Code = errcore.InternalUnexpectedErrorCode
	InternalUnexpectedErrorKey  errcore.Key  = errcore.InternalUnexpectedErrorKey

	InternalPanicRecoveredCode errcore.Code = errcore.InternalPanicRecoveredCode
	InternalPanicRecoveredKey  errcore.Key  = errcore.InternalPanicRecoveredKey
)
