package utils

import (
	"testing"
	"time"

	"github.com/google/uuid"
)

const testSecret = "0123456789abcdef0123456789abcdef"

func newTestManager(t *testing.T) *Manager {
	t.Helper()

	manager, err := NewManager(
		"folderstructure-test",
		15*time.Minute,
		[]string{testSecret},
	)
	if err != nil {
		t.Fatalf("create test manager: %v", err)
	}

	return manager
}

func TestNewManagerValidation(t *testing.T) {
	tests := []struct {
		name    string
		issuer  string
		ttl     time.Duration
		secrets []string
		wantErr bool
	}{
		{"valid configuration", "test", time.Minute, []string{testSecret}, false},
		{"missing issuer", "", time.Minute, []string{testSecret}, true},
		{"invalid lifetime", "test", 0, []string{testSecret}, true},
		{"missing secret", "test", time.Minute, nil, true},
		{"short secret", "test", time.Minute, []string{"short"}, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := NewManager(tt.issuer, tt.ttl, tt.secrets)
			if (err != nil) != tt.wantErr {
				t.Fatalf("unexpected error result: %v", err)
			}
		})
	}
}

func TestAccessTokenIssueAndVerify(t *testing.T) {
	manager := newTestManager(t)
	userID := uuid.New()

	token, _, err := manager.IssueAccessToken(userID, "user")
	if err != nil {
		t.Fatalf("issue token: %v", err)
	}

	principal, err := manager.VerifyAccessToken(token)
	if err != nil {
		t.Fatalf("verify token: %v", err)
	}

	if principal.ID != userID {
		t.Fatalf("expected user ID %s, got %s", userID, principal.ID)
	}

	if principal.Role != "user" {
		t.Fatalf("expected role user, got %s", principal.Role)
	}
}

func TestAccessTokenRejectsInvalidToken(t *testing.T) {
	manager := newTestManager(t)

	_, err := manager.VerifyAccessToken("invalid.token.value")
	if err == nil {
		t.Fatal("expected invalid token to be rejected")
	}
}

func TestAccessTokenRejectsInvalidRole(t *testing.T) {
	manager := newTestManager(t)

	_, _, err := manager.IssueAccessToken(uuid.New(), "superadmin")
	if err == nil {
		t.Fatal("expected invalid role to be rejected")
	}
}

func TestPasswordHashAndCompare(t *testing.T) {
	password := "StrongPassword123!"

	hash, err := HashPassword(password)
	if err != nil {
		t.Fatalf("hash password: %v", err)
	}

	if err := ComparePassword(hash, password); err != nil {
		t.Fatal("correct password was rejected")
	}

	if err := ComparePassword(hash, "WrongPassword123!"); err == nil {
		t.Fatal("incorrect password was accepted")
	}
}

func TestRefreshTokenGenerationAndHashing(t *testing.T) {
	first, err := GenerateRefreshToken()
	if err != nil {
		t.Fatalf("generate first token: %v", err)
	}

	second, err := GenerateRefreshToken()
	if err != nil {
		t.Fatalf("generate second token: %v", err)
	}

	if first == second {
		t.Fatal("refresh tokens should be unique")
	}

	if HashRefreshToken(first) == first {
		t.Fatal("refresh token hash should differ from original token")
	}

	if HashRefreshToken(first) != HashRefreshToken(first) {
		t.Fatal("same refresh token should produce the same hash")
	}
}
