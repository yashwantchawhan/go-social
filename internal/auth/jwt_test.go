package auth

import (
	"strings"
	"testing"
	"time"
)

func TestJWTAuthenticator(t *testing.T) {
	a, err := NewJWTAuthenticator(strings.Repeat("a", 32))
	if err != nil {
		t.Fatal(err)
	}

	t.Run("valid token", func(t *testing.T) {
		token, err := a.GenerateToken(42)
		if err != nil {
			t.Fatal(err)
		}

		userID, err := a.ValidateToken(token)
		if err != nil {
			t.Fatal(err)
		}

		if userID != 42 {
			t.Fatalf("expected user ID 42, got %d", userID)
		}
	})

	t.Run("invalid token", func(t *testing.T) {
		_, err := a.ValidateToken("invalid-token")

		if err == nil {
			t.Fatal("expected validation error")
		}
	})

	t.Run("wrong signing key", func(t *testing.T) {
		other, err := NewJWTAuthenticator(strings.Repeat("b", 32))
		if err != nil {
			t.Fatal(err)
		}

		token, err := other.GenerateToken(42)
		if err != nil {
			t.Fatal(err)
		}

		if _, err := a.ValidateToken(token); err == nil {
			t.Fatal("expected signature validation error")
		}
	})

	t.Run("expired token", func(t *testing.T) {
		expired := *a
		expired.expiry = -time.Minute

		token, err := expired.GenerateToken(42)
		if err != nil {
			t.Fatal(err)
		}

		if _, err := a.ValidateToken(token); err == nil {
			t.Fatal("expected token expiration error")
		}
	})
}
