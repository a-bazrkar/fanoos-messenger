//nolint:all // test file
package dbutil

import (
	"context"
	"errors"
	"testing"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/domain"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/errs"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/errcore"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/timer"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

type pageOwner struct {
	ID     int64 `gorm:"primaryKey"`
	Active bool
}

func (pageOwner) TableName() string { return "page_owners" }

type pageItem struct {
	ID      int64        `gorm:"primaryKey"`
	TS      timer.Millis `gorm:"column:ts"`
	OwnerID int64        `gorm:"column:owner_id"`
}

func (pageItem) TableName() string { return "page_items" }

func TestListByIDPages(t *testing.T) {
	ctx := context.Background()
	db := openPageDB(t)
	q := db.Model(&pageItem{})

	first, err := ListByID[pageItem](ctx, q, "id", 2, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	assertIDs(t, first.Items, 5, 4)
	if !first.HasMore {
		t.Fatal("first page should have more")
	}

	before := int64(4)
	older, err := ListByID[pageItem](ctx, db.Model(&pageItem{}), "id", 2, &before, nil)
	if err != nil {
		t.Fatal(err)
	}
	assertIDs(t, older.Items, 3, 2)
	if !older.HasMore {
		t.Fatal("before page should have more")
	}

	after := int64(2)
	newer, err := ListByID[pageItem](ctx, db.Model(&pageItem{}), "id", 2, nil, &after)
	if err != nil {
		t.Fatal(err)
	}
	assertIDs(t, newer.Items, 4, 3)
	if !newer.HasMore {
		t.Fatal("after page should have more")
	}

	lastAfter := int64(4)
	tail, err := ListByID[pageItem](ctx, db.Model(&pageItem{}), "id", 2, nil, &lastAfter)
	if err != nil {
		t.Fatal(err)
	}
	assertIDs(t, tail.Items, 5)
	if tail.HasMore {
		t.Fatal("after last rows should not have more")
	}
}

func TestListByIDDefaultLimit(t *testing.T) {
	ctx := context.Background()
	db := openPageDB(t)

	def, err := ListByID[pageItem](ctx, db.Model(&pageItem{}), "id", 0, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(def.Items) != 5 || def.HasMore {
		t.Fatalf("default limit page = %+v", def)
	}
}

func TestListByIDClampsMax(t *testing.T) {
	ctx := context.Background()
	db := openPageDB(t)
	for i := int64(6); i <= 110; i++ {
		if err := db.Create(&pageItem{ID: i, TS: timer.Millis(i)}).Error; err != nil {
			t.Fatal(err)
		}
	}
	page, err := ListByID[pageItem](ctx, db.Model(&pageItem{}), "id", 1000, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Items) != 100 {
		t.Fatalf("clamped len = %d", len(page.Items))
	}
	if !page.HasMore {
		t.Fatal("clamped page should have more")
	}
	if page.Items[0].ID != 110 {
		t.Fatalf("newest = %d", page.Items[0].ID)
	}
}

func TestListByIDDoesNotMutateQuery(t *testing.T) {
	ctx := context.Background()
	db := openPageDB(t)
	q := db.Model(&pageItem{}).Where("ts >= ?", 0)
	before := int64(3)
	if _, err := ListByID[pageItem](ctx, q, "id", 10, &before, nil); err != nil {
		t.Fatal(err)
	}
	var n int64
	if err := q.Count(&n).Error; err != nil {
		t.Fatal(err)
	}
	if n != 5 {
		t.Fatalf("count = %d", n)
	}
}

func TestListByCursorDoesNotMutateQuery(t *testing.T) {
	ctx := context.Background()
	db := openPageDB(t)
	q := db.Model(&pageItem{}).Where("ts >= ?", 0)
	before := domain.Cursor{TS: 30, ID: 3}
	if _, err := ListByCursor[pageItem](ctx, q, "ts", "id", 10, &before, nil); err != nil {
		t.Fatal(err)
	}
	var n int64
	if err := q.Count(&n).Error; err != nil {
		t.Fatal(err)
	}
	if n != 5 {
		t.Fatalf("count = %d", n)
	}
}

func TestListByIDEmptyPage(t *testing.T) {
	ctx := context.Background()
	db := openPageDB(t)
	before := int64(1)
	page, err := ListByID[pageItem](ctx, db.Model(&pageItem{}), "id", 2, &before, nil)
	if err != nil {
		t.Fatal(err)
	}
	if page.Items == nil || len(page.Items) != 0 || page.HasMore {
		t.Fatalf("empty page = %+v", page)
	}
}

func TestListByCursorEqualTimestamps(t *testing.T) {
	ctx := context.Background()
	db := openMemDB(t)
	if err := db.AutoMigrate(&pageItem{}); err != nil {
		t.Fatal(err)
	}
	rows := []pageItem{
		{ID: 1, TS: 10},
		{ID: 2, TS: 20},
		{ID: 3, TS: 20},
		{ID: 4, TS: 30},
	}
	if err := db.Create(&rows).Error; err != nil {
		t.Fatal(err)
	}

	first, err := ListByCursor[pageItem](ctx, db.Model(&pageItem{}), "ts", "id", 2, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	assertIDs(t, first.Items, 4, 3)
	if !first.HasMore {
		t.Fatal("cursor first page should have more")
	}

	before := domain.Cursor{TS: 20, ID: 3}
	older, err := ListByCursor[pageItem](ctx, db.Model(&pageItem{}), "ts", "id", 2, &before, nil)
	if err != nil {
		t.Fatal(err)
	}
	assertIDs(t, older.Items, 2, 1)
	if older.HasMore {
		t.Fatal("cursor older page should be last")
	}

	after := domain.Cursor{TS: 20, ID: 2}
	newer, err := ListByCursor[pageItem](ctx, db.Model(&pageItem{}), "ts", "id", 2, nil, &after)
	if err != nil {
		t.Fatal(err)
	}
	assertIDs(t, newer.Items, 4, 3)
	if newer.HasMore {
		t.Fatal("cursor newer page should be last")
	}
}

func TestListByIDQualifiedColumnJoin(t *testing.T) {
	ctx := context.Background()
	db := openMemDB(t)
	if err := db.AutoMigrate(&pageOwner{}, &pageItem{}); err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&[]pageOwner{{ID: 1, Active: true}, {ID: 2, Active: false}}).Error; err != nil {
		t.Fatal(err)
	}
	rows := []pageItem{
		{ID: 1, TS: 10, OwnerID: 1},
		{ID: 2, TS: 20, OwnerID: 1},
		{ID: 3, TS: 30, OwnerID: 2},
		{ID: 4, TS: 40, OwnerID: 1},
	}
	if err := db.Create(&rows).Error; err != nil {
		t.Fatal(err)
	}

	q := db.Table("page_items").
		Select("page_items.id, page_items.ts, page_items.owner_id").
		Joins("JOIN page_owners ON page_owners.id = page_items.owner_id").
		Where("page_owners.active = ?", true)
	page, err := ListByID[pageItem](ctx, q, "page_items.id", 2, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	assertIDs(t, page.Items, 4, 2)
	if !page.HasMore {
		t.Fatal("joined page should have more")
	}
}

func TestListByIDClassifiesDriverError(t *testing.T) {
	ctx := context.Background()
	db := openMemDB(t)
	_, err := ListByID[pageItem](ctx, db.Model(&pageItem{}), "id", 2, nil, nil)
	if err == nil {
		t.Fatal("missing table should fail")
	}
	if !errors.Is(err, errcore.New(ctx, errs.DatabaseQueryFailedKey)) && !errors.Is(err, errcore.New(ctx, errs.InternalUnexpectedErrorKey)) {
		t.Fatalf("classified = %v", err)
	}
}

func openMemDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	sqlDB.SetMaxOpenConns(1)
	return db
}

func openPageDB(t *testing.T) *gorm.DB {
	t.Helper()
	db := openMemDB(t)
	if err := db.AutoMigrate(&pageItem{}); err != nil {
		t.Fatal(err)
	}
	rows := []pageItem{
		{ID: 1, TS: 10},
		{ID: 2, TS: 20},
		{ID: 3, TS: 30},
		{ID: 4, TS: 40},
		{ID: 5, TS: 50},
	}
	if err := db.Create(&rows).Error; err != nil {
		t.Fatal(err)
	}
	return db
}

func assertIDs(t *testing.T, items []pageItem, want ...int64) {
	t.Helper()
	if len(items) != len(want) {
		t.Fatalf("len = %d want %d items=%v", len(items), len(want), items)
	}
	for i, id := range want {
		if items[i].ID != id {
			t.Fatalf("items[%d].ID = %d want %d", i, items[i].ID, id)
		}
	}
}
