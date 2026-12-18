package service

import (
	"context"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/constant"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/model"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/database"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/ids"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/timer"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/token"
)

type UserRepository interface {
	Create(ctx context.Context, row *model.User) (model.User, error)
	GetByID(ctx context.Context, id ids.User) (model.User, error)
	GetByUsername(ctx context.Context, username string) (model.User, error)
	GetByEmail(ctx context.Context, email string) (model.User, error)
	GetByIDs(ctx context.Context, ids []ids.User) ([]model.User, error)
	Search(ctx context.Context, query string, limit int) ([]model.User, error)
	UpdateUsername(ctx context.Context, id ids.User, username string, updatedAt timer.Millis) (model.User, error)
	UpdateEmail(ctx context.Context, id ids.User, email string, updatedAt timer.Millis) (model.User, error)
	UpdatePassword(ctx context.Context, id ids.User, passwordHash string, updatedAt timer.Millis) (model.User, error)
	UpdateDisplayName(ctx context.Context, id ids.User, displayName string, updatedAt timer.Millis) (model.User, error)
	UpdateAvatar(ctx context.Context, id ids.User, avatarFileID *ids.File, updatedAt timer.Millis) (model.User, error)
	UpdateStatus(ctx context.Context, id ids.User, status constant.UserStatus, updatedAt timer.Millis) (model.User, error)
	UpdateLastSeen(ctx context.Context, id ids.User, lastSeenAt timer.Millis) (model.User, error)
	SoftDelete(ctx context.Context, id ids.User, deletedAt, updatedAt timer.Millis) (model.User, error)
	Restore(ctx context.Context, id ids.User, updatedAt timer.Millis) (model.User, error)
}

type UserRefreshTokenRepository interface {
	Create(ctx context.Context, row *model.UserRefreshToken) (model.UserRefreshToken, error)
	GetByHash(ctx context.Context, tokenHash string) (model.UserRefreshToken, error)
	GetByID(ctx context.Context, id ids.RefreshToken) (model.UserRefreshToken, error)
	ListByUser(ctx context.Context, userID ids.User) ([]model.UserRefreshToken, error)
	Revoke(ctx context.Context, id ids.RefreshToken, revokedAt timer.Millis) (model.UserRefreshToken, error)
	RevokeAllByUser(ctx context.Context, userID ids.User, revokedAt timer.Millis) error
	UpdateExpiresAt(ctx context.Context, id ids.RefreshToken, expiresAt timer.Millis) (model.UserRefreshToken, error)
	DeleteExpired(ctx context.Context, now timer.Millis) error
	ListExpired(ctx context.Context, now timer.Millis, limit int) ([]model.UserRefreshToken, error)
	ListUnrevoked(ctx context.Context, limit int) ([]model.UserRefreshToken, error)
	ListActive(ctx context.Context, now timer.Millis, limit int) ([]model.UserRefreshToken, error)
}

type UserFriendshipRepository interface {
	Create(ctx context.Context, row *model.UserFriendship) (model.UserFriendship, error)
	GetByID(ctx context.Context, id ids.Friendship) (model.UserFriendship, error)
	GetPair(ctx context.Context, userID, otherID ids.User) (model.UserFriendship, error)
	ListByUser(ctx context.Context, userID ids.User) ([]model.UserFriendship, error)
	Accept(ctx context.Context, requesterID, addresseeID ids.User, updatedAt timer.Millis) (model.UserFriendship, error)
	DeletePair(ctx context.Context, userID, otherID ids.User) error
	ListMutualFriendIDs(ctx context.Context, userID, otherID ids.User) ([]ids.User, error)
}

type UserBlockRepository interface {
	Create(ctx context.Context, row *model.UserBlock) (model.UserBlock, error)
	Get(ctx context.Context, blockerID, blockedID ids.User) (model.UserBlock, error)
	ListByBlocker(ctx context.Context, blockerID ids.User) ([]model.UserBlock, error)
	ListByBlocked(ctx context.Context, blockedID ids.User) ([]model.UserBlock, error)
	ListBetween(ctx context.Context, userID, otherID ids.User) ([]model.UserBlock, error)
	Delete(ctx context.Context, blockerID, blockedID ids.User) error
	DeleteAllByUser(ctx context.Context, userID ids.User) error
}

type ConversationCoreRepository interface {
	Create(ctx context.Context, row *model.Conversation) (model.Conversation, error)
	GetByID(ctx context.Context, id ids.Conversation) (model.Conversation, error)
	GetByIDs(ctx context.Context, ids []ids.Conversation) ([]model.Conversation, error)
	GetSelf(ctx context.Context, createdBy ids.User) (model.Conversation, error)
	GetByIdempotencyKey(ctx context.Context, createdBy ids.User, key string) (model.Conversation, error)
	UpdateTimestamp(ctx context.Context, id ids.Conversation, updatedAt timer.Millis) (model.Conversation, error)
	SoftDelete(ctx context.Context, id ids.Conversation, deletedAt, updatedAt timer.Millis) (model.Conversation, error)
	Restore(ctx context.Context, id ids.Conversation, updatedAt timer.Millis) (model.Conversation, error)
}

type ConversationDirectRepository interface {
	Create(ctx context.Context, row *model.ConversationDirect) (model.ConversationDirect, error)
	Get(ctx context.Context, conversationID ids.Conversation) (model.ConversationDirect, error)
	GetByUsers(ctx context.Context, userAID, userBID ids.User) (model.ConversationDirect, error)
	ListByUser(ctx context.Context, userID ids.User) ([]model.ConversationDirect, error)
}

type ConversationGroupRepository interface {
	Create(ctx context.Context, row *model.ConversationGroup) (model.ConversationGroup, error)
	Get(ctx context.Context, conversationID ids.Conversation) (model.ConversationGroup, error)
	UpdateName(ctx context.Context, conversationID ids.Conversation, name string) (model.ConversationGroup, error)
	UpdateDescription(ctx context.Context, conversationID ids.Conversation, description *string) (model.ConversationGroup, error)
	UpdateAvatar(ctx context.Context, conversationID ids.Conversation, avatarFileID *ids.File) (model.ConversationGroup, error)
	UpdateViewHistory(ctx context.Context, conversationID ids.Conversation, viewHistory bool) (model.ConversationGroup, error)
	SearchByName(ctx context.Context, query string, limit int) ([]model.ConversationGroup, error)
}

type ConversationGroupInviteRepository interface {
	Create(ctx context.Context, row *model.ConversationGroupInvite) (model.ConversationGroupInvite, error)
	GetByCode(ctx context.Context, code string) (model.ConversationGroupInvite, error)
	ListByGroup(ctx context.Context, groupConversationID ids.Conversation) ([]model.ConversationGroupInvite, error)
	IncrementUse(ctx context.Context, code string) (model.ConversationGroupInvite, error)
	Revoke(ctx context.Context, code string, revokedAt timer.Millis) (model.ConversationGroupInvite, error)
	UpdateExpiresAt(ctx context.Context, code string, expiresAt *timer.Millis) (model.ConversationGroupInvite, error)
	UpdateMaxUses(ctx context.Context, code string, maxUses *int64) (model.ConversationGroupInvite, error)
	Delete(ctx context.Context, code string) error
	DeleteExpired(ctx context.Context, now timer.Millis) error
}

type ConversationGroupMembershipRequestRepository interface {
	Create(ctx context.Context, row *model.ConversationGroupMembershipRequest) (model.ConversationGroupMembershipRequest, error)
	GetByID(ctx context.Context, id ids.JoinRequest) (model.ConversationGroupMembershipRequest, error)
	GetPending(ctx context.Context, groupConversationID ids.Conversation, userID ids.User) (model.ConversationGroupMembershipRequest, error)
	ListPendingByGroup(ctx context.Context, groupConversationID ids.Conversation) ([]model.ConversationGroupMembershipRequest, error)
	ListByUser(ctx context.Context, userID ids.User) ([]model.ConversationGroupMembershipRequest, error)
	UpdateStatus(ctx context.Context, id ids.JoinRequest, status constant.JoinRequestStatus, updatedAt timer.Millis) (model.ConversationGroupMembershipRequest, error)
}

type MemberCoreRepository interface {
	Create(ctx context.Context, row *model.Member) (model.Member, error)
	CreateMany(ctx context.Context, rows []model.Member) ([]model.Member, error)
	Get(ctx context.Context, conversationID ids.Conversation, userID ids.User) (model.Member, error)
	GetByID(ctx context.Context, id ids.Member) (model.Member, error)
	ListByConversation(ctx context.Context, conversationID ids.Conversation) ([]model.Member, error)
	ListByUser(ctx context.Context, userID ids.User) ([]model.Member, error)
	ListUserIDs(ctx context.Context, conversationID ids.Conversation) ([]ids.User, error)
	CountByConversation(ctx context.Context, conversationID ids.Conversation) (int64, error)
	SetLastRead(ctx context.Context, conversationID ids.Conversation, userID ids.User, readAt timer.Millis, messageID *ids.Message, updatedAt timer.Millis) (model.Member, error)
	SetClearedBefore(ctx context.Context, conversationID ids.Conversation, userID ids.User, messageID *ids.Message, updatedAt timer.Millis) (model.Member, error)
	ListMutualGroupIDs(ctx context.Context, userID, otherID ids.User) ([]ids.Conversation, error)
}

type MemberDirectRepository interface {
	Create(ctx context.Context, row *model.MemberDirect) (model.MemberDirect, error)
	Get(ctx context.Context, memberID ids.Member) (model.MemberDirect, error)
	ListByMemberIDs(ctx context.Context, memberIDs []ids.Member) ([]model.MemberDirect, error)
	SetClosed(ctx context.Context, memberID ids.Member, closed bool) (model.MemberDirect, error)
	SetMuted(ctx context.Context, memberID ids.Member, muted bool) (model.MemberDirect, error)
}

type MemberGroupRepository interface {
	Create(ctx context.Context, row *model.MemberGroup) (model.MemberGroup, error)
	CreateMany(ctx context.Context, rows []model.MemberGroup) ([]model.MemberGroup, error)
	Get(ctx context.Context, memberID ids.Member) (model.MemberGroup, error)
	ListByMemberIDs(ctx context.Context, memberIDs []ids.Member) ([]model.MemberGroup, error)
	SetRole(ctx context.Context, memberID ids.Member, role constant.MemberRole) (model.MemberGroup, error)
	SetNotification(ctx context.Context, memberID ids.Member, level constant.NotificationLevel) (model.MemberGroup, error)
	SetNotificationsMutedUntil(ctx context.Context, memberID ids.Member, until *timer.Millis) (model.MemberGroup, error)
	SetLeft(ctx context.Context, memberID ids.Member, leftAt *timer.Millis, reason *constant.LeftReason) (model.MemberGroup, error)
	SetMemberMuted(ctx context.Context, memberID ids.Member, muted bool, until *timer.Millis) (model.MemberGroup, error)
}

type MessageCoreRepository interface {
	Create(ctx context.Context, row *model.Message) (model.Message, error)
	GetByID(ctx context.Context, id ids.Message) (model.Message, error)
	GetByIDs(ctx context.Context, ids []ids.Message) ([]model.Message, error)
	GetByIdempotencyKey(ctx context.Context, senderID ids.User, key string) (model.Message, error)
	ListNewest(ctx context.Context, conversationID ids.Conversation, limit int) ([]model.Message, error)
	ListBefore(ctx context.Context, conversationID ids.Conversation, beforeID ids.Message, limit int) ([]model.Message, error)
	ListBeforeAfter(ctx context.Context, conversationID ids.Conversation, beforeID, afterID ids.Message, limit int) ([]model.Message, error)
	ListAfter(ctx context.Context, conversationID ids.Conversation, afterID ids.Message, limit int) ([]model.Message, error)
	ListUpdatedSince(ctx context.Context, conversationID ids.Conversation, updatedAt timer.Millis, id ids.Message, limit int) ([]model.Message, error)
	Latest(ctx context.Context, conversationID ids.Conversation) (model.Message, error)
	CountAfter(ctx context.Context, conversationID ids.Conversation, afterID ids.Message) (int64, error)
	ListBySender(ctx context.Context, senderID ids.User, limit int) ([]model.Message, error)
	ListBySenderBefore(ctx context.Context, senderID ids.User, beforeID ids.Message, limit int) ([]model.Message, error)
	UpdateTimestamp(ctx context.Context, id ids.Message, updatedAt timer.Millis) (model.Message, error)
	SoftDelete(ctx context.Context, id ids.Message, deletedAt, updatedAt timer.Millis) (model.Message, error)
	Restore(ctx context.Context, id ids.Message, updatedAt timer.Millis) (model.Message, error)
}

type MessageTextRepository interface {
	Create(ctx context.Context, row *model.MessageText) (model.MessageText, error)
	Get(ctx context.Context, messageID ids.Message) (model.MessageText, error)
	GetByMessageIDs(ctx context.Context, messageIDs []ids.Message) ([]model.MessageText, error)
	Update(ctx context.Context, messageID ids.Message, content *string, editedAt timer.Millis) (model.MessageText, error)
}

type MessageAttachmentRepository interface {
	Create(ctx context.Context, row *model.MessageAttachment) (model.MessageAttachment, error)
	CreateMany(ctx context.Context, rows []model.MessageAttachment) ([]model.MessageAttachment, error)
	ListByMessage(ctx context.Context, messageID ids.Message) ([]model.MessageAttachment, error)
	ListByMessageIDs(ctx context.Context, messageIDs []ids.Message) ([]model.MessageAttachment, error)
	ListByFile(ctx context.Context, fileID ids.File) ([]model.MessageAttachment, error)
	Delete(ctx context.Context, messageID ids.Message, fileID ids.File) error
	DeleteByMessage(ctx context.Context, messageID ids.Message) error
}

type MessageTextPinRepository interface {
	Create(ctx context.Context, row *model.MessageTextPin) (model.MessageTextPin, error)
	Get(ctx context.Context, conversationID ids.Conversation, textMessageID ids.Message) (model.MessageTextPin, error)
	ListByConversation(ctx context.Context, conversationID ids.Conversation) ([]model.MessageTextPin, error)
	Delete(ctx context.Context, conversationID ids.Conversation, textMessageID ids.Message) error
}

type MemberMessageTextPinRepository interface {
	Create(ctx context.Context, row *model.MemberMessageTextPin) (model.MemberMessageTextPin, error)
	Get(ctx context.Context, messageTextID ids.Message, memberID ids.Member) (model.MemberMessageTextPin, error)
	ListByMember(ctx context.Context, memberID ids.Member) ([]model.MemberMessageTextPin, error)
	ListByMemberAndMessageTextIDs(ctx context.Context, memberID ids.Member, messageTextIDs []ids.Message) ([]model.MemberMessageTextPin, error)
	Delete(ctx context.Context, messageTextID ids.Message, memberID ids.Member) error
	DeleteByMessage(ctx context.Context, messageTextID ids.Message) error
}

type MemberMessageDeleteRepository interface {
	Create(ctx context.Context, row *model.MemberMessageDelete) (model.MemberMessageDelete, error)
	Get(ctx context.Context, messageID ids.Message, memberID ids.Member) (model.MemberMessageDelete, error)
	ListByMember(ctx context.Context, memberID ids.Member) ([]model.MemberMessageDelete, error)
	ListByMemberAndMessageIDs(ctx context.Context, memberID ids.Member, messageIDs []ids.Message) ([]model.MemberMessageDelete, error)
	Delete(ctx context.Context, messageID ids.Message, memberID ids.Member) error
	DeleteByMessage(ctx context.Context, messageID ids.Message) error
}

type MemberUnreadMentionRepository interface {
	Create(ctx context.Context, row *model.MemberUnreadMention) (model.MemberUnreadMention, error)
	CreateMany(ctx context.Context, rows []model.MemberUnreadMention) ([]model.MemberUnreadMention, error)
	Get(ctx context.Context, memberID ids.Member, messageID ids.Message) (model.MemberUnreadMention, error)
	ListByMember(ctx context.Context, memberID ids.Member) ([]model.MemberUnreadMention, error)
	ListByMemberAndMessageIDs(ctx context.Context, memberID ids.Member, messageIDs []ids.Message) ([]model.MemberUnreadMention, error)
	Delete(ctx context.Context, memberID ids.Member, messageID ids.Message) error
	DeleteByMember(ctx context.Context, memberID ids.Member) error
	DeleteByMessage(ctx context.Context, messageID ids.Message) error
}

type MemberUnreadReactionRepository interface {
	Create(ctx context.Context, row *model.MemberUnreadReaction) (model.MemberUnreadReaction, error)
	Get(ctx context.Context, reactionID ids.Reaction) (model.MemberUnreadReaction, error)
	ListByMember(ctx context.Context, memberID ids.Member) ([]model.MemberUnreadReaction, error)
	ListByMemberAndMessageIDs(ctx context.Context, memberID ids.Member, messageIDs []ids.Message) ([]model.MemberUnreadReaction, error)
	Delete(ctx context.Context, reactionID ids.Reaction) error
	DeleteByMember(ctx context.Context, memberID ids.Member) error
	DeleteByMessage(ctx context.Context, messageID ids.Message) error
}

type MessageSystemRepository interface {
	Create(ctx context.Context, row *model.MessageSystem) (model.MessageSystem, error)
	Get(ctx context.Context, messageID ids.Message) (model.MessageSystem, error)
	GetByMessageIDs(ctx context.Context, messageIDs []ids.Message) ([]model.MessageSystem, error)
}

type MessageReactionRepository interface {
	Create(ctx context.Context, row *model.MessageReaction) (model.MessageReaction, error)
	Get(ctx context.Context, messageID ids.Message, userID ids.User, emoji string) (model.MessageReaction, error)
	ListByMessage(ctx context.Context, messageID ids.Message) ([]model.MessageReaction, error)
	ListByMessageIDs(ctx context.Context, messageIDs []ids.Message) ([]model.MessageReaction, error)
	Delete(ctx context.Context, messageID ids.Message, userID ids.User, emoji string) error
}

type FileRepository interface {
	Create(ctx context.Context, row *model.File) (model.File, error)
	GetByID(ctx context.Context, id ids.File) (model.File, error)
	GetByStorageKey(ctx context.Context, storageKey string) (model.File, error)
	GetByIDs(ctx context.Context, ids []ids.File) ([]model.File, error)
	ListByUploader(ctx context.Context, uploaderID ids.User, limit int) ([]model.File, error)
	ListBySHA256(ctx context.Context, sha256 []byte) ([]model.File, error)
	ListPending(ctx context.Context, limit int) ([]model.File, error)
	UpdateStatus(ctx context.Context, id ids.File, status constant.FileStatus, updatedAt timer.Millis) (model.File, error)
	UpdateMedia(ctx context.Context, id ids.File, width, height, durationMs *int64, updatedAt timer.Millis) (model.File, error)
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
	MessageDelete        MemberMessageDeleteRepository
	MessageTextPin       MemberMessageTextPinRepository
	UnreadMention        MemberUnreadMentionRepository
	UnreadReaction       MemberUnreadReactionRepository
}

type MessageRepos struct {
	MessageCoreRepository // repo.Message.GetByID
	Text                  TextRepos
	System                MessageSystemRepository
	Attachment            MessageAttachmentRepository
	Reaction              MessageReactionRepository
}

type TextRepos struct {
	MessageTextRepository // repo.Message.Text.Get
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
	Clock *timer.Timer
	Token *token.Signer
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
