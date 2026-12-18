package config

import (
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/database"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/ids"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/logger"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/storage"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/token"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/websocket"
)

// Config is the process configuration. Load fills it from the environment.
type Config struct {
	Debug      bool
	Metrics    bool
	Logger     logger.Config
	Database   database.Config
	Storage    storage.Config
	HttpConfig HttpConfig
	Token      token.Config
	HashID     ids.Config
	WebSocket  websocket.Config
}

type HttpConfig struct {
	Host           string
	Port           int
	TrustedProxies []string
}
