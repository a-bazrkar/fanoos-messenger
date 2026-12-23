//nolint:all // test file
package service

import (
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/repository"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/service/cache"
)

var (
	_ UserRepository                               = (*repository.User)(nil)
	_ UserDeviceRepository                         = (*repository.UserDevice)(nil)
	_ UserSettingsRepository                       = (*repository.UserSettings)(nil)
	_ UserPresenceRepository                       = (*repository.UserPresence)(nil)
	_ UserRefreshTokenRepository                   = (*repository.UserRefreshToken)(nil)
	_ UserFriendshipRepository                     = (*repository.UserFriendship)(nil)
	_ UserBlockRepository                          = (*repository.UserBlock)(nil)
	_ FileRepository                               = (*repository.File)(nil)
	_ ConversationRepository                       = (*repository.Conversation)(nil)
	_ ConversationDirectRepository                 = (*repository.ConversationDirect)(nil)
	_ ConversationGroupRepository                  = (*repository.ConversationGroup)(nil)
	_ MemberRepository                             = (*repository.Member)(nil)
	_ cache.MemberRepository                       = (*repository.Member)(nil)
	_ MemberDirectRepository                       = (*repository.MemberDirect)(nil)
	_ MemberGroupRepository                        = (*repository.MemberGroup)(nil)
	_ MessageRepository                            = (*repository.Message)(nil)
	_ MessageTextRepository                        = (*repository.MessageText)(nil)
	_ MessageSystemRepository                      = (*repository.MessageSystem)(nil)
	_ MessageAttachmentRepository                  = (*repository.MessageAttachment)(nil)
	_ MessageReactionRepository                    = (*repository.MessageReaction)(nil)
	_ MessageTextPinRepository                     = (*repository.MessageTextPin)(nil)
	_ MemberMessageTextPinRepository               = (*repository.MemberMessageTextPin)(nil)
	_ MemberMessageDeleteRepository                = (*repository.MemberMessageDelete)(nil)
	_ MemberUnreadMentionRepository                = (*repository.MemberUnreadMention)(nil)
	_ MemberUnreadReactionRepository               = (*repository.MemberUnreadReaction)(nil)
	_ ConversationGroupMembershipRequestRepository = (*repository.ConversationGroupMembershipRequest)(nil)
	_ ConversationGroupInviteRepository            = (*repository.ConversationGroupInvite)(nil)
)
