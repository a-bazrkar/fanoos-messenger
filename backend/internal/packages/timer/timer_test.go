package timer

import (
	"math"
	"testing"
	"time"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

func TestNowIsUTCMillis(t *testing.T) {
	before := time.Now().UnixMilli()
	got := New().Now()
	after := time.Now().UnixMilli()
	if got < Millis(before) || got > Millis(after) {
		t.Fatalf("Now() = %d, want %d..%d", got, before, after)
	}
}

func TestMillisAdd(t *testing.T) {
	base := Millis(1_700_000_000_000)
	tests := []struct {
		name string
		m    Millis
		d    time.Duration
		want Millis
	}{
		{name: "normal positive", m: base, d: 1500 * time.Millisecond, want: base + 1500},
		{name: "truncates sub-ms", m: base, d: 1500*time.Millisecond + 400*time.Microsecond, want: base + 1500},
		{name: "negative duration", m: base, d: -2500 * time.Millisecond, want: base - 2500},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.m.Add(tt.d); got != tt.want {
				t.Fatalf("Add = %d, want %d", got, tt.want)
			}
		})
	}
}

func TestMillisSub(t *testing.T) {
	base := Millis(1_700_000_000_000)
	tests := []struct {
		name string
		m, o Millis
		want time.Duration
	}{
		{name: "normal", m: base + 1500, o: base, want: 1500 * time.Millisecond},
		{name: "max minus min", m: math.MaxInt64, o: math.MinInt64, want: time.Duration(math.MaxInt64)},
		{name: "min minus max", m: math.MinInt64, o: math.MaxInt64, want: time.Duration(math.MinInt64)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.m.Sub(tt.o); got != tt.want {
				t.Fatalf("Sub = %d, want %d", got, tt.want)
			}
		})
	}
}

func TestFromTime(t *testing.T) {
	clock := New()
	tests := []struct {
		name string
		t    time.Time
		want Millis
	}{
		{
			name: "truncates sub-ms",
			t:    time.Unix(1_700_000_000, 123_456_789),
			want: Millis(1_700_000_000_123),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := clock.FromTime(tt.t); got != tt.want {
				t.Fatalf("FromTime = %d, want %d", got, tt.want)
			}
			if got := clock.FromTime(tt.t); got != Millis(tt.t.UnixMilli()) {
				t.Fatalf("FromTime = %d, UnixMilli = %d", got, tt.t.UnixMilli())
			}
		})
	}
}

type millisRow struct {
	ID        int    `gorm:"primaryKey"`
	CreatedAt Millis `gorm:"autoCreateTime:false"`
	DeletedAt *Millis
}

func TestGORMSaveAndLoadMillis(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&millisRow{}); err != nil {
		t.Fatal(err)
	}

	created := Millis(1_700_000_000_000)
	deleted := Millis(1_700_000_000_500)
	row := millisRow{ID: 1, CreatedAt: created, DeletedAt: &deleted}
	if err := db.Create(&row).Error; err != nil {
		t.Fatal(err)
	}

	var loaded millisRow
	if err := db.First(&loaded, 1).Error; err != nil {
		t.Fatal(err)
	}
	if loaded.CreatedAt != created {
		t.Fatalf("CreatedAt = %d, want %d", loaded.CreatedAt, created)
	}
	if loaded.DeletedAt == nil || *loaded.DeletedAt != deleted {
		t.Fatalf("DeletedAt = %v, want %d", loaded.DeletedAt, deleted)
	}

	nullRow := millisRow{ID: 2, CreatedAt: created, DeletedAt: nil}
	if err := db.Create(&nullRow).Error; err != nil {
		t.Fatal(err)
	}
	var loadedNull millisRow
	if err := db.First(&loadedNull, 2).Error; err != nil {
		t.Fatal(err)
	}
	if loadedNull.CreatedAt != created {
		t.Fatalf("CreatedAt = %d, want %d", loadedNull.CreatedAt, created)
	}
	if loadedNull.DeletedAt != nil {
		t.Fatalf("DeletedAt = %v, want nil", loadedNull.DeletedAt)
	}
}
