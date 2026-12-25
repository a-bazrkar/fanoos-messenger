package id

import "github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/hashid"

type (
	userKind         struct{}
	sessionKind      struct{}
	refreshTokenKind struct{}
	friendshipKind   struct{}
	fileKind         struct{}
	conversationKind struct{}
	joinRequestKind  struct{}
	memberKind       struct{}
	messageKind      struct{}
	reactionKind     struct{}
)

type (
	User         = hashid.ID[userKind]
	Session      = hashid.ID[sessionKind]
	RefreshToken = hashid.ID[refreshTokenKind]
	Friendship   = hashid.ID[friendshipKind]
	File         = hashid.ID[fileKind]
	Conversation = hashid.ID[conversationKind]
	JoinRequest  = hashid.ID[joinRequestKind]
	Member       = hashid.ID[memberKind]
	Message      = hashid.ID[messageKind]
	Reaction     = hashid.ID[reactionKind]
)
