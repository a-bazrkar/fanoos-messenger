package websocket

import (
	"errors"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/errcore"
)

// Keys are the registry keys this package raises.
// The application fills them from its catalog when constructing the Hub.
// This package does not import the application error catalog.
type Keys struct {
	InvalidMessage  errcore.Key
	MethodNotFound  errcore.Key
	ConnectionLimit errcore.Key
	Unauthorized    errcore.Key
	Forbidden       errcore.Key
	TokenExpired    errcore.Key
	InvalidInput    errcore.Key
	MissingField    errcore.Key
	RateLimited     errcore.Key
	Unavailable     errcore.Key
}

// Validate reports empty key fields.
func (k Keys) Validate() error {
	switch {
	case k.InvalidMessage == "":
		return errors.New("websocket: Keys.InvalidMessage is required")
	case k.MethodNotFound == "":
		return errors.New("websocket: Keys.MethodNotFound is required")
	case k.ConnectionLimit == "":
		return errors.New("websocket: Keys.ConnectionLimit is required")
	case k.Unauthorized == "":
		return errors.New("websocket: Keys.Unauthorized is required")
	case k.Forbidden == "":
		return errors.New("websocket: Keys.Forbidden is required")
	case k.TokenExpired == "":
		return errors.New("websocket: Keys.TokenExpired is required")
	case k.InvalidInput == "":
		return errors.New("websocket: Keys.InvalidInput is required")
	case k.MissingField == "":
		return errors.New("websocket: Keys.MissingField is required")
	case k.RateLimited == "":
		return errors.New("websocket: Keys.RateLimited is required")
	case k.Unavailable == "":
		return errors.New("websocket: Keys.Unavailable is required")
	default:
		return nil
	}
}

func (h *Hub) keysOrEmpty() Keys {
	if h == nil {
		return Keys{}
	}
	return h.keys
}

func (c *Conn) keys() Keys {
	if c == nil {
		return Keys{}
	}
	if c.hub != nil {
		return c.hub.keys
	}
	return c.errKeys
}

func (c *Context) keys() Keys {
	if c == nil {
		return Keys{}
	}
	if c.Conn != nil {
		return c.Conn.keys()
	}
	return Keys{}
}

// ErrorKeys returns the error catalog keys for this context.
func (c *Context) ErrorKeys() Keys {
	return c.keys()
}
