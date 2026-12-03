package errs

import (
	"os"
	"testing"

	"github.com/a-bazrkar/love-backend-go/internal/packages/errcore"
)

func TestMain(m *testing.M) {
	errcore.MustLoad(Catalogs()...)
	os.Exit(m.Run())
}

func TestCatalogMatchesRegistry(t *testing.T) {
	seen := map[errcore.Code]struct{}{}
	for _, code := range catalog {
		def, ok := errcore.Lookup(code)
		if !ok {
			t.Fatalf("missing definition for %s", code)
		}
		if def.Code != code || def.Message == "" {
			t.Fatalf("definition = %+v", def)
		}
		seen[code] = struct{}{}
	}
	for _, code := range errcore.Codes() {
		if _, ok := seen[code]; !ok {
			t.Fatalf("registered code %s has no constant", code)
		}
	}
	if len(errcore.Codes()) != len(catalog) {
		t.Fatalf("registry=%d constants=%d", len(errcore.Codes()), len(catalog))
	}
}

func TestDefinitionContract(t *testing.T) {
	if len(contract) != len(catalog) {
		t.Fatalf("contract=%d constants=%d", len(contract), len(catalog))
	}
	for _, code := range catalog {
		want, ok := contract[code]
		if !ok {
			t.Fatalf("no contract for %s", code)
		}
		def, ok := errcore.Lookup(code)
		if !ok {
			t.Fatalf("missing definition for %s", code)
		}
		if def.Category != want.category || def.Message != want.message || def.HTTPStatus != want.status || def.LogLevel != want.level || def.Retryable != want.retryable || def.ShouldAlert != want.alert || def.Socket != want.socket || def.CloseCode != want.closeCode {
			t.Fatalf("%s = %+v, want %+v", code, def, want)
		}
	}
	for _, code := range errcore.Codes() {
		def, ok := errcore.Lookup(code)
		if !ok {
			t.Fatalf("missing definition for %s", code)
		}
		switch def.Socket {
		case errcore.SocketEvent:
			if def.CloseCode != 0 {
				t.Fatalf("%s keeps the socket open but has close code %d", code, def.CloseCode)
			}
		case errcore.SocketClose:
			if def.CloseCode != errcore.CloseCodeAuth {
				t.Fatalf("%s close code = %d, want %d", code, def.CloseCode, errcore.CloseCodeAuth)
			}
		default:
			t.Fatalf("%s socket policy = %q", code, def.Socket)
		}
		switch def.Category {
		case errcore.CategoryNotFound, errcore.CategoryValidation, errcore.CategoryAuthorization:
			if def.Socket != errcore.SocketEvent {
				t.Fatalf("%s category %s closes the socket", code, def.Category)
			}
		}
	}
}

type definitionSpec struct {
	category  errcore.Category
	message   string
	status    int
	level     errcore.LogLevel
	retryable bool
	alert     bool
	socket    errcore.SocketPolicy
	closeCode int
}

func spec(category errcore.Category, message string, status int, level errcore.LogLevel, retryable, alert bool) definitionSpec {
	return definitionSpec{category: category, message: message, status: status, level: level, retryable: retryable, alert: alert}
}

func closing(category errcore.Category, message string, status int, level errcore.LogLevel) definitionSpec {
	row := spec(category, message, status, level, false, false)
	row.socket = errcore.SocketClose
	row.closeCode = errcore.CloseCodeAuth
	return row
}

var contract = map[errcore.Code]definitionSpec{
	UserNotFound:           spec(errcore.CategoryNotFound, "User not found", 404, errcore.LogInfo, false, false),
	UserAlreadyExists:      spec(errcore.CategoryConflict, "User already exists", 409, errcore.LogInfo, false, false),
	UserInvalidCredentials: closing(errcore.CategoryAuthentication, "Invalid credentials", 401, errcore.LogWarn),
	UserAccountDisabled:    spec(errcore.CategoryAuthorization, "Account is disabled", 403, errcore.LogWarn, false, false),

	AuthUnauthorized: closing(errcore.CategoryAuthentication, "Authentication required", 401, errcore.LogWarn),
	AuthForbidden:    spec(errcore.CategoryAuthorization, "You do not have permission", 403, errcore.LogWarn, false, false),
	AuthTokenExpired: closing(errcore.CategoryAuthentication, "Token has expired", 401, errcore.LogWarn),
	AuthInvalidToken: closing(errcore.CategoryAuthentication, "Invalid token", 401, errcore.LogWarn),

	FriendNotFound:      spec(errcore.CategoryNotFound, "Friend not found", 404, errcore.LogInfo, false, false),
	FriendAlreadyExists: spec(errcore.CategoryConflict, "Friend already exists", 409, errcore.LogInfo, false, false),
	FriendAccessDenied:  spec(errcore.CategoryAuthorization, "Access denied", 403, errcore.LogWarn, false, false),

	BlockNotFound:      spec(errcore.CategoryNotFound, "Block not found", 404, errcore.LogInfo, false, false),
	BlockAlreadyExists: spec(errcore.CategoryConflict, "Block already exists", 409, errcore.LogInfo, false, false),
	BlockAccessDenied:  spec(errcore.CategoryAuthorization, "Access denied", 403, errcore.LogWarn, false, false),

	FileNotFound:      spec(errcore.CategoryNotFound, "File not found", 404, errcore.LogInfo, false, false),
	FileAlreadyExists: spec(errcore.CategoryConflict, "File already exists", 409, errcore.LogInfo, false, false),
	FileAccessDenied:  spec(errcore.CategoryAuthorization, "Access denied", 403, errcore.LogWarn, false, false),

	ConversationNotFound:      spec(errcore.CategoryNotFound, "Conversation not found", 404, errcore.LogInfo, false, false),
	ConversationAlreadyExists: spec(errcore.CategoryConflict, "Conversation already exists", 409, errcore.LogInfo, false, false),
	ConversationAccessDenied:  spec(errcore.CategoryAuthorization, "Access denied", 403, errcore.LogWarn, false, false),

	MemberNotFound:      spec(errcore.CategoryNotFound, "Member not found", 404, errcore.LogInfo, false, false),
	MemberAlreadyExists: spec(errcore.CategoryConflict, "Member already exists", 409, errcore.LogInfo, false, false),
	MemberAccessDenied:  spec(errcore.CategoryAuthorization, "Access denied", 403, errcore.LogWarn, false, false),

	MessageNotFound:       spec(errcore.CategoryNotFound, "Message not found", 404, errcore.LogInfo, false, false),
	MessageSendFailed:     spec(errcore.CategoryInternal, "Unable to send message", 500, errcore.LogError, false, false),
	MessageInvalidContent: spec(errcore.CategoryValidation, "Invalid message content", 400, errcore.LogInfo, false, false),
	MessageAccessDenied:   spec(errcore.CategoryAuthorization, "Access denied", 403, errcore.LogWarn, false, false),

	ReactionNotFound:      spec(errcore.CategoryNotFound, "Reaction not found", 404, errcore.LogInfo, false, false),
	ReactionAlreadyExists: spec(errcore.CategoryConflict, "Reaction already exists", 409, errcore.LogInfo, false, false),
	ReactionAccessDenied:  spec(errcore.CategoryAuthorization, "Access denied", 403, errcore.LogWarn, false, false),

	InviteNotFound:      spec(errcore.CategoryNotFound, "Invite not found", 404, errcore.LogInfo, false, false),
	InviteAlreadyExists: spec(errcore.CategoryConflict, "Invite already exists", 409, errcore.LogInfo, false, false),
	InviteAccessDenied:  spec(errcore.CategoryAuthorization, "Access denied", 403, errcore.LogWarn, false, false),

	ValidationInvalidInput: spec(errcore.CategoryValidation, "Invalid input", 400, errcore.LogInfo, false, false),
	ValidationMissingField: spec(errcore.CategoryValidation, "A required field is missing", 400, errcore.LogInfo, false, false),
	RateLimitExceeded:      spec(errcore.CategoryRateLimit, "Rate limit exceeded", 429, errcore.LogWarn, true, false),

	DatabaseQueryFailed:        spec(errcore.CategoryDatabase, "A database operation failed", 500, errcore.LogError, false, false),
	DatabaseConnectionFailed:   spec(errcore.CategoryDatabase, "The database is unavailable", 500, errcore.LogError, true, true),
	ExternalServiceUnavailable: spec(errcore.CategoryExternal, "The service is temporarily unavailable", 503, errcore.LogError, true, false),

	WebsocketMethodNotFound:  spec(errcore.CategoryNotFound, "Unknown method", 404, errcore.LogInfo, false, false),
	WebsocketInvalidMessage:  spec(errcore.CategoryValidation, "Invalid message", 400, errcore.LogInfo, false, false),
	WebsocketConnectionLimit: spec(errcore.CategoryExternal, "Too many connections", 503, errcore.LogWarn, true, false),

	InternalUnexpectedError: spec(errcore.CategoryInternal, "An unexpected error occurred", 500, errcore.LogError, false, true),
	InternalPanicRecovered:  spec(errcore.CategoryInternal, "An unexpected error occurred", 500, errcore.LogError, false, true),
}

var catalog = []errcore.Code{
	UserNotFound,
	UserAlreadyExists,
	UserInvalidCredentials,
	UserAccountDisabled,
	AuthUnauthorized,
	AuthForbidden,
	AuthTokenExpired,
	AuthInvalidToken,
	FriendNotFound,
	FriendAlreadyExists,
	FriendAccessDenied,
	BlockNotFound,
	BlockAlreadyExists,
	BlockAccessDenied,
	FileNotFound,
	FileAlreadyExists,
	FileAccessDenied,
	ConversationNotFound,
	ConversationAlreadyExists,
	ConversationAccessDenied,
	MemberNotFound,
	MemberAlreadyExists,
	MemberAccessDenied,
	MessageNotFound,
	MessageSendFailed,
	MessageInvalidContent,
	MessageAccessDenied,
	ReactionNotFound,
	ReactionAlreadyExists,
	ReactionAccessDenied,
	InviteNotFound,
	InviteAlreadyExists,
	InviteAccessDenied,
	ValidationInvalidInput,
	ValidationMissingField,
	RateLimitExceeded,
	DatabaseQueryFailed,
	DatabaseConnectionFailed,
	ExternalServiceUnavailable,
	WebsocketMethodNotFound,
	WebsocketInvalidMessage,
	WebsocketConnectionLimit,
	InternalUnexpectedError,
	InternalPanicRecovered,
}
