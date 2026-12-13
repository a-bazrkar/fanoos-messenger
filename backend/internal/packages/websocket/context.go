package websocket

import (
	"context"
	"encoding/json"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/errcore"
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
	if c == nil {
		return ""
	}
	return c.in.Type
}

// MessageID returns the client correlation id.
// An empty id means the frame is a notification and a successful handler writes nothing.
func (c *Context) MessageID() string {
	if c == nil {
		return ""
	}
	return c.in.ID
}

// Data returns the raw JSON data field.
func (c *Context) Data() json.RawMessage {
	if c == nil {
		return nil
	}
	return c.in.Data
}

// Bind decodes the data field into dst.
// Missing data leaves dst unchanged.
func (c *Context) Bind(dst any) error {
	keys := c.keys()
	if c == nil || dst == nil {
		return errcore.New(contextOf(c), keys.InvalidInput)
	}
	if len(c.in.Data) == 0 || string(c.in.Data) == "null" {
		return nil
	}
	if err := json.Unmarshal(c.in.Data, dst); err != nil {
		return errcore.Wrap(c.Context, keys.InvalidMessage, err)
	}
	return nil
}

func contextOf(c *Context) context.Context {
	if c == nil || c.Context == nil {
		return context.Background()
	}
	return c.Context
}

// NewContext builds a handler context for method.
func NewContext(ctx context.Context, conn *Conn, method, id string) *Context {
	if ctx == nil {
		ctx = context.Background()
	}
	return &Context{Context: ctx, Conn: conn, in: inbound{Type: method, ID: id}}
}

// NewConn builds a connection stub with keys and user id (for tests and middleware).
func NewConn(keys Keys, userID UserID) *Conn {
	return &Conn{errKeys: keys, userID: userID, done: make(chan struct{})}
}
