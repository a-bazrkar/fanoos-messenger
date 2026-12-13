package websocket

import (
	"time"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/errcore"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/errcore/transport"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/metrics"
	gorillaws "github.com/gorilla/websocket"
)

func (c *Conn) readLoop() {
	if err := c.raw.SetReadDeadline(time.Now().Add(c.cfg.PongWait)); err != nil {
		return
	}
	c.raw.SetReadLimit(c.cfg.MaxMessageSize)
	c.raw.SetPongHandler(func(string) error {
		return c.raw.SetReadDeadline(time.Now().Add(c.cfg.PongWait))
	})
	keys := c.keys()
	for {
		kind, data, err := c.raw.ReadMessage()
		if err != nil {
			return
		}
		metrics.WSFrameReceived()
		if !c.allowFrame() {
			frame := c.errorOutbound(inbound{}, errcore.New(c.context(), keys.RateLimited))
			frame.closeReason = closeFrameLimit
			c.sendThenClose(frame)
			return
		}
		if kind != gorillaws.TextMessage {
			c.enqueueError(inbound{}, errcore.New(c.context(), keys.InvalidMessage), false)
			continue
		}
		msg, err := decodeInbound(c.context(), data, keys)
		if err != nil {
			c.enqueueError(inbound{}, err, false)
			continue
		}
		select {
		case <-c.done:
			return
		case c.inbound <- msg:
		default:
			c.enqueueError(msg, errcore.New(c.context(), keys.RateLimited), false)
		}
	}
}

func (c *Conn) writeLoop() {
	ticker := time.NewTicker(c.cfg.PingPeriod)
	defer ticker.Stop()
	keys := c.keys()
	for {
		select {
		case <-c.done:
			return
		case <-ticker.C:
			if c.expired() {
				frame := c.errorOutbound(inbound{}, errcore.New(c.context(), keys.TokenExpired))
				_ = c.writeFrame(frame)
				return
			}
			if err := c.raw.SetWriteDeadline(time.Now().Add(c.cfg.WriteWait)); err != nil {
				return
			}
			if err := c.raw.WriteMessage(gorillaws.PingMessage, nil); err != nil {
				return
			}
		case frame := <-c.send:
			if c.expired() && frame.closeCode == 0 && !frame.normalClose {
				frame = c.errorOutbound(inbound{}, errcore.New(c.context(), keys.TokenExpired))
			}
			if err := c.writeFrame(frame); err != nil {
				return
			}
			if frame.closeCode != 0 || frame.normalClose {
				return
			}
		}
	}
}

func (c *Conn) writeFrame(frame outbound) error {
	if len(frame.payload) > 0 {
		if err := c.raw.SetWriteDeadline(time.Now().Add(c.cfg.WriteWait)); err != nil {
			return err
		}
		if err := c.raw.WriteMessage(gorillaws.TextMessage, frame.payload); err != nil {
			return err
		}
		metrics.WSFrameSent()
	}
	if frame.closeCode != 0 {
		return transport.WriteClose(c.raw, frame.closeCode, frame.closeReason)
	}
	if frame.normalClose {
		reason := frame.closeReason
		if reason == "" {
			reason = closeShutdown
		}
		payload := gorillaws.FormatCloseMessage(gorillaws.CloseNormalClosure, reason)
		return c.raw.WriteControl(gorillaws.CloseMessage, payload, time.Now().Add(c.cfg.WriteWait))
	}
	return nil
}

func (c *Conn) allowFrame() bool {
	if c == nil || c.cfg.FrameRate <= 0 {
		return true
	}
	ok, _ := c.Allow("frame", Limit{Rate: c.cfg.FrameRate, Burst: c.cfg.FrameBurst})
	return ok
}

func (c *Conn) sendThenClose(frame outbound) {
	if c == nil {
		return
	}
	frame.normalClose = true
	if frame.closeReason == "" {
		frame.closeReason = closeFrameLimit
	}
	if !c.trySend(frame) {
		c.force()
		return
	}
	wait := c.cfg.WriteWait
	if wait <= 0 {
		wait = time.Second
	}
	timer := time.NewTimer(wait)
	defer timer.Stop()
	select {
	case <-c.done:
	case <-timer.C:
		c.force()
	}
}

func (c *Conn) dispatch() {
	for msg := range c.inbound {
		if c.isKicked() || c.isClosed() {
			continue
		}
		c.handle(msg)
	}
}

func (c *Conn) handle(msg inbound) {
	keys := c.keys()
	if c.expired() {
		c.enqueueError(msg, errcore.New(c.context(), keys.TokenExpired), true)
		return
	}
	ctx := &Context{Context: c.context(), Conn: c, in: msg}
	if c.router == nil {
		c.reply(msg, nil, errcore.New(c.context(), errcore.InternalUnexpectedErrorKey))
		return
	}
	result, err := c.router.Dispatch(ctx)
	c.reply(msg, result, err)
}

func (c *Conn) reply(msg inbound, result any, err error) {
	if err != nil {
		c.enqueueError(msg, err, true)
		return
	}
	if msg.ID == "" {
		return
	}
	payload, merr := marshalResult(msg.Type, msg.ID, result)
	if merr != nil {
		c.enqueueError(msg, errcore.Wrap(c.context(), errcore.InternalUnexpectedErrorKey, merr), true)
		return
	}
	if !c.sendWait(outbound{payload: payload}) && !c.isClosed() {
		metrics.WSSendDropped()
		c.force()
	}
}
