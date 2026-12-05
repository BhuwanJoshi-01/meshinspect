package auth

import (
	"strings"
	"testing"
)

func TestHashAndVerifyPassword(t *testing.T) {
	hash, err := HashPassword("correct horse battery staple")
	if err != nil {
		t.Fatalf("hash: %v", err)
	}
	if !strings.HasPrefix(hash, "$argon2id$") {
		t.Fatalf("hash format = %q", hash)
	}
	if !VerifyPassword(hash, "correct horse battery staple") {
		t.Fatal("verify accepted wrong password")
	}
	if VerifyPassword(hash, "wrong password") {
		t.Fatal("verify accepted wrong password")
	}
}

func TestVerifyRejectsMalformedHash(t *testing.T) {
	for _, bad := range []string{"", "not-a-hash", "$argon2i$v=19$m=1,t=1,p=1$$"} {
		if VerifyPassword(bad, "anything") {
			t.Fatalf("verify accepted malformed hash %q", bad)
		}
	}
}

func TestTokenRoundTrip(t *testing.T) {
	secret := []byte("unit-test-secret")
	token, err := IssueToken(secret, "user-1", "dev@meshinspect.test")
	if err != nil {
		t.Fatalf("issue: %v", err)
	}
	userID, err := ParseToken(secret, token)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if userID != "user-1" {
		t.Fatalf("user id = %q, want user-1", userID)
	}
}

func TestTokenRejectsWrongSecret(t *testing.T) {
	token, err := IssueToken([]byte("secret-a"), "user-1", "dev@meshinspect.test")
	if err != nil {
		t.Fatalf("issue: %v", err)
	}
	if _, err := ParseToken([]byte("secret-b"), token); err == nil {
		t.Fatal("parse accepted a token signed with another secret")
	}
}

func TestTokenRejectsGarbage(t *testing.T) {
	if _, err := ParseToken([]byte("secret"), "not.a.jwt.at.all"); err == nil {
		t.Fatal("parse accepted a malformed token")
	}
	if _, err := ParseToken([]byte("secret"), "a.b"); err == nil {
		t.Fatal("parse accepted a two-part token")
	}
}
