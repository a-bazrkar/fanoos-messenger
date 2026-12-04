package database

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/a-bazrkar/love-backend-go/internal/packages/metrics"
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
// It uses the same pool as Repo.
type Transactor struct {
	base *gorm.DB
}

// New opens one pool and returns two handles over it.
// ctx cancels the startup ping. A cancelled ctx abandons the pool.
// The sqlite open call itself cannot be interrupted.
func New(ctx context.Context, cfg Config) (*DB, *Transactor, error) {

	// check if context is cancelled
	if err := ctx.Err(); err != nil {
		return nil, nil, err
	}

	// ensure directory exists
	if err := ensureDir(cfg.Path); err != nil {
		return nil, nil, err
	}

	// open database
	gormDB, err := gorm.Open(sqlite.Open(buildDSN(cfg)), &gorm.Config{
		SkipDefaultTransaction: true,
	})
	if err != nil {
		return nil, nil, fmt.Errorf("database: open: %w", err)
	}

	// get sql database
	sqlDB, err := gormDB.DB()
	if err != nil {
		return nil, nil, fmt.Errorf("database: pool: %w", err)
	}

	// set max open and idle connections
	sqlDB.SetMaxOpenConns(cfg.MaxOpenConns)
	sqlDB.SetMaxIdleConns(cfg.MaxIdleConns)

	// ping database
	if err := sqlDB.PingContext(ctx); err != nil {
		_ = sqlDB.Close()
		return nil, nil, fmt.Errorf("database: ping: %w", err)
	}

	// return database and transactor
	return &DB{base: gormDB}, &Transactor{base: gormDB}, nil
}

// EnableMetrics records query counts and durations for this pool.
// Call it only when metrics are enabled.
func (r *DB) EnableMetrics() {
	if r == nil {
		return
	}
	metrics.Instrument(r.base)
}

// Close closes the shared pool.
func (r *DB) Close() error {
	sqlDB, err := r.base.DB()
	if err != nil {
		return err
	}
	return sqlDB.Close()
}

// GORM returns the transaction stored in ctx, or the plain pool when there is none.
func (r *DB) GORM(ctx context.Context) *gorm.DB {
	if tx, ok := txFromContext(ctx); ok {
		return tx.WithContext(ctx)
	}
	return r.base.WithContext(ctx)
}

// Run starts a transaction and passes a context that Repo.GORM will see.
// A Run inside a Run uses a savepoint. The transaction rolls back when fn returns an error.
func (t *Transactor) Run(ctx context.Context, fn func(ctx context.Context) error) error {
	db := t.base
	if tx, ok := txFromContext(ctx); ok {
		db = tx
	}
	return db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		return fn(withTx(ctx, tx))
	})
}

func withTx(ctx context.Context, tx *gorm.DB) context.Context {
	return context.WithValue(ctx, txKey{}, tx)
}

func txFromContext(ctx context.Context) (*gorm.DB, bool) {
	tx, ok := ctx.Value(txKey{}).(*gorm.DB)
	return tx, ok && tx != nil
}

func ensureDir(path string) error {
	if path == "" || path == ":memory:" {
		return nil
	}
	dir := filepath.Dir(path)
	if dir == "." || dir == "" {
		return nil
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("database: create directory: %w", err)
	}
	return nil
}

func buildDSN(cfg Config) string {
	pragmas := fmt.Sprintf(
		"_pragma=foreign_keys(1)&_pragma=busy_timeout(%d)&_pragma=journal_mode(WAL)", cfg.BusyTimeout.Milliseconds(),
	)

	if cfg.Path == ":memory:" {
		return "file::memory:?cache=shared&" + pragmas
	}
	return "file:" + cfg.Path + "?" + pragmas
}
