//nolint:all // test file
package database

import (
	"context"
	"strings"
	"testing"
	"testing/fstest"
	"time"
)

func testConfig(path string) Config {
	return Config{
		Path:         path,
		MaxOpenConns: 1,
		MaxIdleConns: 1,
		BusyTimeout:  time.Second,
	}
}

func TestBuildDSN(t *testing.T) {
	dsn := buildDSN(testConfig(":memory:"))
	for _, want := range []string{
		"file::memory:?cache=shared&",
		"_pragma=foreign_keys(1)",
		"_pragma=busy_timeout(1000)",
		"_pragma=journal_mode(WAL)",
	} {
		if !strings.Contains(dsn, want) {
			t.Fatalf("dsn missing %q: %s", want, dsn)
		}
	}

	fileDSN := buildDSN(testConfig("/tmp/love.db"))
	if !strings.HasPrefix(fileDSN, "file:/tmp/love.db?") {
		t.Fatalf("file dsn = %s", fileDSN)
	}
}

func TestNewAndNestedTransactor(t *testing.T) {
	ctx := context.Background()
	db, tx, err := New(ctx, testConfig(":memory:"))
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

func TestNewMigratorFSFailsClosed(t *testing.T) {
	if _, err := NewMigratorFS(nil, fstest.MapFS{}); err == nil {
		t.Fatal("nil db was accepted")
	}
	if _, err := NewMigratorFS(&DB{}, fstest.MapFS{}); err == nil {
		t.Fatal("empty db was accepted")
	}
}

func TestCancelledContextRejected(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, _, err := New(ctx, testConfig(":memory:")); err == nil {
		t.Fatal("cancelled context was accepted")
	}
}
