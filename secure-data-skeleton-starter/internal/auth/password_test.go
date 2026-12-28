package auth

import (
	"strings"
	"testing"
)

func TestHashAndCheckPassword(t *testing.T) {
	const pw = "S3cret!pass-word"
	hash, err := HashPassword(pw)
	if err != nil {
		t.Fatalf("HashPassword returned an error: %v", err)
	}
	if hash == "" || hash == pw || strings.Contains(hash, pw) {
		t.Fatalf("the stored value must be a hash, not the password: %q", hash)
	}
	if !CheckPassword(pw, hash) {
		t.Error("the right password must be accepted")
	}
	if CheckPassword("another-password", hash) {
		t.Error("a wrong password must be rejected")
	}
	if CheckPassword(pw, "not-a-valid-hash") {
		t.Error("a malformed hash must be rejected, not crash")
	}
}

func TestSamePasswordGivesDifferentHashes(t *testing.T) {
	a, err1 := HashPassword("same-password-1")
	b, err2 := HashPassword("same-password-1")
	if err1 != nil || err2 != nil {
		t.Fatalf("HashPassword failed: %v %v", err1, err2)
	}
	if a == b {
		t.Error("two hashes of the same password must differ (use a random salt)")
	}
}
