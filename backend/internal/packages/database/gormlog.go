package database

import (
	"context"
	"errors"
	"fmt"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/errcore"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/logger"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
)

// gormLog sends GORM's output to the application logger.
type gormLog struct {
	log   logger.Logger
	level gormlogger.LogLevel
	slow  time.Duration
}

func (g gormLog) LogMode(level gormlogger.LogLevel) gormlogger.Interface {
	g.level = level
	return g
}

func (g gormLog) Info(ctx context.Context, msg string, args ...any) {
	if g.level >= gormlogger.Info {
		g.event(ctx, logger.Info).Msg(fmt.Sprintf(msg, args...))
	}
}

func (g gormLog) Warn(ctx context.Context, msg string, args ...any) {
	if g.level >= gormlogger.Warn {
		g.event(ctx, logger.Warn).Msg(fmt.Sprintf(msg, args...))
	}
}

func (g gormLog) Error(ctx context.Context, msg string, args ...any) {
	if g.level >= gormlogger.Error {
		g.event(ctx, logger.Error).Msg(fmt.Sprintf(msg, args...))
	}
}

// Trace runs after every query.
func (g gormLog) Trace(ctx context.Context, begin time.Time, fc func() (string, int64), err error) {
	elapsed := time.Since(begin)
	failed := err != nil && !errors.Is(err, gorm.ErrRecordNotFound)

	var level logger.Level
	var msg string
	switch {
	case failed && g.level >= gormlogger.Error:
		level, msg = logger.Error, "query failed"
	case elapsed > g.slow && g.level >= gormlogger.Warn:
		level, msg = logger.Warn, "slow query"
	case g.level >= gormlogger.Info:
		level, msg = logger.Info, "query"
	default:
		return
	}

	sql, rows := fc()
	event := g.event(ctx, level).
		Str("sql", sql).
		Str("source", source()).
		Int64("rows", rows).
		Int64("latency_ms", elapsed.Milliseconds())
	if failed {
		event = event.Err(err)
	}
	event.Msg(msg)
}

// ParamsFilter keeps query values out of the logs.
func (g gormLog) ParamsFilter(_ context.Context, sql string, _ ...any) (string, []any) {
	return sql, nil
}

// source is the first caller outside GORM and this file.
func source() string {
	pcs := make([]uintptr, 16)
	frames := runtime.CallersFrames(pcs[:runtime.Callers(2, pcs)])
	for {
		f, more := frames.Next()
		if !strings.Contains(f.File, "gorm.io/") && !strings.HasSuffix(f.File, "database/gormlog.go") {
			return f.File + ":" + strconv.Itoa(f.Line)
		}
		if !more {
			return ""
		}
	}
}

func (g gormLog) event(ctx context.Context, level logger.Level) logger.Event {
	event := g.log.WithLevel(level)
	if id, ok := errcore.RequestID(ctx); ok {
		event = event.Str("request_id", id)
	}
	return event
}
