//nolint:all // test file
package database

import (
	"context"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"testing/fstest"
	"time"
)

func testConfig(path string) Config {
	return Config{
		Path:          path,
		MaxOpenConns:  1,
		MaxIdleConns:  1,
		BusyTimeout:   time.Second,
		SlowThreshold: 200 * time.Millisecond,
		LogLevel:      LogWarn,
	}
}

func tempDBPath(t *testing.T) string {
	t.Helper()
	return filepath.Join(t.TempDir(), "test.db")
}

func TestBuildDSN(t *testing.T) {
	dsn := buildDSN(testConfig(MemoryPath))
	for _, want := range []string{
		"file::memory:?cache=shared&",
		"_pragma=foreign_keys(1)",
		"_pragma=busy_timeout(1000)",
		"_pragma=journal_mode(WAL)",
		"_txlock=immediate",
	} {
		if !strings.Contains(dsn, want) {
			t.Fatalf("dsn missing %q: %s", want, dsn)
		}
	}

	fileDSN := buildDSN(testConfig("/tmp/love.db"))
	if !strings.HasPrefix(fileDSN, "file:/tmp/love.db?") {
		t.Fatalf("file dsn = %s", fileDSN)
	}
	if !strings.Contains(fileDSN, "_txlock=immediate") {
		t.Fatalf("file dsn missing _txlock: %s", fileDSN)
	}
}

func TestNewAndNestedTransactor(t *testing.T) {
	ctx := context.Background()
	db, tx, err := New(ctx, testConfig(tempDBPath(t)), nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })

	if err := db.GORM(ctx).Exec(`CREATE TABLE items (id INTEGER PRIMARY KEY, name TEXT)`).Error; err != nil {
		t.Fatal(err)
	}

	err = tx.Run(ctx, func(ctx context.Context) error {
		if err := db.GORM(ctx).Exec(`INSERT INTO items(name) VALUES (?)`, "outer").Error; err != nil {
			return err
		}
		return tx.Run(ctx, func(ctx context.Context) error {
			return db.GORM(ctx).Exec(`INSERT INTO items(name) VALUES (?)`, "inner").Error
		})
	})
	if err != nil {
		t.Fatal(err)
	}

	var count int64
	if err := db.GORM(ctx).Raw(`SELECT COUNT(*) FROM items`).Scan(&count).Error; err != nil {
		t.Fatal(err)
	}
	if count != 2 {
		t.Fatalf("count = %d", count)
	}

	err = tx.Run(ctx, func(ctx context.Context) error {
		if err := db.GORM(ctx).Exec(`INSERT INTO items(name) VALUES (?)`, "rollback").Error; err != nil {
			return err
		}
		return context.Canceled
	})
	if err == nil {
		t.Fatal("expected rollback error")
	}
	if err := db.GORM(ctx).Raw(`SELECT COUNT(*) FROM items`).Scan(&count).Error; err != nil {
		t.Fatal(err)
	}
	if count != 2 {
		t.Fatalf("rolled back count = %d", count)
	}
}

func TestImmediateTxLockSerializesReadThenWrite(t *testing.T) {
	ctx := context.Background()
	cfg := testConfig(tempDBPath(t))
	cfg.MaxOpenConns = 8
	cfg.MaxIdleConns = 8
	cfg.BusyTimeout = 5 * time.Second
	db, tx, err := New(ctx, cfg, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })

	if err := db.GORM(ctx).Exec(`CREATE TABLE counters (id INTEGER PRIMARY KEY, n INTEGER NOT NULL)`).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.GORM(ctx).Exec(`INSERT INTO counters(id, n) VALUES (1, 0)`).Error; err != nil {
		t.Fatal(err)
	}

	const workers = 32
	var (
		wg      sync.WaitGroup
		failN   atomic.Int64
		lastErr atomic.Value
	)
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			err := tx.Run(ctx, func(ctx context.Context) error {
				var n int64
				if err := db.GORM(ctx).Raw(`SELECT n FROM counters WHERE id = 1`).Scan(&n).Error; err != nil {
					return err
				}
				return db.GORM(ctx).Exec(`UPDATE counters SET n = ? WHERE id = 1`, n+1).Error
			})
			if err != nil {
				failN.Add(1)
				lastErr.Store(err.Error())
			}
		}()
	}
	wg.Wait()
	if n := failN.Load(); n != 0 {
		t.Fatalf("%d workers failed; last error: %v", n, lastErr.Load())
	}

	var n int64
	if err := db.GORM(ctx).Raw(`SELECT n FROM counters WHERE id = 1`).Scan(&n).Error; err != nil {
		t.Fatal(err)
	}
	if n != workers {
		t.Fatalf("n = %d want %d", n, workers)
	}
}

func TestNewMigratorFSFailsClosed(t *testing.T) {
	if _, err := NewMigratorFS(nil, fstest.MapFS{}); err == nil {
		t.Fatal("nil db was accepted")
	}
	if _, err := NewMigratorFS(&DB{}, fstest.MapFS{}); err == nil {
		t.Fatal("empty db was accepted")
	}
}

func TestSlowThresholdRequired(t *testing.T) {
	for _, d := range []time.Duration{0, -time.Millisecond} {
		cfg := testConfig(MemoryPath)
		cfg.SlowThreshold = d
		_, _, err := New(context.Background(), cfg, nil)
		if err == nil || !strings.Contains(err.Error(), "SlowThreshold must be positive") {
			t.Fatalf("%s: %v", d, err)
		}
	}
}

func TestNewRequiresPath(t *testing.T) {
	if _, _, err := New(context.Background(), testConfig(""), nil); err == nil || !strings.Contains(err.Error(), "Path is required") {
		t.Fatalf("empty path = %v", err)
	}
}

func TestMemoryPathRequiresIdleConn(t *testing.T) {
	cfg := testConfig(MemoryPath)
	cfg.MaxIdleConns = 0
	if _, _, err := New(context.Background(), cfg, nil); err == nil || !strings.Contains(err.Error(), "MaxIdleConns") {
		t.Fatalf("memory idle = %v", err)
	}
}

func TestCancelledContextRejected(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, _, err := New(ctx, testConfig(tempDBPath(t)), nil); err == nil {
		t.Fatal("cancelled context was accepted")
	}
}
