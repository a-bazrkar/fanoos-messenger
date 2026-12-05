package service

import "github.com/a-bazrkar/love-backend-go/internal/repository"

var (
	_ UserRepository               = (*repository.User)(nil)
	_ AuthRepository               = (*repository.Auth)(nil)
	_ FriendshipRepository         = (*repository.Friendship)(nil)
	_ BlockRepository              = (*repository.Block)(nil)
	_ FileRepository               = (*repository.File)(nil)
	_ ConversationCoreRepository   = (*repository.Conversation)(nil)
	_ ConversationDirectRepository = (*repository.ConversationDirect)(nil)
	_ ConversationGroupRepository  = (*repository.ConversationGroup)(nil)
	_ MemberCoreRepository         = (*repository.Member)(nil)
	_ MemberDirectRepository       = (*repository.MemberDirect)(nil)
	_ MemberGroupRepository        = (*repository.MemberGroup)(nil)
	_ MessageCoreRepository        = (*repository.Message)(nil)
	_ MessageTextRepository        = (*repository.MessageText)(nil)
	_ MessageSystemRepository      = (*repository.MessageSystem)(nil)
	_ AttachmentRepository         = (*repository.Attachment)(nil)
	_ ReactionRepository           = (*repository.Reaction)(nil)
	_ MentionRepository            = (*repository.Mention)(nil)
	_ PinRepository                = (*repository.Pin)(nil)
	_ JoinRequestRepository        = (*repository.JoinRequest)(nil)
	_ InviteRepository             = (*repository.Invite)(nil)
)
