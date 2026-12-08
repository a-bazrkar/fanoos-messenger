package service

import (
	"context"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/model"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/database"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/hashid"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/timer"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/token"
)

type UserRepository interface {
	Create(ctx context.Context, row *model.User) (model.User, error)
	GetByID(ctx context.Context, id int64) (model.User, error)
	GetByUsername(ctx context.Context, username string) (model.User, error)
	GetByEmail(ctx context.Context, email string) (model.User, error)
	GetByIDs(ctx context.Context, ids []int64) ([]model.User, error)
	Search(ctx context.Context, query string, limit int) ([]model.User, error)
	UpdateUsername(ctx context.Context, id int64, username string, updatedAt int64) (model.User, error)
	UpdateEmail(ctx context.Context, id int64, email string, updatedAt int64) (model.User, error)
	UpdatePassword(ctx context.Context, id int64, passwordHash string, updatedAt int64) (model.User, error)
	UpdateDisplayName(ctx context.Context, id int64, displayName string, updatedAt int64) (model.User, error)
	UpdateAvatar(ctx context.Context, id int64, avatarFileID *int64, updatedAt int64) (model.User, error)
	UpdateStatus(ctx context.Context, id int64, status string, updatedAt int64) (model.User, error)
	UpdateLastSeen(ctx context.Context, id int64, lastSeenAt int64) (model.User, error)
	SoftDelete(ctx context.Context, id, deletedAt, updatedAt int64) (model.User, error)
	Restore(ctx context.Context, id, updatedAt int64) (model.User, error)
}

type UserRefreshTokenRepository interface {
	Create(ctx context.Context, row *model.UserRefreshToken) (model.UserRefreshToken, error)
	GetByHash(ctx context.Context, tokenHash string) (model.UserRefreshToken, error)
	GetByID(ctx context.Context, id int64) (model.UserRefreshToken, error)
	ListByUser(ctx context.Context, userID int64) ([]model.UserRefreshToken, error)
	Revoke(ctx context.Context, id, revokedAt int64) (model.UserRefreshToken, error)
	RevokeAllByUser(ctx context.Context, userID, revokedAt int64) error
	UpdateExpiresAt(ctx context.Context, id, expiresAt int64) (model.UserRefreshToken, error)
	DeleteExpired(ctx context.Context, now int64) error
	ListExpired(ctx context.Context, now int64, limit int) ([]model.UserRefreshToken, error)
	ListUnrevoked(ctx context.Context, limit int) ([]model.UserRefreshToken, error)
	ListActive(ctx context.Context, now int64, limit int) ([]model.UserRefreshToken, error)
}

type UserFriendshipRepository interface {
	Create(ctx context.Context, row *model.UserFriendship) (model.UserFriendship, error)
	GetByID(ctx context.Context, id int64) (model.UserFriendship, error)
	GetPair(ctx context.Context, userID, otherID int64) (model.UserFriendship, error)
	ListByUser(ctx context.Context, userID int64) ([]model.UserFriendship, error)
	Accept(ctx context.Context, requesterID, addresseeID, updatedAt int64) (model.UserFriendship, error)
	DeletePair(ctx context.Context, userID, otherID int64) error
	ListMutualFriendIDs(ctx context.Context, userID, otherID int64) ([]int64, error)
}

type UserBlockRepository interface {
	Create(ctx context.Context, row *model.UserBlock) (model.UserBlock, error)
	Get(ctx context.Context, blockerID, blockedID int64) (model.UserBlock, error)
	ListByBlocker(ctx context.Context, blockerID int64) ([]model.UserBlock, error)
	ListByBlocked(ctx context.Context, blockedID int64) ([]model.UserBlock, error)
	ListBetween(ctx context.Context, userID, otherID int64) ([]model.UserBlock, error)
	Delete(ctx context.Context, blockerID, blockedID int64) error
	DeleteAllByUser(ctx context.Context, userID int64) error
}

type ConversationCoreRepository interface {
	Create(ctx context.Context, row *model.Conversation) (model.Conversation, error)
	GetByID(ctx context.Context, id int64) (model.Conversation, error)
	GetByIDs(ctx context.Context, ids []int64) ([]model.Conversation, error)
	GetSelf(ctx context.Context, createdBy int64) (model.Conversation, error)
	UpdateTimestamp(ctx context.Context, id, updatedAt int64) (model.Conversation, error)
	SoftDelete(ctx context.Context, id, deletedAt, updatedAt int64) (model.Conversation, error)
	Restore(ctx context.Context, id, updatedAt int64) (model.Conversation, error)
}

type ConversationDirectRepository interface {
	Create(ctx context.Context, row *model.ConversationDirect) (model.ConversationDirect, error)
	Get(ctx context.Context, conversationID int64) (model.ConversationDirect, error)
	GetByUsers(ctx context.Context, userAID, userBID int64) (model.ConversationDirect, error)
	ListByUser(ctx context.Context, userID int64) ([]model.ConversationDirect, error)
}

type ConversationGroupRepository interface {
	Create(ctx context.Context, row *model.ConversationGroup) (model.ConversationGroup, error)
	Get(ctx context.Context, conversationID int64) (model.ConversationGroup, error)
	UpdateName(ctx context.Context, conversationID int64, name string) (model.ConversationGroup, error)
	UpdateDescription(ctx context.Context, conversationID int64, description *string) (model.ConversationGroup, error)
	UpdateAvatar(ctx context.Context, conversationID int64, avatarFileID *int64) (model.ConversationGroup, error)
	UpdateViewHistory(ctx context.Context, conversationID int64, viewHistory bool) (model.ConversationGroup, error)
	SearchByName(ctx context.Context, query string, limit int) ([]model.ConversationGroup, error)
}

type ConversationGroupInviteRepository interface {
	Create(ctx context.Context, row *model.ConversationGroupInvite) (model.ConversationGroupInvite, error)
	GetByCode(ctx context.Context, code string) (model.ConversationGroupInvite, error)
	ListByGroup(ctx context.Context, groupConversationID int64) ([]model.ConversationGroupInvite, error)
	IncrementUse(ctx context.Context, code string) (model.ConversationGroupInvite, error)
	Revoke(ctx context.Context, code string, revokedAt int64) (model.ConversationGroupInvite, error)
	UpdateExpiresAt(ctx context.Context, code string, expiresAt *int64) (model.ConversationGroupInvite, error)
	UpdateMaxUses(ctx context.Context, code string, maxUses *int64) (model.ConversationGroupInvite, error)
	Delete(ctx context.Context, code string) error
	DeleteExpired(ctx context.Context, now int64) error
}

type ConversationGroupMembershipRequestRepository interface {
	Create(ctx context.Context, row *model.ConversationGroupMembershipRequest) (model.ConversationGroupMembershipRequest, error)
	GetByID(ctx context.Context, id int64) (model.ConversationGroupMembershipRequest, error)
	GetPending(ctx context.Context, groupConversationID, userID int64) (model.ConversationGroupMembershipRequest, error)
	ListPendingByGroup(ctx context.Context, groupConversationID int64) ([]model.ConversationGroupMembershipRequest, error)
	ListByUser(ctx context.Context, userID int64) ([]model.ConversationGroupMembershipRequest, error)
	UpdateStatus(ctx context.Context, id int64, status string, updatedAt int64) (model.ConversationGroupMembershipRequest, error)
}

type MemberCoreRepository interface {
	Create(ctx context.Context, row *model.Member) (model.Member, error)
	CreateMany(ctx context.Context, rows []model.Member) ([]model.Member, error)
	Get(ctx context.Context, conversationID, userID int64) (model.Member, error)
	GetByID(ctx context.Context, id int64) (model.Member, error)
	ListByConversation(ctx context.Context, conversationID int64) ([]model.Member, error)
	ListByUser(ctx context.Context, userID int64) ([]model.Member, error)
	ListUserIDs(ctx context.Context, conversationID int64) ([]int64, error)
	CountByConversation(ctx context.Context, conversationID int64) (int64, error)
	SetLastRead(ctx context.Context, conversationID, userID, readAt int64, messageID *int64, updatedAt int64) (model.Member, error)
	SetClearedBefore(ctx context.Context, conversationID, userID int64, messageID *int64, updatedAt int64) (model.Member, error)
	ListMutualGroupIDs(ctx context.Context, userID, otherID int64) ([]int64, error)
}

type MemberDirectRepository interface {
	Create(ctx context.Context, row *model.MemberDirect) (model.MemberDirect, error)
	Get(ctx context.Context, memberID int64) (model.MemberDirect, error)
	ListByMemberIDs(ctx context.Context, memberIDs []int64) ([]model.MemberDirect, error)
	SetClosed(ctx context.Context, memberID int64, closed bool) (model.MemberDirect, error)
	SetMuted(ctx context.Context, memberID int64, muted bool) (model.MemberDirect, error)
}

type MemberGroupRepository interface {
	Create(ctx context.Context, row *model.MemberGroup) (model.MemberGroup, error)
	CreateMany(ctx context.Context, rows []model.MemberGroup) ([]model.MemberGroup, error)
	Get(ctx context.Context, memberID int64) (model.MemberGroup, error)
	ListByMemberIDs(ctx context.Context, memberIDs []int64) ([]model.MemberGroup, error)
	SetRole(ctx context.Context, memberID int64, role string) (model.MemberGroup, error)
	SetNotification(ctx context.Context, memberID int64, level string) (model.MemberGroup, error)
	SetNotificationsMutedUntil(ctx context.Context, memberID int64, until *int64) (model.MemberGroup, error)
	SetLeft(ctx context.Context, memberID int64, leftAt *int64, reason *string) (model.MemberGroup, error)
	SetMemberMuted(ctx context.Context, memberID int64, muted bool, until *int64) (model.MemberGroup, error)
}

type MessageCoreRepository interface {
	Create(ctx context.Context, row *model.Message) (model.Message, error)
	GetByID(ctx context.Context, id int64) (model.Message, error)
	GetByIDs(ctx context.Context, ids []int64) ([]model.Message, error)
	GetByIdempotencyKey(ctx context.Context, senderID int64, key string) (model.Message, error)
	ListNewest(ctx context.Context, conversationID int64, limit int) ([]model.Message, error)
	ListBefore(ctx context.Context, conversationID, beforeID int64, limit int) ([]model.Message, error)
	ListBeforeAfter(ctx context.Context, conversationID, beforeID, afterID int64, limit int) ([]model.Message, error)
	ListAfter(ctx context.Context, conversationID, afterID int64, limit int) ([]model.Message, error)
	ListUpdatedSince(ctx context.Context, conversationID, updatedAt, id int64, limit int) ([]model.Message, error)
	Latest(ctx context.Context, conversationID int64) (model.Message, error)
	CountAfter(ctx context.Context, conversationID, afterID int64) (int64, error)
	ListBySender(ctx context.Context, senderID int64, limit int) ([]model.Message, error)
	ListBySenderBefore(ctx context.Context, senderID, beforeID int64, limit int) ([]model.Message, error)
	UpdateTimestamp(ctx context.Context, id, updatedAt int64) (model.Message, error)
	SoftDelete(ctx context.Context, id, deletedAt, updatedAt int64) (model.Message, error)
	Restore(ctx context.Context, id, updatedAt int64) (model.Message, error)
}

type MessageTextRepository interface {
	Create(ctx context.Context, row *model.MessageText) (model.MessageText, error)
	Get(ctx context.Context, messageID int64) (model.MessageText, error)
	GetByMessageIDs(ctx context.Context, messageIDs []int64) ([]model.MessageText, error)
	Update(ctx context.Context, messageID int64, content *string, editedAt int64) (model.MessageText, error)
}

type MessageTextAttachmentRepository interface {
	Create(ctx context.Context, row *model.MessageTextAttachment) (model.MessageTextAttachment, error)
	CreateMany(ctx context.Context, rows []model.MessageTextAttachment) ([]model.MessageTextAttachment, error)
	ListByTextMessage(ctx context.Context, textMessageID int64) ([]model.MessageTextAttachment, error)
	ListByTextMessageIDs(ctx context.Context, textMessageIDs []int64) ([]model.MessageTextAttachment, error)
	ListByFile(ctx context.Context, fileID int64) ([]model.MessageTextAttachment, error)
	Delete(ctx context.Context, textMessageID, fileID int64) error
	DeleteByMessage(ctx context.Context, textMessageID int64) error
}

type MessageTextMentionRepository interface {
	CreateMany(ctx context.Context, rows []model.MessageTextMention) ([]model.MessageTextMention, error)
	ListByTextMessage(ctx context.Context, textMessageID int64) ([]model.MessageTextMention, error)
	ListByTextMessageIDs(ctx context.Context, textMessageIDs []int64) ([]model.MessageTextMention, error)
	ListByUser(ctx context.Context, userID int64, limit int) ([]model.MessageTextMention, error)
	ListByUserBefore(ctx context.Context, userID, beforeTextMessageID int64, limit int) ([]model.MessageTextMention, error)
	DeleteByMessage(ctx context.Context, textMessageID int64) error
}

type MessageTextPinRepository interface {
	Create(ctx context.Context, row *model.MessageTextPin) (model.MessageTextPin, error)
	Get(ctx context.Context, conversationID, textMessageID int64) (model.MessageTextPin, error)
	ListByConversation(ctx context.Context, conversationID int64) ([]model.MessageTextPin, error)
	Delete(ctx context.Context, conversationID, textMessageID int64) error
}

type MessageTextMemberDeleteRepository interface {
	Create(ctx context.Context, row *model.MessageTextMemberDelete) (model.MessageTextMemberDelete, error)
	Get(ctx context.Context, messageTextID, memberID int64) (model.MessageTextMemberDelete, error)
	ListByMember(ctx context.Context, memberID int64) ([]model.MessageTextMemberDelete, error)
	ListByMemberAndMessageTextIDs(ctx context.Context, memberID int64, messageTextIDs []int64) ([]model.MessageTextMemberDelete, error)
	Delete(ctx context.Context, messageTextID, memberID int64) error
	DeleteByMessage(ctx context.Context, messageTextID int64) error
}

type MessageSystemRepository interface {
	Create(ctx context.Context, row *model.MessageSystem) (model.MessageSystem, error)
	Get(ctx context.Context, messageID int64) (model.MessageSystem, error)
	GetByMessageIDs(ctx context.Context, messageIDs []int64) ([]model.MessageSystem, error)
}

type MessageReactionRepository interface {
	Create(ctx context.Context, row *model.MessageReaction) (model.MessageReaction, error)
	Get(ctx context.Context, messageID, userID int64, emoji string) (model.MessageReaction, error)
	ListByMessage(ctx context.Context, messageID int64) ([]model.MessageReaction, error)
	ListByMessageIDs(ctx context.Context, messageIDs []int64) ([]model.MessageReaction, error)
	Delete(ctx context.Context, messageID, userID int64, emoji string) error
}

type FileRepository interface {
	Create(ctx context.Context, row *model.File) (model.File, error)
	GetByID(ctx context.Context, id int64) (model.File, error)
	GetByStorageKey(ctx context.Context, storageKey string) (model.File, error)
	GetByIDs(ctx context.Context, ids []int64) ([]model.File, error)
	ListByUploader(ctx context.Context, uploaderID int64, limit int) ([]model.File, error)
	ListBySHA256(ctx context.Context, sha256 []byte) ([]model.File, error)
	ListPending(ctx context.Context, limit int) ([]model.File, error)
	UpdateStatus(ctx context.Context, id int64, status string, updatedAt int64) (model.File, error)
	UpdateMedia(ctx context.Context, id int64, width, height, durationMs *int64, updatedAt int64) (model.File, error)
}

type UserRepos struct {
	UserRepository // repo.User.GetByID
	RefreshToken   UserRefreshTokenRepository
	Friendship     UserFriendshipRepository
	Block          UserBlockRepository
}

type ConversationRepos struct {
	ConversationCoreRepository // repo.Conversation.GetByID
	Direct                     ConversationDirectRepository
	Group                      GroupRepos
}

type GroupRepos struct {
	ConversationGroupRepository // repo.Conversation.Group.Get
	Invite                      ConversationGroupInviteRepository
	MembershipRequest           ConversationGroupMembershipRequestRepository
}

type MemberRepos struct {
	MemberCoreRepository // repo.Member.Get
	Direct               MemberDirectRepository
	Group                MemberGroupRepository
}

type MessageRepos struct {
	MessageCoreRepository // repo.Message.GetByID
	Text                  TextRepos
	System                MessageSystemRepository
	Reaction              MessageReactionRepository
}

type TextRepos struct {
	MessageTextRepository // repo.Message.Text.Get
	Attachment            MessageTextAttachmentRepository
	MemberDelete          MessageTextMemberDeleteRepository
	Mention               MessageTextMentionRepository
	Pin                   MessageTextPinRepository
}

type Repository struct {
	User         UserRepos
	Conversation ConversationRepos
	Member       MemberRepos
	Message      MessageRepos
	File         FileRepository
}

type Utility struct {
	HashID *hashid.HashID
	Clock  *timer.Timer
	Token  *token.Signer
}

type Service struct {
	transactor *database.Transactor
	utils      Utility
	repo       Repository
}

func NewService(transactor *database.Transactor, repo Repository, utils Utility) *Service {
	return &Service{
		transactor: transactor,
		utils:      utils,
		repo:       repo,
	}
}
