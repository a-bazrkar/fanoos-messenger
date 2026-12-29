package config

import (
	"strings"
	"testing"
	"time"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/token"
)

func TestPolicyLogRetentionMustCoverAccessTTL(t *testing.T) {
	tokenCfg := token.Config{
		AccessTTL:         15 * time.Minute,
		RefreshTTL:        time.Hour,
		RefreshReuseGrace: 10 * time.Second,
	}

	if err := (PolicyConfig{LogRetention: 10 * time.Minute, ReuseDetection: false}).validate(tokenCfg); err == nil {
		t.Fatal("expected error when SESSION_LOG_RETENTION < TOKEN_ACCESS_TTL")
	} else if !strings.Contains(err.Error(), "TOKEN_ACCESS_TTL") {
		t.Fatalf("error = %v", err)
	}

	if err := (PolicyConfig{LogRetention: 15 * time.Minute, ReuseDetection: false}).validate(tokenCfg); err != nil {
		t.Fatalf("equal access TTL: %v", err)
	}
}
