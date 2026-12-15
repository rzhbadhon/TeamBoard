package httpapi

import (
	"net/http"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/rzhbadhon/Teamboard/internal/auth"
	"github.com/rzhbadhon/Teamboard/internal/config"
	"github.com/rzhbadhon/Teamboard/internal/store"
)

func TestHealthzAndMeta(t *testing.T) {
	env := newTestEnv(t)
	rr := env.do(http.MethodGet, "/healthz", nil, nil, "")
	if rr.Code != http.StatusOK {
		t.Fatalf("healthz status = %d", rr.Code)
	}
	rr = env.do(http.MethodGet, "/api/v1/meta", nil, nil, "")
	if rr.Code != http.StatusOK {
		t.Fatalf("meta status = %d", rr.Code)
	}
	meta := decodeBody[map[string]any](t, rr)
	if meta["app_name"] != "Teamboard" {
		t.Fatalf("meta = %v", meta)
	}
}

func TestLoginSetsSessionCookie(t *testing.T) {
	env := newTestEnv(t)
	env.addUser("alice", testPassword, "viewer", nil)

	rr := env.do(http.MethodPost, "/api/v1/auth/login", gin.H{"username": "alice", "password": testPassword}, nil, "")
	if rr.Code != http.StatusOK {
		t.Fatalf("login status = %d body %s", rr.Code, rr.Body.String())
	}
	var found *http.Cookie
	for _, c := range rr.Result().Cookies() {
		if c.Name == auth.SessionCookieName {
			found = c
		}
	}
	if found == nil {
		t.Fatal("no session cookie")
	}
	if !found.HttpOnly {
		t.Error("session cookie must be HttpOnly")
	}
	if found.SameSite != http.SameSiteLaxMode {
		t.Error("session cookie must be SameSite=Lax")
	}
	if found.Secure {
		t.Error("cookie should not be Secure in development")
	}

	body := decodeBody[map[string]any](t, rr)
	if body["csrf_token"] == "" || body["csrf_token"] == nil {
		t.Error("login must return a csrf token")
	}
	user := body["user"].(map[string]any)
	if user["username"] != "alice" || user["password_hash"] != nil {
		t.Errorf("unexpected user payload: %v", user)
	}
}

func TestLoginFailures(t *testing.T) {
	env := newTestEnv(t)
	env.addUser("bob", testPassword, "viewer", nil)
	disabled := env.addUser("carol", testPassword, "viewer", nil)
	now := time.Now().UTC()
	if err := env.svc.Q.SetUserDisabled(t.Context(), store.SetUserDisabledParams{DisabledAt: &now, UpdatedAt: now, ID: disabled.ID}); err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		name     string
		username string
		password string
	}{
		{"wrong password", "bob", "nope-nope-nope"},
		{"unknown user", "ghost", testPassword},
		{"disabled user", "carol", testPassword},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			rr := env.do(http.MethodPost, "/api/v1/auth/login", gin.H{"username": c.username, "password": c.password}, nil, "")
			if rr.Code != http.StatusUnauthorized {
				t.Fatalf("status = %d, want 401 (%s)", rr.Code, rr.Body.String())
			}
			if code := errorCode(t, rr); code != "invalid_credentials" {
				t.Fatalf("code = %q", code)
			}
		})
	}

	rr := env.do(http.MethodPost, "/api/v1/auth/login", gin.H{"username": "bob"}, nil, "")
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("missing password status = %d", rr.Code)
	}
}

func TestLoginRateLimit(t *testing.T) {
	env := newTestEnv(t, func(cfg *config.Config) {
		cfg.LoginAttempts = 2
		cfg.LoginWindow = time.Minute
	})
	env.addUser("dave", testPassword, "viewer", nil)

	for i := 0; i < 2; i++ {
		rr := env.do(http.MethodPost, "/api/v1/auth/login", gin.H{"username": "dave", "password": "wrong-password"}, nil, "")
		if rr.Code != http.StatusUnauthorized {
			t.Fatalf("attempt %d status = %d", i, rr.Code)
		}
	}
	rr := env.do(http.MethodPost, "/api/v1/auth/login", gin.H{"username": "dave", "password": "wrong-password"}, nil, "")
	if rr.Code != http.StatusTooManyRequests {
		t.Fatalf("status = %d, want 429", rr.Code)
	}
	if rr.Header().Get("Retry-After") == "" {
		t.Error("429 must include Retry-After")
	}
	// Even the right password is blocked while limited.
	rr = env.do(http.MethodPost, "/api/v1/auth/login", gin.H{"username": "dave", "password": testPassword}, nil, "")
	if rr.Code != http.StatusTooManyRequests {
		t.Fatalf("correct password while limited: status = %d", rr.Code)
	}
}

func TestMeRequiresSession(t *testing.T) {
	env := newTestEnv(t)
	rr := env.do(http.MethodGet, "/api/v1/auth/me", nil, nil, "")
	if rr.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d", rr.Code)
	}
	if code := errorCode(t, rr); code != "unauthorized" {
		t.Fatalf("code = %q", code)
	}
}

func TestLogoutRequiresCSRF(t *testing.T) {
	env := newTestEnv(t)
	env.addUser("erin", testPassword, "viewer", nil)
	cookie, csrf := env.login("erin", testPassword)

	rr := env.do(http.MethodPost, "/api/v1/auth/logout", nil, cookie, "")
	if rr.Code != http.StatusForbidden || errorCode(t, rr) != "invalid_csrf_token" {
		t.Fatalf("without csrf: %d %s", rr.Code, rr.Body.String())
	}
	rr = env.do(http.MethodPost, "/api/v1/auth/logout", nil, cookie, "wrong-token")
	if rr.Code != http.StatusForbidden {
		t.Fatalf("wrong csrf: %d", rr.Code)
	}
	rr = env.do(http.MethodPost, "/api/v1/auth/logout", nil, cookie, csrf)
	if rr.Code != http.StatusNoContent {
		t.Fatalf("logout: %d %s", rr.Code, rr.Body.String())
	}
	rr = env.do(http.MethodGet, "/api/v1/auth/me", nil, cookie, "")
	if rr.Code != http.StatusUnauthorized {
		t.Fatalf("after logout me: %d", rr.Code)
	}
}

func TestForcedPasswordChange(t *testing.T) {
	env := newTestEnv(t)
	env.addUserWithFlag("frank", testPassword, "viewer", nil, 1)
	cookie, csrf := env.login("frank", testPassword)

	rr := env.do(http.MethodGet, "/api/v1/teams", nil, cookie, "")
	if rr.Code != http.StatusForbidden || errorCode(t, rr) != "password_change_required" {
		t.Fatalf("blocked endpoint: %d %s", rr.Code, rr.Body.String())
	}

	rr = env.do(http.MethodPost, "/api/v1/auth/change-password",
		gin.H{"current_password": "wrong", "new_password": testNewPass}, cookie, csrf)
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("wrong current password: %d", rr.Code)
	}

	rr = env.do(http.MethodPost, "/api/v1/auth/change-password",
		gin.H{"current_password": testPassword, "new_password": "short"}, cookie, csrf)
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("weak password: %d %s", rr.Code, rr.Body.String())
	}

	rr = env.do(http.MethodPost, "/api/v1/auth/change-password",
		gin.H{"current_password": testPassword, "new_password": testNewPass}, cookie, csrf)
	if rr.Code != http.StatusNoContent {
		t.Fatalf("change password: %d %s", rr.Code, rr.Body.String())
	}

	rr = env.do(http.MethodGet, "/api/v1/auth/me", nil, cookie, "")
	body := decodeBody[struct {
		User struct {
			MustChangePassword bool `json:"must_change_password"`
		} `json:"user"`
	}](t, rr)
	if body.User.MustChangePassword {
		t.Error("must_change_password should be cleared")
	}

	rr = env.do(http.MethodGet, "/api/v1/teams", nil, cookie, "")
	if rr.Code != http.StatusOK {
		t.Fatalf("after change: %d %s", rr.Code, rr.Body.String())
	}

	// The old password no longer works; the new one does.
	rr = env.do(http.MethodPost, "/api/v1/auth/login", gin.H{"username": "frank", "password": testPassword}, nil, "")
	if rr.Code != http.StatusUnauthorized {
		t.Fatalf("old password: %d", rr.Code)
	}
	env.login("frank", testNewPass)
}

func TestChangePasswordInvalidatesOtherSessions(t *testing.T) {
	env := newTestEnv(t)
	env.addUser("gina", testPassword, "viewer", nil)
	firstCookie, _ := env.login("gina", testPassword)
	secondCookie, secondCSRF := env.login("gina", testPassword)

	rr := env.do(http.MethodPost, "/api/v1/auth/change-password",
		gin.H{"current_password": testPassword, "new_password": testSwitchPass}, secondCookie, secondCSRF)
	if rr.Code != http.StatusNoContent {
		t.Fatalf("change password: %d %s", rr.Code, rr.Body.String())
	}

	rr = env.do(http.MethodGet, "/api/v1/auth/me", nil, firstCookie, "")
	if rr.Code != http.StatusUnauthorized {
		t.Fatalf("other session should be invalid: %d", rr.Code)
	}
	rr = env.do(http.MethodGet, "/api/v1/auth/me", nil, secondCookie, "")
	if rr.Code != http.StatusOK {
		t.Fatalf("current session should survive: %d", rr.Code)
	}
}
