package cache

import (
	"testing"
	"time"
)

func TestConfigValidateRejectsZeroMaxSize(t *testing.T) {
	err := Config{MaxSize: 0, TTL: time.Minute}.Validate()
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestConfigValidateRejectsNegativeTTL(t *testing.T) {
	err := Config{MaxSize: 1, TTL: -time.Second}.Validate()
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestConfigValidateOK(t *testing.T) {
	if err := (Config{MaxSize: 1, TTL: 0}).Validate(); err != nil {
		t.Fatal(err)
	}
}
