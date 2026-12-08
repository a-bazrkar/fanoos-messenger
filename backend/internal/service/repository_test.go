//nolint:all // test file
package service

import "github.com/a-bazrkar/fanoos-messenger/backend/internal/repository"

var (
	_ UserRepository                               = (*repository.User)(nil)
	_ UserRefreshTokenRepository                   = (*repository.UserRefreshToken)(nil)
	_ UserFriendshipRepository                     = (*repository.UserFriendship)(nil)
	_ UserBlockRepository                          = (*repository.UserBlock)(nil)
	_ FileRepository                               = (*repository.File)(nil)
	_ ConversationCoreRepository                   = (*repository.Conversation)(nil)
	_ ConversationDirectRepository                 = (*repository.ConversationDirect)(nil)
	_ ConversationGroupRepository                  = (*repository.ConversationGroup)(nil)
	_ MemberCoreRepository                         = (*repository.Member)(nil)
	_ MemberDirectRepository                       = (*repository.MemberDirect)(nil)
	_ MemberGroupRepository                        = (*repository.MemberGroup)(nil)
	_ MessageCoreRepository                        = (*repository.Message)(nil)
	_ MessageTextRepository                        = (*repository.MessageText)(nil)
	_ MessageSystemRepository                      = (*repository.MessageSystem)(nil)
	_ MessageTextAttachmentRepository              = (*repository.MessageTextAttachment)(nil)
	_ MessageReactionRepository                    = (*repository.MessageReaction)(nil)
	_ MessageTextMentionRepository                 = (*repository.MessageTextMention)(nil)
	_ MessageTextPinRepository                     = (*repository.MessageTextPin)(nil)
	_ MessageTextMemberDeleteRepository            = (*repository.MessageTextMemberDelete)(nil)
	_ ConversationGroupMembershipRequestRepository = (*repository.ConversationGroupMembershipRequest)(nil)
	_ ConversationGroupInviteRepository            = (*repository.ConversationGroupInvite)(nil)
)
