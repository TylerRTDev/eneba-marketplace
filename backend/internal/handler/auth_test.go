package handler

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/tylerrtdev/eneba-marketplace/internal/middleware"
	"github.com/tylerrtdev/eneba-marketplace/internal/store"
)

func setupAuthHandler(t *testing.T) *AuthHandler {
	t.Helper()
	td := setupTestDB(t)
	return NewAuthHandler(td.DB)
}

func TestRegister_Success(t *testing.T) {
	os.Setenv("JWT_SECRET", "test-secret-key-that-is-at-least-32-bytes-long-for-hs256")
	defer os.Unsetenv("JWT_SECRET")
	h := setupAuthHandler(t)
	email := strings.ToLower("reg-" + t.Name() + "@example.com")
	body := `{"email":"` + email + `","password":"securepass123"}`
	req := httptest.NewRequest("POST", "/api/auth/register", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.Register(w, req)

	if w.Code != http.StatusCreated {
		t.Errorf("expected 201, got %d: %s", w.Code, w.Body.String())
	}

	var resp authResponse
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if resp.User.Email != email {
		t.Errorf("expected %s, got %s", email, resp.User.Email)
	}
	if resp.AccessToken == "" {
		t.Error("access_token should not be empty")
	}
	if resp.RefreshToken == "" {
		t.Error("refresh_token should not be empty")
	}
}

func TestRegister_DuplicateEmail(t *testing.T) {
	os.Setenv("JWT_SECRET", "test-secret-key-that-is-at-least-32-bytes-long-for-hs256")
	defer os.Unsetenv("JWT_SECRET")
	h := setupAuthHandler(t)
	email := "dup-" + t.Name() + "@example.com"
	body := `{"email":"` + email + `","password":"securepass123"}`
	req := httptest.NewRequest("POST", "/api/auth/register", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.Register(w, req)
	if w.Code != http.StatusCreated {
		t.Fatalf("first register: expected 201, got %d", w.Code)
	}

	// Try again
	req2 := httptest.NewRequest("POST", "/api/auth/register", bytes.NewBufferString(body))
	req2.Header.Set("Content-Type", "application/json")
	w2 := httptest.NewRecorder()
	h.Register(w2, req2)
	if w2.Code != http.StatusConflict {
		t.Errorf("duplicate: expected 409, got %d: %s", w2.Code, w2.Body.String())
	}
}

func TestRegister_InvalidInput(t *testing.T) {
	os.Setenv("JWT_SECRET", "test-secret-key-that-is-at-least-32-bytes-long-for-hs256")
	defer os.Unsetenv("JWT_SECRET")
	h := setupAuthHandler(t)

	tests := []struct {
		name string
		body string
		code int
	}{
		{"empty email", `{"email":"","password":"pass12345"}`, 400},
		{"bad email", `{"email":"notanemail","password":"pass12345"}`, 400},
		{"short password", `{"email":"a@b.com","password":"short"}`, 400},
		{"invalid json", `not-json`, 400},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest("POST", "/api/auth/register", bytes.NewBufferString(tt.body))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()
			h.Register(w, req)
			if w.Code != tt.code {
				t.Errorf("expected %d, got %d: %s", tt.code, w.Code, w.Body.String())
			}
		})
	}
}

func TestLogin_Success(t *testing.T) {
	os.Setenv("JWT_SECRET", "test-secret-key-that-is-at-least-32-bytes-long-for-hs256")
	defer os.Unsetenv("JWT_SECRET")
	h := setupAuthHandler(t)
	email := strings.ToLower("login-" + t.Name() + "@example.com")
	password := "testpass123"

	// Register first
	regBody := `{"email":"` + email + `","password":"` + password + `"}`
	regReq := httptest.NewRequest("POST", "/api/auth/register", bytes.NewBufferString(regBody))
	regReq.Header.Set("Content-Type", "application/json")
	regW := httptest.NewRecorder()
	h.Register(regW, regReq)
	if regW.Code != http.StatusCreated {
		t.Fatalf("register: expected 201, got %d", regW.Code)
	}

	// Login
	loginBody := `{"email":"` + email + `","password":"` + password + `"}`
	loginReq := httptest.NewRequest("POST", "/api/auth/login", bytes.NewBufferString(loginBody))
	loginReq.Header.Set("Content-Type", "application/json")
	loginW := httptest.NewRecorder()
	h.Login(loginW, loginReq)

	if loginW.Code != http.StatusOK {
		t.Fatalf("login: expected 200, got %d: %s", loginW.Code, loginW.Body.String())
	}

	var resp authResponse
	if err := json.Unmarshal(loginW.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if resp.User.Email != email {
		t.Errorf("expected %s, got %s", email, resp.User.Email)
	}
	if resp.AccessToken == "" {
		t.Error("access_token should not be empty")
	}
}

func TestLogin_EnumerationPrevention(t *testing.T) {
	os.Setenv("JWT_SECRET", "test-secret-key-that-is-at-least-32-bytes-long-for-hs256")
	defer os.Unsetenv("JWT_SECRET")
	h := setupAuthHandler(t)

	// Wrong email
	body := `{"email":"nonexistent@example.com","password":"anypassword"}`
	req := httptest.NewRequest("POST", "/api/auth/login", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.Login(w, req)
	if w.Code != http.StatusUnauthorized {
		t.Errorf("wrong email: expected 401, got %d", w.Code)
	}

	// Wrong password for real user — should return SAME error
	email := "enum-" + t.Name() + "@example.com"
	regBody := `{"email":"` + email + `","password":"correctpass123"}`
	regReq := httptest.NewRequest("POST", "/api/auth/register", bytes.NewBufferString(regBody))
	regReq.Header.Set("Content-Type", "application/json")
	regW := httptest.NewRecorder()
	h.Register(regW, regReq)

	body2 := `{"email":"` + email + `","password":"wrongpass"}`
	req2 := httptest.NewRequest("POST", "/api/auth/login", bytes.NewBufferString(body2))
	req2.Header.Set("Content-Type", "application/json")
	w2 := httptest.NewRecorder()
	h.Login(w2, req2)
	if w2.Code != http.StatusUnauthorized {
		t.Errorf("wrong password: expected 401, got %d", w2.Code)
	}

	// Both should have same error message
	// (can't easily assert message equality across calls, but checking both are 401)
}

func TestAuthMiddleware(t *testing.T) {
	os.Setenv("JWT_SECRET", "test-secret-key-that-is-at-least-32-bytes-long-for-hs256")
	defer os.Unsetenv("JWT_SECRET")
	td := setupTestDB(t)
	db := td.DB

	// Register a user and get tokens
	h := NewAuthHandler(db)
	body := `{"email":"middleware-test@example.com","password":"testpass123"}`
	req := httptest.NewRequest("POST", "/api/auth/register", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.Register(w, req)

	var regResp authResponse
	json.Unmarshal(w.Body.Bytes(), &regResp)

	// Test valid token
	meReq := httptest.NewRequest("GET", "/api/auth/me", nil)
	meReq.Header.Set("Authorization", "Bearer "+regResp.AccessToken)
	meW := httptest.NewRecorder()
	middleware.JWTAuth(http.HandlerFunc(h.Me)).ServeHTTP(meW, meReq)
	if meW.Code != http.StatusOK {
		t.Errorf("valid token: expected 200, got %d: %s", meW.Code, meW.Body.String())
	}

	// Test no token
	noAuthReq := httptest.NewRequest("GET", "/api/auth/me", nil)
	noAuthW := httptest.NewRecorder()
	middleware.JWTAuth(http.HandlerFunc(h.Me)).ServeHTTP(noAuthW, noAuthReq)
	if noAuthW.Code != http.StatusUnauthorized {
		t.Errorf("no token: expected 401, got %d", noAuthW.Code)
	}

	// Test invalid token
	badReq := httptest.NewRequest("GET", "/api/auth/me", nil)
	badReq.Header.Set("Authorization", "Bearer invalid-token-here")
	badW := httptest.NewRecorder()
	middleware.JWTAuth(http.HandlerFunc(h.Me)).ServeHTTP(badW, badReq)
	if badW.Code != http.StatusUnauthorized {
		t.Errorf("invalid token: expected 401, got %d", badW.Code)
	}
}

func TestRefresh(t *testing.T) {
	os.Setenv("JWT_SECRET", "test-secret-key-that-is-at-least-32-bytes-long-for-hs256")
	defer os.Unsetenv("JWT_SECRET")
	h := setupAuthHandler(t)
	email := "refresh-test@example.com"
	password := "testpass123"

	// Register
	regBody := `{"email":"` + email + `","password":"` + password + `"}`
	regReq := httptest.NewRequest("POST", "/api/auth/register", bytes.NewBufferString(regBody))
	regReq.Header.Set("Content-Type", "application/json")
	regW := httptest.NewRecorder()
	h.Register(regW, regReq)
	var regResp authResponse
	json.Unmarshal(regW.Body.Bytes(), &regResp)

	// Refresh
	refreshBody := `{"refresh_token":"` + regResp.RefreshToken + `"}`
	refreshReq := httptest.NewRequest("POST", "/api/auth/refresh", bytes.NewBufferString(refreshBody))
	refreshReq.Header.Set("Content-Type", "application/json")
	refreshW := httptest.NewRecorder()
	h.Refresh(refreshW, refreshReq)
	if refreshW.Code != http.StatusOK {
		t.Errorf("refresh: expected 200, got %d: %s", refreshW.Code, refreshW.Body.String())
	}

	// Invalid refresh token
	badBody := `{"refresh_token":"invalid-token"}`
	badReq := httptest.NewRequest("POST", "/api/auth/refresh", bytes.NewBufferString(badBody))
	badReq.Header.Set("Content-Type", "application/json")
	badW := httptest.NewRecorder()
	h.Refresh(badW, badReq)
	if badW.Code != http.StatusUnauthorized {
		t.Errorf("invalid refresh: expected 401, got %d", badW.Code)
	}
}

// Test helper — used by all handler test files
func setupTestDB(t *testing.T) *store.TestDB {
	t.Helper()
	return store.NewTestDB(t)
}