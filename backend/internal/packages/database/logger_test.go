package database

import (
	"strings"
	"testing"

	gormlogger "gorm.io/gorm/logger"
)

func TestLogLevelGorm(t *testing.T) {
	tests := []struct {
		level LogLevel
		want  gormlogger.LogLevel
	}{
		{LogSilent, gormlogger.Silent},
		{LogError, gormlogger.Error},
		{LogWarn, gormlogger.Warn},
		{LogInfo, gormlogger.Info},
	}
	for _, tt := range tests {
		got, err := tt.level.gorm()
		if err != nil {
			t.Fatalf("%q: %v", tt.level, err)
		}
		if got != tt.want {
			t.Fatalf("%q = %v, want %v", tt.level, got, tt.want)
		}
	}
}

func TestLogLevelGormRejects(t *testing.T) {
	for _, level := range []LogLevel{"", "debug", "VERBOSE"} {
		_, err := level.gorm()
		if err == nil {
			t.Fatalf("%q accepted", level)
		}
		if !strings.Contains(err.Error(), `database: invalid log level`) {
			t.Fatalf("%q error = %v", level, err)
		}
	}
}

func TestResolveLogLevelDebugForcesInfo(t *testing.T) {
	got, err := resolveLogLevel(Config{LogLevel: LogSilent, Debug: true})
	if err != nil {
		t.Fatal(err)
	}
	if got != gormlogger.Info {
		t.Fatalf("got %v, want Info", got)
	}

	got, err = resolveLogLevel(Config{LogLevel: LogWarn, Debug: false})
	if err != nil {
		t.Fatal(err)
	}
	if got != gormlogger.Warn {
		t.Fatalf("got %v, want Warn", got)
	}
}
