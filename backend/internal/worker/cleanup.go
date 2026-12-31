package worker

import (
	"context"
	"time"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/domain"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/constant"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/model"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/helper"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/logger"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/timer"
)

const cleanupBatch = 1000

// Sessions deletes expired or revoked sessions older than the retention cutoff.
type Sessions interface {
	ListExpiredUnlogged(ctx context.Context, now timer.Millis, limit int) ([]domain.ExpiredSession, error)
	DeleteExpired(ctx context.Context, cutoff, now timer.Millis, limit int) (int64, error)
}

// Logs deletes session logs older than the retention cutoff.
type Logs interface {
	CreateMany(ctx context.Context, rows []model.UserSessionLog) ([]model.UserSessionLog, error)
	DeleteBefore(ctx context.Context, cutoff timer.Millis, limit int) (int64, error)
}

// Cleanup removes old sessions and session logs on a ticker.
type Cleanup struct {
	sessions  Sessions
	logs      Logs
	clock     *timer.Timer
	retention time.Duration
	interval  time.Duration
	logExpire bool
	log       logger.Logger
}

// NewCleanup constructs a cleanup worker.
func NewCleanup(sessions Sessions, logs Logs, clock *timer.Timer, retention, interval time.Duration, logExpire bool, log logger.Logger) *Cleanup {
	return &Cleanup{
		sessions: sessions, logs: logs, clock: clock,
		retention: retention, interval: interval, logExpire: logExpire, log: log,
	}
}

// Run ticks until ctx is cancelled.
func (c *Cleanup) Run(ctx context.Context) {
	c.runOnce(ctx)
	ticker := time.NewTicker(c.interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			c.runOnce(ctx)
		}
	}
}

// RunOnce deletes expired sessions and old logs in batches of 1000.
func (c *Cleanup) RunOnce(ctx context.Context) error {
	return c.runOnce(ctx)
}

func (c *Cleanup) runOnce(ctx context.Context) error {
	now := c.clock.Now()
	cutoff := now.Add(-c.retention)
	if c.logExpire {
		expired, err := deleteBatches(func() (int64, error) {
			return c.writeExpireLogs(ctx, now)
		})
		if err != nil {
			c.log.WithLevel(logger.Error).Err(err).Msg("session expire log failed")
			return err
		}
		c.log.WithLevel(logger.Debug).Int64("expire_logs", expired).Msg("session expire logs")
	}
	sessions, err := deleteBatches(func() (int64, error) {
		return c.sessions.DeleteExpired(ctx, cutoff, now, cleanupBatch)
	})
	if err != nil {
		c.log.WithLevel(logger.Error).Err(err).Msg("session cleanup failed")
		return err
	}
	logs, err := deleteBatches(func() (int64, error) {
		return c.logs.DeleteBefore(ctx, cutoff, cleanupBatch)
	})
	if err != nil {
		c.log.WithLevel(logger.Error).Err(err).Msg("session log cleanup failed")
		return err
	}
	c.log.WithLevel(logger.Debug).Int64("sessions", sessions).Int64("logs", logs).Msg("session cleanup")
	return nil
}

func (c *Cleanup) writeExpireLogs(ctx context.Context, now timer.Millis) (int64, error) {
	expired, err := c.sessions.ListExpiredUnlogged(ctx, now, cleanupBatch)
	if err != nil {
		return 0, err
	}
	if len(expired) == 0 {
		return 0, nil
	}
	rows := make([]model.UserSessionLog, 0, len(expired))
	for _, item := range expired {
		rows = append(rows, model.UserSessionLog{
			SessionID: item.Session.ID,
			UserID:    item.Session.UserID,
			Event:     constant.SessionLogEventExpire,
			TokenHash: helper.OptionalString(item.TokenHash),
			IP:        item.Session.IP,
			Country:   item.Session.Country,
			City:      item.Session.City,
			UserAgent: item.Session.UserAgent,
			CreatedAt: item.ExpiresAt,
		})
	}
	if _, err := c.logs.CreateMany(ctx, rows); err != nil {
		return 0, err
	}
	return int64(len(rows)), nil
}

func deleteBatches(del func() (int64, error)) (int64, error) {
	var total int64
	for {
		n, err := del()
		if err != nil {
			return total, err
		}
		total += n
		if n == 0 {
			return total, nil
		}
	}
}
