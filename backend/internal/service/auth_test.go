package service

import (
	"os"
	"testing"
)

func TestHashPassword(t *testing.T) {
	s := NewAuthService()

	hash, err := s.HashPassword("myPassword123")
	if err != nil {
		t.Fatalf("HashPassword failed: %v", err)
	}

	if hash == "" {
		t.Fatal("HashPassword returned empty hash")
	}

	if !s.CheckPassword("myPassword123", hash) {
		t.Error("CheckPassword: expected correct password to match")
	}

	if s.CheckPassword("wrongPassword", hash) {
		t.Error("CheckPassword: expected wrong password to not match")
	}
}

func TestHashPassword_Empty(t *testing.T) {
	s := NewAuthService()

	hash, err := s.HashPassword("")
	if err != nil {
		t.Fatalf("HashPassword('') failed: %v", err)
	}

	if !s.CheckPassword("", hash) {
		t.Error("CheckPassword: expected empty password to match its hash")
	}
}

func TestGenerateTokens(t *testing.T) {
	os.Setenv("JWT_SECRET", "test-secret-key-that-is-at-least-32-bytes-long-for-hs256")
	defer os.Unsetenv("JWT_SECRET")

	s := NewAuthService()

	pair, err := s.GenerateTokens(42)
	if err != nil {
		t.Fatalf("GenerateTokens failed: %v", err)
	}

	if pair.AccessToken == "" {
		t.Error("AccessToken should not be empty")
	}

	if pair.RefreshToken == "" {
		t.Error("RefreshToken should not be empty")
	}

	if pair.AccessToken == pair.RefreshToken {
		t.Error("AccessToken and RefreshToken should be different")
	}
}

func TestValidateRefreshToken(t *testing.T) {
	os.Setenv("JWT_SECRET", "test-secret-key-that-is-at-least-32-bytes-long-for-hs256")
	defer os.Unsetenv("JWT_SECRET")

	s := NewAuthService()

	pair, err := s.GenerateTokens(42)
	if err != nil {
		t.Fatalf("GenerateTokens failed: %v", err)
	}

	userID, err := s.ValidateRefreshToken(pair.RefreshToken)
	if err != nil {
		t.Fatalf("ValidateRefreshToken failed: %v", err)
	}

	if userID != 42 {
		t.Errorf("ValidateRefreshToken: expected userID 42, got %d", userID)
	}
}

func TestValidateRefreshToken_Invalid(t *testing.T) {
	os.Setenv("JWT_SECRET", "test-secret-key-that-is-at-least-32-bytes-long-for-hs256")
	defer os.Unsetenv("JWT_SECRET")

	s := NewAuthService()

	_, err := s.ValidateRefreshToken("invalid-token-string")
	if err == nil {
		t.Error("ValidateRefreshToken should fail for invalid token")
	}
}

func TestGenerateTokens_EmptySecretProducesToken(t *testing.T) {
	os.Unsetenv("JWT_SECRET")
	defer os.Setenv("JWT_SECRET", "test-secret-key-that-is-at-least-32-bytes-long-for-hs256")

	s := NewAuthService()

	pair, err := s.GenerateTokens(1)
	if err != nil {
		t.Fatalf("GenerateTokens should produce token even with empty secret: %v", err)
	}
	if pair.AccessToken == "" {
		t.Error("AccessToken should not be empty")
	}
}

func TestCheckPassword_WrongHash(t *testing.T) {
	s := NewAuthService()

	if s.CheckPassword("password", "not-a-valid-bcrypt-hash") {
		t.Error("CheckPassword should return false for invalid hash")
	}

	if s.CheckPassword("password", "$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy") {
		t.Error("CheckPassword should return false for wrong password against valid hash")
	}
}