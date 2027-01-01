package service

import (
	"time"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/event"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/constant"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/database"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/geoip"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/logger"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/timer"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/token"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/service/cache"
)

type UserRepos struct {
	UserRepository // repo.User.GetByID
	Session        SessionRepos
	Friendship     UserFriendshipRepository
	Block          UserBlockRepository
	Settings       UserSettingsRepository
	Presence       UserPresenceRepository
}

type SessionRepos struct {
	UserSessionRepository // repo.User.Session.GetByID
	Token                 UserSessionTokenRepository
	Log                   UserSessionLogRepository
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
	MaxActive        int
	MaxLifetime      time.Duration
	StoreIP          bool
	StoreCountry     bool
	StoreCity        bool
	ReuseDetection   bool
	SessionLogging   bool
	SessionLogEvents map[constant.SessionLogEvent]struct{}
	LogRetention     time.Duration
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
	Watchers   Watchers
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
	watchers   Watchers
	log        logger.Logger
	internal   internalOps
	shared     sharedOps
}

// internalOps holds each feature's own implementation helpers (internal.auth is auth's).
// Another exposed file may call them when it needs that feature's behavior, and the call
// site then shows the dependency. Two features must not call each other's internals; move
// the common part to sharedOps. Internal helpers may call shared helpers, never the reverse.
type internalOps struct {
	auth     internalAuth
	user     internalUser
	reaction internalReaction
}

// sharedOps holds feature-independent core utilities: policy, presence, watch and access.
type sharedOps struct {
	policy   sharedPolicy
	presence sharedPresence
	watch    sharedWatch
	access   sharedAccess
}
