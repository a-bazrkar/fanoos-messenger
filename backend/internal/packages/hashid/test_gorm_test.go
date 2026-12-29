package hashid

import (
	"testing"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/timer"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

type storedRow struct {
	ID        testID       `gorm:"primaryKey"`
	CreatedAt timer.Millis `gorm:"autoCreateTime:false"`
	UpdatedAt timer.Millis `gorm:"autoUpdateTime:false"`
}

func TestGORMSaveAndLoad(t *testing.T) {
	db := openRowDB(t)
	created := timer.Millis(1_700_000_000_000)
	updated := timer.Millis(1_700_000_000_500)
	row := storedRow{ID: 42, CreatedAt: created, UpdatedAt: updated}
	if err := db.Create(&row).Error; err != nil {
		t.Fatal(err)
	}

	var loaded storedRow
	if err := db.First(&loaded, "id = ?", testID(42)).Error; err != nil {
		t.Fatal(err)
	}
	if loaded.ID != 42 || loaded.CreatedAt != created || loaded.UpdatedAt != updated {
		t.Fatalf("loaded = %+v", loaded)
	}

	exact := timer.Millis(1_700_000_111_111)
	loaded.UpdatedAt = exact
	if err := db.Save(&loaded).Error; err != nil {
		t.Fatal(err)
	}
	var afterSave storedRow
	if err := db.First(&afterSave, "id = ?", testID(42)).Error; err != nil {
		t.Fatal(err)
	}
	if afterSave.UpdatedAt != exact || afterSave.CreatedAt != created {
		t.Fatalf("after save = %+v", afterSave)
	}

	replaced := timer.Millis(1_700_000_222_222)
	if err := db.Model(&storedRow{}).Where("id = ?", testID(42)).Updates(map[string]any{
		"updated_at": replaced,
	}).Error; err != nil {
		t.Fatal(err)
	}
	var afterUpdate storedRow
	if err := db.First(&afterUpdate, "id = ?", testID(42)).Error; err != nil {
		t.Fatal(err)
	}
	if afterUpdate.UpdatedAt != replaced {
		t.Fatalf("after update = %+v", afterUpdate)
	}
}

func openRowDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&storedRow{}); err != nil {
		t.Fatal(err)
	}
	return db
}
