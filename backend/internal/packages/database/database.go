package database

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/logger"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/metrics"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

type txKey struct{}

// DB is the handle repositories use. Writes are autocommit unless the
// context came from Transactor.Run. Close shuts down the shared pool.
type DB struct {
	base *gorm.DB
}

// Transactor is the handle services use to start a transaction.
// It uses the same pool as DB.
type Transactor struct {
	base *gorm.DB
}

// New opens one pool and returns two handles over it.
// ctx cancels the startup ping.
// The sqlite open call itself cannot be interrupted.
func New(ctx context.Context, cfg Config, log logger.Logger) (*DB, *Transactor, error) {
	if cfg.Path == "" {
		return nil, nil, errors.New("database: Path is required")
	}
	if cfg.Path == MemoryPath && cfg.MaxIdleConns < 1 {
		return nil, nil, errors.New("database: MaxIdleConns must be at least 1 for MemoryPath")
	}
	if cfg.SlowThreshold <= 0 {
		return nil, nil, errors.New("database: SlowThreshold must be positive")
	}
	if cfg.Path != MemoryPath {
		if err := os.MkdirAll(filepath.Dir(cfg.Path), DirMode); err != nil {
			return nil, nil, fmt.Errorf("database: create directory: %w", err)
		}
	}
	if log == nil {
		log = logger.Nop()
	}

	gormLogger, err := newGormLogger(cfg, log)
	if err != nil {
		return nil, nil, err
	}

	// Open GORM over the shared SQLite pool.
	gormDB, err := gorm.Open(sqlite.Open(buildDSN(cfg)), &gorm.Config{
		SkipDefaultTransaction: true,
		DisableAutomaticPing:   true,
		Logger:                 gormLogger,
	})
	if err != nil {
		return nil, nil, fmt.Errorf("database: open: %w", err)
	}

	sqlDB, err := gormDB.DB()
	if err != nil {
		return nil, nil, fmt.Errorf("database: pool: %w", err)
	}
	sqlDB.SetMaxOpenConns(cfg.MaxOpenConns)
	sqlDB.SetMaxIdleConns(cfg.MaxIdleConns)

	// Fail closed if the pool cannot answer a ping.
	if err := sqlDB.PingContext(ctx); err != nil {
		_ = sqlDB.Close()
		return nil, nil, fmt.Errorf("database: ping: %w", err)
	}

	return &DB{base: gormDB}, &Transactor{base: gormDB}, nil
}

// EnableMetrics records query counts and durations for this pool.
// Call it only when metrics are enabled.
func (db *DB) EnableMetrics() {
	metrics.Instrument(db.base)
}

// Close closes the shared pool.
func (db *DB) Close() error {
	sqlDB, err := db.base.DB()
	if err != nil {
		return err
	}
	return sqlDB.Close()
}

// GORM returns the transaction stored in ctx, or the plain pool when there is none.
func (db *DB) GORM(ctx context.Context) *gorm.DB {
	if tx, ok := txFromContext(ctx); ok {
		return tx.WithContext(ctx)
	}
	return db.base.WithContext(ctx)
}

// Run starts a transaction and passes a context that DB.GORM will see.
// A Run inside a Run uses a savepoint. The transaction rolls back when fn returns an error.
func (t *Transactor) Run(ctx context.Context, fn func(ctx context.Context) error) error {
	gormDB := t.base
	if tx, ok := txFromContext(ctx); ok {
		gormDB = tx
	}
	return gormDB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		return fn(context.WithValue(ctx, txKey{}, tx))
	})
}

func txFromContext(ctx context.Context) (*gorm.DB, bool) {
	tx, ok := ctx.Value(txKey{}).(*gorm.DB)
	return tx, ok
}

func buildDSN(cfg Config) string {
	pragmas := fmt.Sprintf(
		"_pragma=foreign_keys(1)&_pragma=busy_timeout(%d)&_pragma=journal_mode(WAL)&_txlock=immediate", cfg.BusyTimeout.Milliseconds(),
	)

	if cfg.Path == MemoryPath {
		return "file::memory:?cache=shared&" + pragmas
	}
	return "file:" + cfg.Path + "?" + pragmas
}
