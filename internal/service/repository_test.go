package service

import "github.com/a-bazrkar/love-backend-go/internal/repository"

var (
	_ ConversationRepository       = (*repository.Conversation)(nil)
	_ ConversationDirectRepository = (*repository.ConversationDirect)(nil)
	_ ConversationGroupRepository  = (*repository.ConversationGroup)(nil)
	_ MemberRepository             = (*repository.Member)(nil)
	_ MemberDirectRepository       = (*repository.MemberDirect)(nil)
	_ MemberGroupRepository        = (*repository.MemberGroup)(nil)
	_ MessageRepository            = (*repository.Message)(nil)
	_ MessageTextRepository        = (*repository.MessageText)(nil)
	_ MessageSystemRepository      = (*repository.MessageSystem)(nil)
)
