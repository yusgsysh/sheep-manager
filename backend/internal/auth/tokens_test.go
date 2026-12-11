package auth

import (
	"testing"
	"time"
)

func TestPasswordHashing(t *testing.T) {
	hash, err := HashPassword("correct horse battery")
	if err != nil {
		t.Fatal(err)
	}
	if hash == "correct horse battery" {
		t.Fatal("password was not hashed")
	}
	if !CheckPassword(hash, "correct horse battery") {
		t.Fatal("valid password rejected")
	}
	if CheckPassword(hash, "wrong password") {
		t.Fatal("wrong password accepted")
	}
	if _, err := HashPassword("short"); err == nil {
		t.Fatal("short password should be rejected")
	}
}

func TestRefreshTokenRoundTrip(t *testing.T) {
	sessionID := "6f0f0f4e-1a8f-4a30-8a3b-3f0a6f0a9b11"
	raw, hash, err := NewRefreshToken(sessionID)
	if err != nil {
		t.Fatal(err)
	}
	if hash != HashRefreshToken(raw) {
		t.Fatal("stored hash does not match token")
	}
	parsed, ok := ParseRefreshToken(raw)
	if !ok || parsed != sessionID {
		t.Fatalf("ParseRefreshToken = %q, %v", parsed, ok)
	}
	if _, ok := ParseRefreshToken("not-a-token"); ok {
		t.Fatal("garbage refresh token accepted")
	}
}

func TestAccessTokenRoundTrip(t *testing.T) {
	secret := "0123456789abcdef0123456789abcdef"
	now := time.Now()
	token, err := IssueAccessToken(secret, "admin-id", "session-id", 15*time.Minute, now)
	if err != nil {
		t.Fatal(err)
	}
	claims, err := ParseAccessToken(secret, token)
	if err != nil {
		t.Fatal(err)
	}
	if claims.Subject != "admin-id" || claims.SessionID != "session-id" {
		t.Fatalf("claims = %+v", claims)
	}
	if _, err := ParseAccessToken("different-secret-different-secret", token); err == nil {
		t.Fatal("token validated with the wrong secret")
	}
}
