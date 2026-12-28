package service

import (
	"context"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/domain"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/event"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/constant"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/id"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/model"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/database"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/logger"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/timer"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/token"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/service/cache"
)

type UserRepository interface {
	Create(ctx context.Context, row *model.User) (model.User, error)
	GetByID(ctx context.Context, id id.User) (model.User, error)
	GetByIDWithDeleted(ctx context.Context, id id.User) (model.User, error)
	GetByUsername(ctx context.Context, username string) (model.User, error)
	GetByEmail(ctx context.Context, email string) (model.User, error)
	GetByIDs(ctx context.Context, userIDs []id.User) ([]model.User, error)
	GetByIDsWithDeleted(ctx context.Context, userIDs []id.User) ([]model.User, error)
	Search(ctx context.Context, query string, limit int) ([]model.User, error)
	UpdateUsername(ctx context.Context, userID id.User, username string, updatedAt timer.Millis) (model.User, error)
	UpdateEmail(ctx context.Context, userID id.User, email string, updatedAt timer.Millis) (model.User, error)
	UpdatePassword(ctx context.Context, userID id.User, passwordHash string, updatedAt timer.Millis) (model.User, error)
	UpdateDisplayName(ctx context.Context, userID id.User, displayName string, updatedAt timer.Millis) (model.User, error)
	UpdateAvatar(ctx context.Context, userID id.User, avatarFileID *id.File, updatedAt timer.Millis) (model.User, error)
	PresenceAudienceIDs(ctx context.Context, userID id.User, visibility constant.Visibility) ([]id.User, error)
	SoftDelete(ctx context.Context, userID id.User, at timer.Millis) error
}

type UserSettingsRepository interface {
	Create(ctx context.Context, row *model.UserSettings) (model.UserSettings, error)
	Get(ctx context.Context, userID id.User) (model.UserSettings, error)
	Update(ctx context.Context, userID id.User, values map[string]any, updatedAt timer.Millis) (model.UserSettings, error)
}

type UserPresenceRepository interface {
	Create(ctx context.Context, row *model.UserPresence) (model.UserPresence, error)
	Get(ctx context.Context, userID id.User) (model.UserPresence, error)
	UpdateLastSeen(ctx context.Context, userID id.User, lastSeenAt timer.Millis) (model.UserPresence, error)
}

type UserSessionRepository interface {
	Create(ctx context.Context, row *model.UserSession) (model.UserSession, error)
	GetByID(ctx context.Context, sessionID id.Session) (model.UserSession, error)
	GetActiveByInstallationKey(ctx context.Context, userID id.User, installationKey string) (model.UserSession, error)
	Update(ctx context.Context, sessionID id.Session, name, userAgent *string, lastSeenAt timer.Millis) error
	ListActiveByUser(ctx context.Context, userID id.User) ([]model.UserSession, error)
	CountActiveByUser(ctx context.Context, userID id.User) (int64, error)
	ListRevokedSince(ctx context.Context, since timer.Millis) ([]model.UserSession, error)
	Revoke(ctx context.Context, userID id.User, sessionID id.Session, at timer.Millis) ([]id.Session, error)
	RevokeOthersByUser(ctx context.Context, userID id.User, keepID id.Session, at timer.Millis) ([]id.Session, error)
	RevokeAllByUser(ctx context.Context, userID id.User, at timer.Millis) ([]id.Session, error)
}

type UserRefreshTokenRepository interface {
	Create(ctx context.Context, row *model.UserRefreshToken) (model.UserRefreshToken, error)
	GetByHash(ctx context.Context, tokenHash string, now timer.Millis) (model.UserRefreshToken, error)
	GetByHashWithRotate(ctx context.Context, tokenHash string) (model.UserRefreshToken, error)
	GetActiveBySession(ctx context.Context, sessionID id.Session, now timer.Millis) (model.UserRefreshToken, error)
	ListActiveBySession(ctx context.Context, sessionID id.Session, now timer.Millis) ([]model.UserRefreshToken, error)
	GetByID(ctx context.Context, tokenID id.RefreshToken, now timer.Millis) (model.UserRefreshToken, error)
	GetByIDWithRotate(ctx context.Context, tokenID id.RefreshToken) (model.UserRefreshToken, error)
	ListByUser(ctx context.Context, userID id.User, now timer.Millis) ([]model.UserRefreshToken, error)
	ListActiveByUser(ctx context.Context, userID id.User, now timer.Millis) ([]model.UserRefreshToken, error)
	CountActiveByUser(ctx context.Context, userID id.User, now timer.Millis) (int64, error)
	Rotate(ctx context.Context, tokenID id.RefreshToken, oldHash string, now timer.Millis) error
	RotateLiveBySession(ctx context.Context, sessionID id.Session, now timer.Millis) error
	UpdateExpiresAt(ctx context.Context, tokenID id.RefreshToken, expiresAt timer.Millis) (model.UserRefreshToken, error)
	DeleteExpired(ctx context.Context, now timer.Millis) error
	ListExpired(ctx context.Context, now timer.Millis, limit int) ([]model.UserRefreshToken, error)
	ListUnrotated(ctx context.Context, limit int) ([]model.UserRefreshToken, error)
	ListActive(ctx context.Context, now timer.Millis, limit int) ([]model.UserRefreshToken, error)
}

type UserFriendshipRepository interface {
	Create(ctx context.Context, row *model.UserFriendship) (model.UserFriendship, error)
	GetByID(ctx context.Context, id id.Friendship) (model.UserFriendship, error)
	GetPair(ctx context.Context, userID, otherID id.User) (model.UserFriendship, error)
	ListByUser(ctx context.Context, userID id.User) ([]model.UserFriendship, error)
	Accept(ctx context.Context, requesterID, addresseeID id.User, at timer.Millis) error
	DeletePair(ctx context.Context, userID, otherID id.User) error
	ListMutualFriendIDs(ctx context.Context, userID, otherID id.User) ([]id.User, error)
}

type UserBlockRepository interface {
	Create(ctx context.Context, row *model.UserBlock) (model.UserBlock, error)
	Get(ctx context.Context, blockerID, blockedID id.User) (model.UserBlock, error)
	ListByBlocker(ctx context.Context, blockerID id.User) ([]model.UserBlock, error)
	ListByBlocked(ctx context.Context, blockedID id.User) ([]model.UserBlock, error)
	ListBetween(ctx context.Context, userID, otherID id.User) ([]model.UserBlock, error)
	Delete(ctx context.Context, blockerID, blockedID id.User) error
	DeleteAllByUser(ctx context.Context, userID id.User) error
}

type ConversationRepository interface {
	Create(ctx context.Context, row *model.Conversation) (model.Conversation, error)
	GetByID(ctx context.Context, id id.Conversation) (model.Conversation, error)
	GetByIDWithDeleted(ctx context.Context, id id.Conversation) (model.Conversation, error)
	GetByIDs(ctx context.Context, conversationIDs []id.Conversation) ([]model.Conversation, error)
	GetByIDsWithDeleted(ctx context.Context, conversationIDs []id.Conversation) ([]model.Conversation, error)
	GetSelf(ctx context.Context, createdBy id.User) (model.Conversation, error)
	GetByIdempotencyKey(ctx context.Context, createdBy id.User, key string) (model.Conversation, error)
	UpdateTimestamp(ctx context.Context, convID id.Conversation, updatedAt timer.Millis) (model.Conversation, error)
	SoftDelete(ctx context.Context, convID id.Conversation, at timer.Millis) error
}

type ConversationDirectRepository interface {
	Create(ctx context.Context, row *model.ConversationDirect) (model.ConversationDirect, error)
	Get(ctx context.Context, conversationID id.Conversation) (model.ConversationDirect, error)
	GetByUsers(ctx context.Context, userAID, userBID id.User) (model.ConversationDirect, error)
	ListByUser(ctx context.Context, userID id.User) ([]model.ConversationDirect, error)
}

type ConversationGroupRepository interface {
	Create(ctx context.Context, row *model.ConversationGroup) (model.ConversationGroup, error)
	Get(ctx context.Context, conversationID id.Conversation) (model.ConversationGroup, error)
	UpdateName(ctx context.Context, conversationID id.Conversation, name string) (model.ConversationGroup, error)
	UpdateDescription(ctx context.Context, conversationID id.Conversation, description *string) (model.ConversationGroup, error)
	UpdateAvatar(ctx context.Context, conversationID id.Conversation, avatarFileID *id.File) (model.ConversationGroup, error)
	UpdateViewHistory(ctx context.Context, conversationID id.Conversation, viewHistory bool) (model.ConversationGroup, error)
	SearchByName(ctx context.Context, query string, limit int) ([]model.ConversationGroup, error)
}

type ConversationGroupInviteRepository interface {
	Create(ctx context.Context, row *model.ConversationGroupInvite) (model.ConversationGroupInvite, error)
	GetByCode(ctx context.Context, code string, now timer.Millis) (model.ConversationGroupInvite, error)
	GetByCodeWithRevoked(ctx context.Context, code string) (model.ConversationGroupInvite, error)
	ListByGroup(ctx context.Context, groupConversationID id.Conversation, now timer.Millis) ([]model.ConversationGroupInvite, error)
	IncrementUse(ctx context.Context, code string, now timer.Millis) error
	Revoke(ctx context.Context, code string, at timer.Millis) error
	UpdateExpiresAt(ctx context.Context, code string, expiresAt *timer.Millis) (model.ConversationGroupInvite, error)
	UpdateMaxUses(ctx context.Context, code string, maxUses *int64) (model.ConversationGroupInvite, error)
	Delete(ctx context.Context, code string) error
	DeleteExpired(ctx context.Context, now timer.Millis) error
}

type ConversationGroupJoinRequestRepository interface {
	Create(ctx context.Context, row *model.ConversationGroupJoinRequest) (model.ConversationGroupJoinRequest, error)
	GetByID(ctx context.Context, id id.JoinRequest) (model.ConversationGroupJoinRequest, error)
	GetByIDWithResolved(ctx context.Context, id id.JoinRequest) (model.ConversationGroupJoinRequest, error)
	GetPending(ctx context.Context, groupConversationID id.Conversation, userID id.User) (model.ConversationGroupJoinRequest, error)
	ListPendingByGroup(ctx context.Context, groupConversationID id.Conversation) ([]model.ConversationGroupJoinRequest, error)
	ListByUser(ctx context.Context, userID id.User) ([]model.ConversationGroupJoinRequest, error)
	ListByUserWithResolved(ctx context.Context, userID id.User) ([]model.ConversationGroupJoinRequest, error)
	Approve(ctx context.Context, requestID id.JoinRequest, at timer.Millis) error
	Reject(ctx context.Context, requestID id.JoinRequest, at timer.Millis) error
}

type MemberRepository interface {
	Create(ctx context.Context, row *model.Member) (model.Member, error)
	CreateMany(ctx context.Context, rows []model.Member) ([]model.Member, error)
	Get(ctx context.Context, conversationID id.Conversation, userID id.User) (model.Member, error)
	GetByID(ctx context.Context, id id.Member) (model.Member, error)
	ListByConversation(ctx context.Context, conversationID id.Conversation) ([]model.Member, error)
	ListByUser(ctx context.Context, userID id.User) ([]model.Member, error)
	ListUserIDs(ctx context.Context, conversationID id.Conversation) ([]id.User, error)
	CountByConversation(ctx context.Context, conversationID id.Conversation) (int64, error)
	ActiveUserIDs(ctx context.Context, conv id.Conversation) ([]id.User, error)
	SetLastRead(ctx context.Context, memberID id.Member, readAt timer.Millis, messageID id.Message, at timer.Millis) (bool, error)
	SetClearedBefore(ctx context.Context, memberID id.Member, messageID id.Message, at timer.Millis) (bool, error)
	ListMutualGroupIDs(ctx context.Context, userID, otherID id.User) ([]id.Conversation, error)
}

type MemberDirectRepository interface {
	Create(ctx context.Context, row *model.MemberDirect) (model.MemberDirect, error)
	Get(ctx context.Context, memberID id.Member) (model.MemberDirect, error)
	ListByMemberIDs(ctx context.Context, memberIDs []id.Member) ([]model.MemberDirect, error)
	SetClosed(ctx context.Context, memberID id.Member, closed bool) error
	SetMuted(ctx context.Context, memberID id.Member, muted bool) error
}

type MemberGroupRepository interface {
	Create(ctx context.Context, row *model.MemberGroup) (model.MemberGroup, error)
	CreateMany(ctx context.Context, rows []model.MemberGroup) ([]model.MemberGroup, error)
	Get(ctx context.Context, memberID id.Member) (model.MemberGroup, error)
	GetWithLeft(ctx context.Context, memberID id.Member) (model.MemberGroup, error)
	ListByMemberIDs(ctx context.Context, memberIDs []id.Member) ([]model.MemberGroup, error)
	ActiveAdminUserIDs(ctx context.Context, conv id.Conversation) ([]id.User, error)
	SetRole(ctx context.Context, memberID id.Member, role constant.MemberRole) error
	SetNotification(ctx context.Context, memberID id.Member, level constant.NotificationLevel) error
	SetNotificationsMutedUntil(ctx context.Context, memberID id.Member, until *timer.Millis) error
	MarkLeft(ctx context.Context, memberID id.Member, at timer.Millis, reason constant.LeftReason) error
	MarkRejoined(ctx context.Context, memberID id.Member) error
	MarkSilenced(ctx context.Context, memberID id.Member, until *timer.Millis) error
	MarkUnsilenced(ctx context.Context, memberID id.Member) error
}

type MessageRepository interface {
	Create(ctx context.Context, row *model.Message) (model.Message, error)
	GetByID(ctx context.Context, id id.Message) (model.Message, error)
	GetByIDWithDeleted(ctx context.Context, id id.Message) (model.Message, error)
	GetByIDs(ctx context.Context, messageIDs []id.Message) ([]model.Message, error)
	GetByIDsWithDeleted(ctx context.Context, messageIDs []id.Message) ([]model.Message, error)
	GetByIdempotencyKey(ctx context.Context, senderID id.User, key string) (model.Message, error)
	GetByIdempotencyKeyWithDeleted(ctx context.Context, senderID id.User, key string) (model.Message, error)
	ListNewest(ctx context.Context, conversationID id.Conversation, limit int) ([]model.Message, error)
	ListNewestWithDeleted(ctx context.Context, conversationID id.Conversation, limit int) ([]model.Message, error)
	ListBefore(ctx context.Context, conversationID id.Conversation, beforeID id.Message, limit int) ([]model.Message, error)
	ListBeforeWithDeleted(ctx context.Context, conversationID id.Conversation, beforeID id.Message, limit int) ([]model.Message, error)
	ListBeforeAfter(ctx context.Context, conversationID id.Conversation, beforeID, afterID id.Message, limit int) ([]model.Message, error)
	ListBeforeAfterWithDeleted(ctx context.Context, conversationID id.Conversation, beforeID, afterID id.Message, limit int) ([]model.Message, error)
	ListAfter(ctx context.Context, conversationID id.Conversation, afterID id.Message, limit int) ([]model.Message, error)
	ListAfterWithDeleted(ctx context.Context, conversationID id.Conversation, afterID id.Message, limit int) ([]model.Message, error)
	ListUpdatedSince(ctx context.Context, conversationID id.Conversation, updatedAt timer.Millis, id id.Message, limit int) ([]model.Message, error)
	ListUpdatedSinceWithDeleted(ctx context.Context, conversationID id.Conversation, updatedAt timer.Millis, id id.Message, limit int) ([]model.Message, error)
	Latest(ctx context.Context, conversationID id.Conversation) (model.Message, error)
	CountAfter(ctx context.Context, conversationID id.Conversation, afterID id.Message) (int64, error)
	ListBySender(ctx context.Context, senderID id.User, limit int) ([]model.Message, error)
	ListBySenderBefore(ctx context.Context, senderID id.User, beforeID id.Message, limit int) ([]model.Message, error)
	UpdateTimestamp(ctx context.Context, messageID id.Message, updatedAt timer.Millis) (model.Message, error)
	SoftDelete(ctx context.Context, messageID id.Message, at timer.Millis) error
	Get(ctx context.Context, conv id.Conversation, member id.Member, clearedBefore *id.Message, messageID id.Message) (model.Message, error)
	GetWithDeleted(ctx context.Context, conv id.Conversation, member id.Member, clearedBefore *id.Message, messageID id.Message) (model.Message, error)
	List(ctx context.Context, conv id.Conversation, member id.Member, clearedBefore *id.Message, limit int, before, after *id.Message) (domain.Page[model.Message], error)
	ListWithDeleted(ctx context.Context, conv id.Conversation, member id.Member, clearedBefore *id.Message, limit int, before, after *id.Message) (domain.Page[model.Message], error)
}

type MessageTextRepository interface {
	Create(ctx context.Context, row *model.MessageText) (model.MessageText, error)
	Get(ctx context.Context, messageID id.Message) (model.MessageText, error)
	GetByMessageIDs(ctx context.Context, messageIDs []id.Message) ([]model.MessageText, error)
	Update(ctx context.Context, messageID id.Message, content *string, editedAt timer.Millis) error
}

type MessageAttachmentRepository interface {
	Create(ctx context.Context, row *model.MessageAttachment) (model.MessageAttachment, error)
	CreateMany(ctx context.Context, rows []model.MessageAttachment) ([]model.MessageAttachment, error)
	ListByMessage(ctx context.Context, messageID id.Message) ([]model.MessageAttachment, error)
	ListByMessageIDs(ctx context.Context, messageIDs []id.Message) ([]model.MessageAttachment, error)
	ListByFile(ctx context.Context, fileID id.File) ([]model.MessageAttachment, error)
	Delete(ctx context.Context, messageID id.Message, fileID id.File) error
	DeleteByMessage(ctx context.Context, messageID id.Message) error
}

type MessageTextPinRepository interface {
	Create(ctx context.Context, row *model.MessageTextPin) (model.MessageTextPin, error)
	Get(ctx context.Context, conversationID id.Conversation, textMessageID id.Message) (model.MessageTextPin, error)
	ListByConversation(ctx context.Context, conversationID id.Conversation) ([]model.MessageTextPin, error)
	Delete(ctx context.Context, conversationID id.Conversation, textMessageID id.Message) error
}

type MemberMessageTextPinRepository interface {
	Create(ctx context.Context, row *model.MemberMessageTextPin) (model.MemberMessageTextPin, error)
	Get(ctx context.Context, messageTextID id.Message, memberID id.Member) (model.MemberMessageTextPin, error)
	ListByMember(ctx context.Context, memberID id.Member) ([]model.MemberMessageTextPin, error)
	ListByMemberAndMessageTextIDs(ctx context.Context, memberID id.Member, messageTextIDs []id.Message) ([]model.MemberMessageTextPin, error)
	Delete(ctx context.Context, messageTextID id.Message, memberID id.Member) error
	DeleteByMessage(ctx context.Context, messageTextID id.Message) error
}

type MemberMessageDeleteRepository interface {
	Create(ctx context.Context, row *model.MemberMessageDelete) (model.MemberMessageDelete, error)
	Get(ctx context.Context, messageID id.Message, memberID id.Member) (model.MemberMessageDelete, error)
	ListByMember(ctx context.Context, memberID id.Member) ([]model.MemberMessageDelete, error)
	ListByMemberAndMessageIDs(ctx context.Context, memberID id.Member, messageIDs []id.Message) ([]model.MemberMessageDelete, error)
	Delete(ctx context.Context, messageID id.Message, memberID id.Member) error
	DeleteByMessage(ctx context.Context, messageID id.Message) error
}

type MemberUnreadMentionRepository interface {
	Create(ctx context.Context, row *model.MemberUnreadMention) (model.MemberUnreadMention, error)
	CreateMany(ctx context.Context, rows []model.MemberUnreadMention) ([]model.MemberUnreadMention, error)
	Get(ctx context.Context, memberID id.Member, messageID id.Message) (model.MemberUnreadMention, error)
	ListByMember(ctx context.Context, memberID id.Member) ([]model.MemberUnreadMention, error)
	ListByMemberAndMessageIDs(ctx context.Context, memberID id.Member, messageIDs []id.Message) ([]model.MemberUnreadMention, error)
	Delete(ctx context.Context, memberID id.Member, messageID id.Message) error
	DeleteByMember(ctx context.Context, memberID id.Member) error
	DeleteByMessage(ctx context.Context, messageID id.Message) error
}

type MemberUnreadReactionRepository interface {
	Create(ctx context.Context, row *model.MemberUnreadReaction) (model.MemberUnreadReaction, error)
	CreateWhenMissing(ctx context.Context, row *model.MemberUnreadReaction) error
	Get(ctx context.Context, reactionID id.Reaction) (model.MemberUnreadReaction, error)
	ListByMember(ctx context.Context, memberID id.Member) ([]model.MemberUnreadReaction, error)
	ListByMemberAndMessageIDs(ctx context.Context, memberID id.Member, messageIDs []id.Message) ([]model.MemberUnreadReaction, error)
	Delete(ctx context.Context, reactionID id.Reaction) error
	DeleteByMember(ctx context.Context, memberID id.Member) error
	DeleteByMessage(ctx context.Context, messageID id.Message) error
}

type MessageSystemRepository interface {
	Create(ctx context.Context, row *model.MessageSystem) (model.MessageSystem, error)
	Get(ctx context.Context, messageID id.Message) (model.MessageSystem, error)
	GetByMessageIDs(ctx context.Context, messageIDs []id.Message) ([]model.MessageSystem, error)
}

type MessageReactionRepository interface {
	Upsert(ctx context.Context, reaction *model.MessageReaction) error
	Get(ctx context.Context, messageID id.Message, userID id.User) (model.MessageReaction, error)
	ListByMessage(ctx context.Context, messageID id.Message) ([]model.MessageReaction, error)
	ListByMessageIDs(ctx context.Context, messageIDs []id.Message) ([]model.MessageReaction, error)
	Delete(ctx context.Context, messageID id.Message, userID id.User) error
}

type FileRepository interface {
	Create(ctx context.Context, row *model.File) (model.File, error)
	GetByID(ctx context.Context, id id.File) (model.File, error)
	GetByIDWithPending(ctx context.Context, id id.File) (model.File, error)
	GetByStorageKey(ctx context.Context, storageKey string) (model.File, error)
	GetByStorageKeyWithPending(ctx context.Context, storageKey string) (model.File, error)
	GetByIDs(ctx context.Context, fileIDs []id.File) ([]model.File, error)
	GetByIDsWithPending(ctx context.Context, fileIDs []id.File) ([]model.File, error)
	ListByUploader(ctx context.Context, uploaderID id.User, limit int) ([]model.File, error)
	ListByUploaderWithPending(ctx context.Context, uploaderID id.User, limit int) ([]model.File, error)
	ListBySHA256(ctx context.Context, sha256 []byte) ([]model.File, error)
	ListBySHA256WithPending(ctx context.Context, sha256 []byte) ([]model.File, error)
	ListPending(ctx context.Context, limit int) ([]model.File, error)
	Verify(ctx context.Context, fileID id.File, width, height, durationMs *int64, at timer.Millis) error
}

type UserRepos struct {
	UserRepository // repo.User.GetByID
	Session        UserSessionRepository
	RefreshToken   UserRefreshTokenRepository
	Friendship     UserFriendshipRepository
	Block          UserBlockRepository
	Settings       UserSettingsRepository
	Presence       UserPresenceRepository
}

type ConversationRepos struct {
	ConversationRepository // repo.Conversation.GetByID
	Direct                 ConversationDirectRepository
	Group                  GroupRepos
}

type GroupRepos struct {
	ConversationGroupRepository // repo.Conversation.Group.Get
	Invite                      ConversationGroupInviteRepository
	JoinRequest                 ConversationGroupJoinRequestRepository
}

type MemberRepos struct {
	MemberRepository // repo.Member.Get
	Direct           MemberDirectRepository
	Group            MemberGroupRepository
	MessageDelete    MemberMessageDeleteRepository
	MessageTextPin   MemberMessageTextPinRepository
	UnreadMention    MemberUnreadMentionRepository
	UnreadReaction   MemberUnreadReactionRepository
}

type MessageRepos struct {
	MessageRepository // repo.Message.GetByID
	Text              TextRepos
	System            MessageSystemRepository
	Attachment        MessageAttachmentRepository
	Reaction          MessageReactionRepository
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

type Dependencies struct {
	Transactor        *database.Transactor
	Repo              Repository
	Clock             *timer.Timer
	Token             *token.Signer
	MaxActiveSessions int
	Pub               Publisher
	Events            *event.Factory
	Sessions          Sessions
	Cache             Caches
	Log               logger.Logger
}

type Caches struct {
	Member  *cache.Members
	Revoked *cache.Revoked
}

type Service struct {
	transactor        *database.Transactor
	repo              Repository
	clock             *timer.Timer
	token             *token.Signer
	maxActiveSessions int
	cache             Caches
	pub               Publisher
	events            *event.Factory
	sessions          Sessions
	log               logger.Logger
}

func NewService(deps Dependencies) *Service {
	return &Service{
		transactor:        deps.Transactor,
		repo:              deps.Repo,
		clock:             deps.Clock,
		token:             deps.Token,
		maxActiveSessions: deps.MaxActiveSessions,
		cache:             deps.Cache,
		pub:               deps.Pub,
		events:            deps.Events,
		sessions:          deps.Sessions,
		log:               deps.Log,
	}
}
