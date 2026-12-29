package worker

import (
	"context"
	"time"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/logger"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/timer"
)

const cleanupBatch = 1000

// Sessions deletes expired or revoked sessions older than the retention cutoff.
type Sessions interface {
	DeleteExpired(ctx context.Context, cutoff, now timer.Millis, limit int) (int64, error)
}

// Logs deletes session logs older than the retention cutoff.
type Logs interface {
	DeleteBefore(ctx context.Context, cutoff timer.Millis, limit int) (int64, error)
}

// Cleanup removes old sessions and session logs on a ticker.
type Cleanup struct {
	sessions  Sessions
	logs      Logs
	clock     *timer.Timer
	retention time.Duration
	interval  time.Duration
	log       logger.Logger
}

// NewCleanup constructs a cleanup worker.
func NewCleanup(sessions Sessions, logs Logs, clock *timer.Timer, retention, interval time.Duration, log logger.Logger) *Cleanup {
	return &Cleanup{
		sessions: sessions, logs: logs, clock: clock,
		retention: retention, interval: interval, log: log,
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
