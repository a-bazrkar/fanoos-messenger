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
	Create(ctx context.Context, row *model.User) error
	GetByID(ctx context.Context, id int64) (model.User, error)
	GetByUsername(ctx context.Context, username string) (model.User, error)
	GetByEmail(ctx context.Context, email string) (model.User, error)
	UpdateProfile(ctx context.Context, id int64, displayName string, avatarFileID *int64, status string, updatedAt int64) error
	UpdatePassword(ctx context.Context, id int64, passwordHash string, updatedAt int64) error
	SoftDelete(ctx context.Context, id, deletedAt, updatedAt int64) error
}

type AuthRepository interface {
	Create(ctx context.Context, row *model.Token) error
	GetByHash(ctx context.Context, tokenHash string) (model.Token, error)
	ListByUser(ctx context.Context, userID int64) ([]model.Token, error)
	Revoke(ctx context.Context, id, revokedAt int64) error
}

type FriendshipRepository interface {
	Create(ctx context.Context, row *model.Friendship) error
	GetByID(ctx context.Context, id int64) (model.Friendship, error)
	Get(ctx context.Context, requesterID, addresseeID int64) (model.Friendship, error)
	GetPair(ctx context.Context, userID, otherID int64) (model.Friendship, error)
	ListByRequester(ctx context.Context, requesterID int64) ([]model.Friendship, error)
	ListByAddressee(ctx context.Context, addresseeID int64) ([]model.Friendship, error)
	Accept(ctx context.Context, requesterID, addresseeID, updatedAt int64) error
	Delete(ctx context.Context, requesterID, addresseeID int64) error
}

type BlockRepository interface {
	Create(ctx context.Context, row *model.Block) error
	Get(ctx context.Context, blockerID, blockedID int64) (model.Block, error)
	ListByBlocker(ctx context.Context, blockerID int64) ([]model.Block, error)
	ListByBlocked(ctx context.Context, blockedID int64) ([]model.Block, error)
	Delete(ctx context.Context, blockerID, blockedID int64) error
}

type FileRepository interface {
	Create(ctx context.Context, row *model.File) error
	GetByID(ctx context.Context, id int64) (model.File, error)
	GetByStorageKey(ctx context.Context, storageKey string) (model.File, error)
	ListPending(ctx context.Context) ([]model.File, error)
	UpdateStatus(ctx context.Context, id int64, status string, updatedAt int64) error
}

type ConversationCoreRepository interface {
	Create(ctx context.Context, row *model.Conversation) error
	GetByID(ctx context.Context, id int64) (model.Conversation, error)
	GetSelf(ctx context.Context, createdBy int64) (model.Conversation, error)
	SoftDelete(ctx context.Context, id, deletedAt, updatedAt int64) error
}

type ConversationDirectRepository interface {
	Create(ctx context.Context, row *model.DirectConversation) error
	Get(ctx context.Context, conversationID int64) (model.DirectConversation, error)
	GetByUsers(ctx context.Context, userAID, userBID int64) (model.DirectConversation, error)
}

type ConversationGroupRepository interface {
	Create(ctx context.Context, row *model.GroupConversation) error
	Get(ctx context.Context, conversationID int64) (model.GroupConversation, error)
	Update(ctx context.Context, conversationID int64, name string, description *string, avatarFileID *int64, viewHistory bool) error
}

type ConversationRepository struct {
	Core   ConversationCoreRepository
	Direct ConversationDirectRepository
	Group  ConversationGroupRepository
}

type MemberCoreRepository interface {
	Create(ctx context.Context, row *model.Member) error
	Get(ctx context.Context, conversationID, userID int64) (model.Member, error)
	GetByID(ctx context.Context, id int64) (model.Member, error)
	ListByConversation(ctx context.Context, conversationID int64) ([]model.Member, error)
	ListByUser(ctx context.Context, userID int64) ([]model.Member, error)
	SetLastRead(ctx context.Context, conversationID, userID, readAt int64, messageID *int64, updatedAt int64) error
	SetClearedBefore(ctx context.Context, conversationID, userID int64, messageID *int64, updatedAt int64) error
}

type MemberDirectRepository interface {
	Create(ctx context.Context, row *model.DirectMember) error
	Get(ctx context.Context, memberID int64) (model.DirectMember, error)
	SetClosed(ctx context.Context, memberID int64, closed bool) error
	SetMuted(ctx context.Context, memberID int64, muted bool) error
}

type MemberGroupRepository interface {
	Create(ctx context.Context, row *model.GroupMember) error
	Get(ctx context.Context, memberID int64) (model.GroupMember, error)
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
	Create(ctx context.Context, row *model.Message) error
	GetByID(ctx context.Context, id int64) (model.Message, error)
	GetByIdempotencyKey(ctx context.Context, senderID int64, key string) (model.Message, error)
	ListBefore(ctx context.Context, conversationID, beforeID int64, limit int) ([]model.Message, error)
	ListUpdatedSince(ctx context.Context, conversationID, updatedAt, id int64, limit int) ([]model.Message, error)
	SoftDelete(ctx context.Context, id, deletedAt, updatedAt int64) error
}

type MessageTextRepository interface {
	Create(ctx context.Context, row *model.TextMessage) error
	Get(ctx context.Context, messageID int64) (model.TextMessage, error)
	Update(ctx context.Context, messageID int64, content *string, editedAt int64) error
}

type MessageSystemRepository interface {
	Create(ctx context.Context, row *model.SystemMessage) error
	Get(ctx context.Context, messageID int64) (model.SystemMessage, error)
}

type MessageRepository struct {
	Core   MessageCoreRepository
	Text   MessageTextRepository
	System MessageSystemRepository
}

type AttachmentRepository interface {
	Create(ctx context.Context, row *model.Attachment) error
	ListByTextMessage(ctx context.Context, textMessageID int64) ([]model.Attachment, error)
	Delete(ctx context.Context, textMessageID, fileID int64) error
}

type ReactionRepository interface {
	Create(ctx context.Context, row *model.Reaction) error
	ListByMessage(ctx context.Context, messageID int64) ([]model.Reaction, error)
	Delete(ctx context.Context, messageID, userID int64, emoji string) error
}

type InviteRepository interface {
	Create(ctx context.Context, row *model.Invite) error
	GetByCode(ctx context.Context, code string) (model.Invite, error)
	ListByGroup(ctx context.Context, groupConversationID int64) ([]model.Invite, error)
	IncrementUse(ctx context.Context, code string) error
	Revoke(ctx context.Context, code string, revokedAt int64) error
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
