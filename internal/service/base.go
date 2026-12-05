package service

import (
	"context"

	"github.com/a-bazrkar/love-backend-go/internal/model"
	"github.com/a-bazrkar/love-backend-go/internal/packages/database"
	"github.com/a-bazrkar/love-backend-go/internal/packages/hashid"
	"github.com/a-bazrkar/love-backend-go/internal/packages/timer"
	"github.com/a-bazrkar/love-backend-go/internal/packages/token"
)

type UserRepository interface {
	Create(ctx context.Context, row *model.User) (model.User, error)
	GetByID(ctx context.Context, id int64) (model.User, error)
	GetByUsername(ctx context.Context, username string) (model.User, error)
	GetByEmail(ctx context.Context, email string) (model.User, error)
	GetByIDs(ctx context.Context, ids []int64) ([]model.User, error)
	Search(ctx context.Context, query string, limit int) ([]model.User, error)
	UpdateUsername(ctx context.Context, id int64, username string, updatedAt int64) error
	UpdateEmail(ctx context.Context, id int64, email string, updatedAt int64) error
	UpdatePassword(ctx context.Context, id int64, passwordHash string, updatedAt int64) error
	UpdateDisplayName(ctx context.Context, id int64, displayName string, updatedAt int64) error
	UpdateAvatar(ctx context.Context, id int64, avatarFileID *int64, updatedAt int64) error
	UpdateStatus(ctx context.Context, id int64, status string, updatedAt int64) error
	UpdateLastSeen(ctx context.Context, id int64, lastSeenAt int64) error
	SoftDelete(ctx context.Context, id, deletedAt, updatedAt int64) error
	Restore(ctx context.Context, id, updatedAt int64) error
}

type AuthRepository interface {
	Create(ctx context.Context, row *model.Token) (model.Token, error)
	GetByHash(ctx context.Context, tokenHash string) (model.Token, error)
	GetByID(ctx context.Context, id int64) (model.Token, error)
	ListByUser(ctx context.Context, userID int64) ([]model.Token, error)
	Revoke(ctx context.Context, id, revokedAt int64) error
	RevokeAllByUser(ctx context.Context, userID, revokedAt int64) error
	UpdateExpiresAt(ctx context.Context, id, expiresAt int64) error
	DeleteExpired(ctx context.Context, now int64) error
	ListExpired(ctx context.Context, now int64, limit int) ([]model.Token, error)
	ListUnrevoked(ctx context.Context, limit int) ([]model.Token, error)
	ListActive(ctx context.Context, now int64, limit int) ([]model.Token, error)
}

type FriendshipRepository interface {
	Create(ctx context.Context, row *model.Friendship) (model.Friendship, error)
	GetByID(ctx context.Context, id int64) (model.Friendship, error)
	GetPair(ctx context.Context, userID, otherID int64) (model.Friendship, error)
	ListByUser(ctx context.Context, userID int64) ([]model.Friendship, error)
	Accept(ctx context.Context, requesterID, addresseeID, updatedAt int64) error
	DeletePair(ctx context.Context, userID, otherID int64) error
	ListMutualFriendIDs(ctx context.Context, userID, otherID int64) ([]int64, error)
}

type BlockRepository interface {
	Create(ctx context.Context, row *model.Block) (model.Block, error)
	Get(ctx context.Context, blockerID, blockedID int64) (model.Block, error)
	ListByBlocker(ctx context.Context, blockerID int64) ([]model.Block, error)
	ListByBlocked(ctx context.Context, blockedID int64) ([]model.Block, error)
	ListBetween(ctx context.Context, userID, otherID int64) ([]model.Block, error)
	Delete(ctx context.Context, blockerID, blockedID int64) error
	DeleteAllByUser(ctx context.Context, userID int64) error
}

type FileRepository interface {
	Create(ctx context.Context, row *model.File) (model.File, error)
	GetByID(ctx context.Context, id int64) (model.File, error)
	GetByStorageKey(ctx context.Context, storageKey string) (model.File, error)
	GetByIDs(ctx context.Context, ids []int64) ([]model.File, error)
	ListByUploader(ctx context.Context, uploaderID int64, limit int) ([]model.File, error)
	ListBySHA256(ctx context.Context, sha256 []byte) ([]model.File, error)
	ListPending(ctx context.Context, limit int) ([]model.File, error)
	UpdateStatus(ctx context.Context, id int64, status string, updatedAt int64) error
	UpdateMedia(ctx context.Context, id int64, width, height, durationMs *int64, updatedAt int64) error
}

type ConversationCoreRepository interface {
	Create(ctx context.Context, row *model.Conversation) (model.Conversation, error)
	GetByID(ctx context.Context, id int64) (model.Conversation, error)
	GetByIDs(ctx context.Context, ids []int64) ([]model.Conversation, error)
	GetSelf(ctx context.Context, createdBy int64) (model.Conversation, error)
	UpdateTimestamp(ctx context.Context, id, updatedAt int64) error
	SoftDelete(ctx context.Context, id, deletedAt, updatedAt int64) error
	Restore(ctx context.Context, id, updatedAt int64) error
}

type ConversationDirectRepository interface {
	Create(ctx context.Context, row *model.DirectConversation) (model.DirectConversation, error)
	Get(ctx context.Context, conversationID int64) (model.DirectConversation, error)
	GetByUsers(ctx context.Context, userAID, userBID int64) (model.DirectConversation, error)
	ListByUser(ctx context.Context, userID int64) ([]model.DirectConversation, error)
}

type ConversationGroupRepository interface {
	Create(ctx context.Context, row *model.GroupConversation) (model.GroupConversation, error)
	Get(ctx context.Context, conversationID int64) (model.GroupConversation, error)
	UpdateName(ctx context.Context, conversationID int64, name string) error
	UpdateDescription(ctx context.Context, conversationID int64, description *string) error
	UpdateAvatar(ctx context.Context, conversationID int64, avatarFileID *int64) error
	UpdateViewHistory(ctx context.Context, conversationID int64, viewHistory bool) error
	SearchByName(ctx context.Context, query string, limit int) ([]model.GroupConversation, error)
}

type ConversationRepository struct {
	Core   ConversationCoreRepository
	Direct ConversationDirectRepository
	Group  ConversationGroupRepository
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
	SetLastRead(ctx context.Context, conversationID, userID, readAt int64, messageID *int64, updatedAt int64) error
	SetClearedBefore(ctx context.Context, conversationID, userID int64, messageID *int64, updatedAt int64) error
	ListMutualGroupIDs(ctx context.Context, userID, otherID int64) ([]int64, error)
}

type MemberDirectRepository interface {
	Create(ctx context.Context, row *model.DirectMember) (model.DirectMember, error)
	Get(ctx context.Context, memberID int64) (model.DirectMember, error)
	ListByMemberIDs(ctx context.Context, memberIDs []int64) ([]model.DirectMember, error)
	SetClosed(ctx context.Context, memberID int64, closed bool) error
	SetMuted(ctx context.Context, memberID int64, muted bool) error
}

type MemberGroupRepository interface {
	Create(ctx context.Context, row *model.GroupMember) (model.GroupMember, error)
	CreateMany(ctx context.Context, rows []model.GroupMember) ([]model.GroupMember, error)
	Get(ctx context.Context, memberID int64) (model.GroupMember, error)
	ListByMemberIDs(ctx context.Context, memberIDs []int64) ([]model.GroupMember, error)
	SetRole(ctx context.Context, memberID int64, role string) error
	SetNotification(ctx context.Context, memberID int64, level string) error
	SetNotificationsMutedUntil(ctx context.Context, memberID int64, until *int64) error
	SetLeft(ctx context.Context, memberID int64, leftAt *int64, reason *string) error
	SetMemberMuted(ctx context.Context, memberID int64, muted bool, until *int64) error
}

type MemberRepository struct {
	Core   MemberCoreRepository
	Direct MemberDirectRepository
	Group  MemberGroupRepository
}

type MessageCoreRepository interface {
	Create(ctx context.Context, row *model.Message) (model.Message, error)
	GetByID(ctx context.Context, id int64) (model.Message, error)
	GetByIDs(ctx context.Context, ids []int64) ([]model.Message, error)
	GetByIdempotencyKey(ctx context.Context, senderID int64, key string) (model.Message, error)
	ListBefore(ctx context.Context, conversationID, beforeID, afterID int64, limit int) ([]model.Message, error)
	ListAfter(ctx context.Context, conversationID, afterID int64, limit int) ([]model.Message, error)
	ListUpdatedSince(ctx context.Context, conversationID, updatedAt, id int64, limit int) ([]model.Message, error)
	Latest(ctx context.Context, conversationID int64) (model.Message, error)
	CountAfter(ctx context.Context, conversationID, afterID int64) (int64, error)
	ListBySender(ctx context.Context, senderID, beforeID int64, limit int) ([]model.Message, error)
	UpdateTimestamp(ctx context.Context, id, updatedAt int64) error
	SoftDelete(ctx context.Context, id, deletedAt, updatedAt int64) error
	Restore(ctx context.Context, id, updatedAt int64) error
}

type MessageTextRepository interface {
	Create(ctx context.Context, row *model.TextMessage) (model.TextMessage, error)
	Get(ctx context.Context, messageID int64) (model.TextMessage, error)
	GetByMessageIDs(ctx context.Context, messageIDs []int64) ([]model.TextMessage, error)
	Update(ctx context.Context, messageID int64, content *string, editedAt int64) error
}

type MessageSystemRepository interface {
	Create(ctx context.Context, row *model.SystemMessage) (model.SystemMessage, error)
	Get(ctx context.Context, messageID int64) (model.SystemMessage, error)
	GetByMessageIDs(ctx context.Context, messageIDs []int64) ([]model.SystemMessage, error)
}

type MessageRepository struct {
	Core   MessageCoreRepository
	Text   MessageTextRepository
	System MessageSystemRepository
}

type AttachmentRepository interface {
	Create(ctx context.Context, row *model.Attachment) (model.Attachment, error)
	CreateMany(ctx context.Context, rows []model.Attachment) ([]model.Attachment, error)
	ListByTextMessage(ctx context.Context, textMessageID int64) ([]model.Attachment, error)
	ListByTextMessageIDs(ctx context.Context, textMessageIDs []int64) ([]model.Attachment, error)
	ListByFile(ctx context.Context, fileID int64) ([]model.Attachment, error)
	Delete(ctx context.Context, textMessageID, fileID int64) error
	DeleteByMessage(ctx context.Context, textMessageID int64) error
}

type ReactionRepository interface {
	Create(ctx context.Context, row *model.Reaction) (model.Reaction, error)
	Get(ctx context.Context, messageID, userID int64, emoji string) (model.Reaction, error)
	ListByMessage(ctx context.Context, messageID int64) ([]model.Reaction, error)
	ListByMessageIDs(ctx context.Context, messageIDs []int64) ([]model.Reaction, error)
	Delete(ctx context.Context, messageID, userID int64, emoji string) error
}

type MentionRepository interface {
	CreateMany(ctx context.Context, rows []model.MessageMention) ([]model.MessageMention, error)
	ListByMessage(ctx context.Context, messageID int64) ([]model.MessageMention, error)
	ListByMessageIDs(ctx context.Context, messageIDs []int64) ([]model.MessageMention, error)
	ListByUser(ctx context.Context, userID, beforeMessageID int64, limit int) ([]model.MessageMention, error)
	DeleteByMessage(ctx context.Context, messageID int64) error
}

type PinRepository interface {
	Create(ctx context.Context, row *model.PinnedMessage) (model.PinnedMessage, error)
	Get(ctx context.Context, conversationID, messageID int64) (model.PinnedMessage, error)
	ListByConversation(ctx context.Context, conversationID int64) ([]model.PinnedMessage, error)
	Delete(ctx context.Context, conversationID, messageID int64) error
}

type JoinRequestRepository interface {
	Create(ctx context.Context, row *model.JoinRequest) (model.JoinRequest, error)
	GetByID(ctx context.Context, id int64) (model.JoinRequest, error)
	GetPending(ctx context.Context, groupConversationID, userID int64) (model.JoinRequest, error)
	ListPendingByGroup(ctx context.Context, groupConversationID int64) ([]model.JoinRequest, error)
	ListByUser(ctx context.Context, userID int64) ([]model.JoinRequest, error)
	UpdateStatus(ctx context.Context, id int64, status string, updatedAt int64) error
}

type InviteRepository interface {
	Create(ctx context.Context, row *model.Invite) (model.Invite, error)
	GetByCode(ctx context.Context, code string) (model.Invite, error)
	ListByGroup(ctx context.Context, groupConversationID int64) ([]model.Invite, error)
	IncrementUse(ctx context.Context, code string) error
	Revoke(ctx context.Context, code string, revokedAt int64) error
	UpdateExpiresAt(ctx context.Context, code string, expiresAt *int64) error
	UpdateMaxUses(ctx context.Context, code string, maxUses *int64) error
	Delete(ctx context.Context, code string) error
	DeleteExpired(ctx context.Context, now int64) error
}

type Repository struct {
	User         UserRepository
	Auth         AuthRepository
	Friendship   FriendshipRepository
	Block        BlockRepository
	File         FileRepository
	Conversation ConversationRepository
	Member       MemberRepository
	Message      MessageRepository
	Attachment   AttachmentRepository
	Reaction     ReactionRepository
	Mention      MentionRepository
	Pin          PinRepository
	JoinRequest  JoinRequestRepository
	Invite       InviteRepository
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
