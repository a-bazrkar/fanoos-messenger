package errs

// Catalogs are the structs the process passes to errcore.MustLoad.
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
		Platform{},
		Websocket{},
		Internal{},
	}
}
