package config

import (
	"time"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/constant"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/cache"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/database"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/hashid"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/logger"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/storage"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/token"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/websocket"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/transport/rest"
)

// Config is the process configuration. Load fills it from the environment.
type Config struct {
	Debug           bool
	Metrics         bool
	Policy          PolicyConfig
	Presence        PresenceConfig
	MembersCache    cache.Config
	GeoIPPath       string
	CleanupInterval time.Duration
	Logger          logger.Config
	Database        database.Config
	Storage         storage.Config
	HTTP            rest.Config
	Token           token.Config
	HashID          hashid.Config
	WebSocket       websocket.Config
}

// PresenceConfig controls live presence subscription limits.
type PresenceConfig struct {
	MaxSubscriptionsPerConn int
}

// PolicyConfig is session lifetime, location storage, and reuse policy.
type PolicyConfig struct {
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
