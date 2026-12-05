package errs

import "github.com/a-bazrkar/love-backend-go/internal/packages/errcore"

// Catalogs is the set of all catalogs.
func Catalogs() []any {
	return []any{
		User{},
		Auth{},
		Friend{},
		Block{},
		File{},
		Conversation{},
		Member{},
		Message{},
		Reaction{},
		Invite{},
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
