package auth

import (
	"bytes"
	"strings"
	"testing"
)

func TestHashPassword(t *testing.T) {
	if _, err := HashPassword("short"); err != ErrPasswordTooShort {
		t.Errorf("short password: err = %v", err)
	}
	if _, err := HashPassword(strings.Repeat("a", 73)); err != ErrPasswordTooLong {
		t.Errorf("73-byte password: err = %v", err)
	}
	hash, err := HashPassword("correct horse battery")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(hash, "correct horse") || !strings.HasPrefix(hash, "$2") {
		t.Fatalf("hash = %q, want a bcrypt hash", hash)
	}
	if !CheckPassword(hash, "correct horse battery") || CheckPassword(hash, "wrong") {
		t.Error("CheckPassword gave the wrong answer")
	}
}

func TestTokens(t *testing.T) {
	a, b := newToken(), newToken()
	if a == b || len(a) != 43 { // 32 bytes, base64url without padding
		t.Fatalf("tokens %q, %q", a, b)
	}
	if bytes.Equal(hashToken(a), hashToken(b)) || len(hashToken(a)) != 32 {
		t.Fatal("token hashes should be distinct 32-byte SHA-256 sums")
	}
	if !bytes.Equal(hashToken(a), hashToken(a)) {
		t.Fatal("hashToken should be deterministic")
	}
}

func TestNormalizeEmail(t *testing.T) {
	if got := NormalizeEmail("  Jane@Example.COM "); got != "jane@example.com" {
		t.Errorf("NormalizeEmail = %q", got)
	}
}
