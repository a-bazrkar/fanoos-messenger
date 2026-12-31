package errs

import "github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/errcore"

// Catalogs is the set of all catalogs we will pass to MustLoad to register the errors.
// MustLoad calls every exported func() Definition method on each struct.
func Catalogs() []any {
	return []any{
		User{},
		Auth{},
		Friend{},
		Block{},
		File{},
		Conversation{},
		Idempotency{},
		Member{},
		Message{},
		Reaction{},
		Invite{},
		JoinRequest{},
		Session{},
		SessionToken{},
		SessionLog{},
		Validation{},
		Database{},
		Platform{},
		Websocket{},
		Internal{},
	}
}

// Categories is the set of all categories.
func Categories() []errcore.Category {
	return []errcore.Category{
		ValidationCategory,
		AuthenticationCategory,
		AuthorizationCategory,
		NotFoundCategory,
		ConflictCategory,
		RateLimitCategory,
		DatabaseCategory,
		InternalCategory,
		ExternalCategory,
	}
}
