package config

import (
	"errors"
	"fmt"
	"time"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/constant"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/cache"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/database"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/hashid"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/logger"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/storage"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/subscription"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/token"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/websocket"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/transport/rest"
	"github.com/spf13/viper"
)

func Load() (*Config, error) {
	viper.SetConfigType("env")
	viper.AddConfigPath(".")
	viper.SetConfigName(".env")
	viper.AllowEmptyEnv(true)

	viper.AutomaticEnv()
	if err := viper.ReadInConfig(); err != nil {
		if !errors.As(err, &viper.ConfigFileNotFoundError{}) {
			return nil, fmt.Errorf("reading config: %w", err)
		}
	}

	cfg := &Config{
		Debug:   loadBool("APP_DEBUG"),
		Metrics: loadBool("METRICS_ENABLED"),
		Logger: logger.Config{
			Level:  loadString("LOG_LEVEL"),
			Pretty: loadBool("LOG_PRETTY"),
		},
		Database: database.Config{
			Path:          loadString("DATABASE_PATH"),
			MaxOpenConns:  loadInt("DATABASE_MAX_OPEN_CONNS"),
			MaxIdleConns:  loadInt("DATABASE_MAX_IDLE_CONNS"),
			BusyTimeout:   loadDuration("DATABASE_BUSY_TIMEOUT"),
			SlowThreshold: loadDuration("DATABASE_SLOW_THRESHOLD"),
			LogLevel:      database.LogLevel(loadString("DATABASE_LOG_LEVEL")),
			Debug:         loadBool("APP_DEBUG"),
		},
		Storage: storage.Config{
			Root:     loadString("STORAGE_ROOT"),
			MaxBytes: loadInt64("STORAGE_MAX_BYTES"),
		},
		HTTP: rest.Config{
			Host:           loadString("HTTP_HOST"),
			Port:           loadInt("HTTP_PORT"),
			TrustedProxies: loadSliceString("HTTP_TRUSTED_PROXIES"),
		},
		Token: token.Config{
			Keys:              loadString("TOKEN_KEYS"),
			ActiveKID:         loadString("TOKEN_ACTIVE_KID"),
			Issuer:            loadString("TOKEN_ISSUER"),
			AccessTTL:         loadDuration("TOKEN_ACCESS_TTL"),
			RefreshTTL:        loadDuration("TOKEN_REFRESH_TTL"),
			RefreshReuseGrace: loadDurationWithDefault("TOKEN_REFRESH_REUSE_GRACE", 10*time.Second),
		},
		Policy: PolicyConfig{
			MaxActive:        loadIntWithDefault("AUTH_MAX_ACTIVE_SESSIONS", 0),
			MaxLifetime:      loadDurationWithDefault("SESSION_MAX_LIFETIME", 0),
			StoreIP:          loadBoolWithDefault("POLICY_STORE_IP", true),
			StoreCountry:     loadBoolWithDefault("POLICY_STORE_COUNTRY", true),
			StoreCity:        loadBoolWithDefault("POLICY_STORE_CITY", true),
			ReuseDetection:   loadBoolWithDefault("POLICY_REUSE_DETECTION", true),
			SessionLogging:   loadBoolWithDefault("POLICY_SESSION_LOGGING", true),
			SessionLogEvents: loadSessionLogEvents("POLICY_SESSION_LOG_EVENTS", constant.DefaultSessionLogEvents()),
			LogRetention:     loadDurationWithDefault("SESSION_LOG_RETENTION", 720*time.Hour),
		},
		MembersCache: cache.Config{
			MaxSize: loadIntWithDefault("CACHE_MEMBERS_MAX_SIZE", 10000),
			TTL:     loadDurationWithDefault("CACHE_MEMBERS_TTL", 30*time.Minute),
		},
		Watch: subscription.Config{
			MaxPerConn: loadIntWithDefault("USER_WATCH_MAX_PER_CONN", 200),
		},
		GeoIPPath:       loadStringOptional("GEOIP_DATABASE_PATH"),
		CleanupInterval: loadDurationWithDefault("CLEANUP_INTERVAL", time.Hour),
		HashID: hashid.Config{
			Salt:      loadString("HASHID_SALT"),
			MinLength: loadInt("HASHID_MIN_LENGTH"),
			Alphabet:  loadString("HASHID_ALPHABET"),
		},
		WebSocket: websocket.Config{
			WriteWait:        loadDuration("WEBSOCKET_WRITE_WAIT"),
			PongWait:         loadDuration("WEBSOCKET_PONG_WAIT"),
			PingPeriod:       loadDuration("WEBSOCKET_PING_PERIOD"),
			MaxMessageSize:   loadInt64("WEBSOCKET_MAX_MESSAGE_SIZE"),
			SendBuffer:       loadInt("WEBSOCKET_SEND_BUFFER"),
			InboundBuffer:    loadInt("WEBSOCKET_INBOUND_BUFFER"),
			MaxConnections:   loadInt("WEBSOCKET_MAX_CONNECTIONS"),
			MaxConnsPerUser:  loadInt("WEBSOCKET_MAX_CONNS_PER_USER"),
			FrameRate:        loadFloat64("WEBSOCKET_FRAME_RATE"),
			FrameBurst:       loadInt("WEBSOCKET_FRAME_BURST"),
			AllowedOrigins:   loadSliceString("WEBSOCKET_ALLOWED_ORIGINS"),
			HandshakeTimeout: loadDuration("WEBSOCKET_HANDSHAKE_TIMEOUT"),
		},
	}
	if err := cfg.validate(); err != nil {
		return nil, err
	}
	return cfg, nil
}
