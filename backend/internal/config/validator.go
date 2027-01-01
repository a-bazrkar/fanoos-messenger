package config

import (
	"fmt"
	"time"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/constant"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/token"
)

func (c *Config) validate() error {
	if err := c.Token.Validate(); err != nil {
		return err
	}
	if err := c.Policy.validate(c.Token); err != nil {
		return err
	}
	if err := c.MembersCache.Validate(); err != nil {
		return err
	}
	if c.Presence.MaxSubscriptionsPerConn <= 0 {
		return fmt.Errorf("PRESENCE_MAX_SUBSCRIPTIONS_PER_CONN must be > 0")
	}
	return c.WebSocket.Validate()
}

func (p PolicyConfig) validate(tokenCfg token.Config) error {
	if p.LogRetention < tokenCfg.AccessTTL {
		return fmt.Errorf("SESSION_LOG_RETENTION must be >= TOKEN_ACCESS_TTL")
	}
	if p.LogRetention < tokenCfg.RefreshReuseGrace {
		return fmt.Errorf("SESSION_LOG_RETENTION must be >= TOKEN_REFRESH_REUSE_GRACE")
	}
	if p.ReuseDetection && p.LogRetention < tokenCfg.RefreshTTL+24*time.Hour {
		return fmt.Errorf("SESSION_LOG_RETENTION must be >= TOKEN_REFRESH_TTL + 24h when POLICY_REUSE_DETECTION is true")
	}
	known := constant.DefaultSessionLogEvents()
	for event := range p.SessionLogEvents {
		if _, ok := known[event]; !ok {
			return fmt.Errorf("POLICY_SESSION_LOG_EVENTS contains unknown event %q", event)
		}
	}
	_, hasRotate := p.SessionLogEvents[constant.SessionLogEventRotate]
	if p.ReuseDetection && (!p.SessionLogging || !hasRotate) {
		return fmt.Errorf("POLICY_SESSION_LOG_EVENTS must include rotate when POLICY_REUSE_DETECTION is true")
	}
	return nil
}
