package config

import (
	"github.com/a-bazrkar/love-backend-go/internal/packages/database"
	"github.com/a-bazrkar/love-backend-go/internal/packages/hashid"
	"github.com/a-bazrkar/love-backend-go/internal/packages/logger"
	"github.com/a-bazrkar/love-backend-go/internal/packages/storage"
	"github.com/a-bazrkar/love-backend-go/internal/packages/token"
	"github.com/a-bazrkar/love-backend-go/internal/packages/websocket"
	"github.com/a-bazrkar/love-backend-go/internal/transport/rest"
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
}
