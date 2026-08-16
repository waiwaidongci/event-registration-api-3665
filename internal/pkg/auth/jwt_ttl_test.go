package auth

import (
	"testing"
	"time"
)

func TestGenerateTokenRejectsNonPositiveTTL(t *testing.T) {
	if _, err := GenerateToken(1, "alice", "user", "secret", 0); err == nil {
		t.Fatal("expected error for non-positive ttl")
	}
	if _, err := GenerateToken(1, "alice", "user", "secret", -time.Hour); err == nil {
		t.Fatal("expected error for negative ttl")
	}
}
