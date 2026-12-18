package websocket

import (
	"context"
	"encoding/json"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/errcore"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/hashid"
)

// Context is one inbound frame plus the connection it arrived on.
// It implements context.Context through the embedded value.
type Context struct {
	context.Context
	Conn *Conn
	in   inbound
}

// Method returns the inbound type, such as ping.
func (c *Context) Method() string {
	return c.in.Type
}

// MessageID returns the client correlation id.
// An empty id means the frame is a notification and a successful handler writes nothing.
func (c *Context) MessageID() string {
	return c.in.ID
}

// Data returns the raw JSON data field.
func (c *Context) Data() json.RawMessage {
	return c.in.Data
}

// Bind decodes the data field into dst.
// Missing data leaves dst unchanged.
func (c *Context) Bind(dst any) error {
	keys := c.keys()
	if dst == nil {
		return errcore.New(c.Context, keys.InvalidInput)
	}
	if len(c.in.Data) == 0 || string(c.in.Data) == "null" {
		return nil
	}
	if err := json.Unmarshal(c.in.Data, dst); err != nil {
		if hashid.IsInvalid(err) {
			return errcore.New(c.Context, keys.InvalidInput)
		}
		return errcore.Wrap(c.Context, keys.InvalidMessage, err)
	}
	if err := hashid.RejectZero(dst); err != nil {
		return errcore.New(c.Context, keys.InvalidInput)
	}
	return nil
}

// NewContext builds a handler context for method.
func NewContext(ctx context.Context, conn *Conn, method, id string) *Context {
	return &Context{Context: ctx, Conn: conn, in: inbound{Type: method, ID: id}}
}

// NewConn builds a connection stub with keys and user id (for tests and middleware).
func NewConn(keys Keys, userID UserID) *Conn {
	ctx, cancel := context.WithCancel(context.Background())
	return &Conn{hub: &Hub{keys: keys}, userID: userID, base: ctx, cancel: cancel, done: make(chan struct{})}
}
