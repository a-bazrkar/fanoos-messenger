package config

import (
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
	Debug     bool
	Metrics   bool
	Logger    logger.Config
	Database  database.Config
	Storage   storage.Config
	HTTP      rest.Config
	Token     token.Config
	HashID    hashid.Config
	WebSocket websocket.Config
	GeoIP     GeoIPConfig
}

// GeoIPConfig selects an optional MaxMind-format city database.
type GeoIPConfig struct {
	DatabasePath string
}
