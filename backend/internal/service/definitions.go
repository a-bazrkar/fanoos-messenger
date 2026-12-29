package service

import (
	"time"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/event"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/database"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/geoip"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/logger"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/timer"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/token"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/service/cache"
)

type UserRepos struct {
	UserRepository // repo.User.GetByID
	Session        UserSessionRepository
	SessionLog     UserSessionLogRepository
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

type Policy struct {
	MaxActive      int
	MaxLifetime    time.Duration
	StoreIP        bool
	StoreCountry   bool
	StoreCity      bool
	ReuseDetection bool
	LogRetention   time.Duration
}

type Dependencies struct {
	Transactor *database.Transactor
	Repo       Repository
	Clock      *timer.Timer
	Token      *token.Signer
	Policy     Policy
	GeoIP      geoip.Locator
	Pub        Publisher
	Events     *event.Factory
	Sessions   Sessions
	Cache      Caches
	Log        logger.Logger
}

type Caches struct {
	Member  *cache.Members
	Revoked *cache.Revoked
}

type Service struct {
	transactor *database.Transactor
	repo       Repository
	clock      *timer.Timer
	token      *token.Signer
	policy     Policy
	geoip      geoip.Locator
	cache      Caches
	pub        Publisher
	events     *event.Factory
	sessions   Sessions
	log        logger.Logger
	internal   internalOps
	shared     sharedOps
}

// internalOps holds helpers used by one exposed_*.go file.
// Internal helpers may call shared helpers. Shared helpers must never call internal ones.
type internalOps struct {
	auth     internalAuth
	user     internalUser
	reaction internalReaction
}

// sharedOps holds helpers used by more than one exposed_*.go file.
// When an internal helper gets a second caller in another exposed file, move it here.
type sharedOps struct {
	session  sharedSession
	policy   sharedPolicy
	presence sharedPresence
	access   sharedAccess
}
