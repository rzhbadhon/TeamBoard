package httpapi

import (
	"bytes"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"testing/fstest"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/rzhbadhon/teamboard/internal/auth"
	"github.com/rzhbadhon/teamboard/internal/config"
	"github.com/rzhbadhon/teamboard/internal/db"
	"github.com/rzhbadhon/teamboard/internal/service"
	"github.com/rzhbadhon/teamboard/internal/store"
	"github.com/rzhbadhon/teamboard/internal/week"
)

const (
	testPassword   = "secret-password-1"
	testAdminPass  = "admin-password-1"
	testLeadPass   = "lead-password-12"
	testViewerPass = "viewer-password-1"
	testMemberPass = "member-password-1"
	testNewPass    = "brand-new-password"
	testSwitchPass = "another-password-1"
)

type testEnv struct {
	t      *testing.T
	engine *gin.Engine
	svc    *service.Services
}

// newTestEnv builds a full app against a temporary SQLite database.
func newTestEnv(t *testing.T, configure ...func(*config.Config)) *testEnv {
	t.Helper()
	gin.SetMode(gin.TestMode)

	cfg := config.Default()
	cfg.DBPath = filepath.Join(t.TempDir(), "test.db")
	cfg.UploadDir = filepath.Join(t.TempDir(), "uploads")
	for _, fn := range configure {
		fn(&cfg)
	}
	if err := cfg.Validate(); err != nil {
		t.Fatalf("config: %v", err)
	}

	conn, err := db.Open(cfg.DBPath)
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	t.Cleanup(func() { conn.Close() })
	if err := db.Migrate(conn); err != nil {
		t.Fatalf("migrate: %v", err)
	}

	loc, err := cfg.Location()
	if err != nil {
		t.Fatalf("location: %v", err)
	}
	wk, err := week.New(loc, cfg.WeekStart, cfg.WorkDays)
	if err != nil {
		t.Fatalf("week config: %v", err)
	}
	svc := service.New(cfg, conn, wk)

	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	webFS := fstest.MapFS{
		"index.html":    &fstest.MapFile{Data: []byte("<!doctype html><title>Teamboard</title>")},
		"assets/app.js": &fstest.MapFile{Data: []byte("console.log('app')")},
	}
	return &testEnv{t: t, engine: New(cfg, svc, webFS, logger), svc: svc}
}

func (e *testEnv) addTeam(name string) store.Team {
	e.t.Helper()
	now := time.Now().UTC()
	team, err := e.svc.Q.CreateTeam(e.t.Context(), store.CreateTeamParams{Name: name, CreatedAt: now, UpdatedAt: now})
	if err != nil {
		e.t.Fatalf("create team: %v", err)
	}
	return team
}

func (e *testEnv) addUser(username, password, role string, teamID *int64) store.User {
	e.t.Helper()
	return e.addUserWithFlag(username, password, role, teamID, 0)
}

func (e *testEnv) addUserWithFlag(username, password, role string, teamID *int64, mustChange int64) store.User {
	e.t.Helper()
	hash, err := auth.HashPassword(password)
	if err != nil {
		e.t.Fatalf("hash: %v", err)
	}
	now := time.Now().UTC()
	u, err := e.svc.Q.CreateUser(e.t.Context(), store.CreateUserParams{
		Username:           username,
		DisplayName:        "Test " + username,
		PasswordHash:       hash,
		Role:               role,
		TeamID:             teamID,
		MustChangePassword: mustChange,
		CreatedAt:          now,
		UpdatedAt:          now,
	})
	if err != nil {
		e.t.Fatalf("create user: %v", err)
	}
	return u
}

// do performs an HTTP request against the test engine.
func (e *testEnv) do(method, path string, body any, cookie *http.Cookie, csrf string) *httptest.ResponseRecorder {
	e.t.Helper()
	var reader io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			e.t.Fatalf("marshal: %v", err)
		}
		reader = bytes.NewReader(raw)
	}
	req := httptest.NewRequest(method, path, reader)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if cookie != nil {
		req.AddCookie(cookie)
	}
	if csrf != "" {
		req.Header.Set(csrfHeader, csrf)
	}
	rr := httptest.NewRecorder()
	e.engine.ServeHTTP(rr, req)
	return rr
}

// login authenticates and returns the session cookie and CSRF token.
func (e *testEnv) login(username, password string) (*http.Cookie, string) {
	e.t.Helper()
	rr := e.do(http.MethodPost, "/api/v1/auth/login", gin.H{"username": username, "password": password}, nil, "")
	if rr.Code != http.StatusOK {
		e.t.Fatalf("login %s: status %d body %s", username, rr.Code, rr.Body.String())
	}
	var resp struct {
		CSRFToken string `json:"csrf_token"`
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
		e.t.Fatalf("decode login: %v", err)
	}
	var session *http.Cookie
	for _, c := range rr.Result().Cookies() {
		if c.Name == auth.SessionCookieName {
			session = c
		}
	}
	if session == nil || resp.CSRFToken == "" {
		e.t.Fatal("login did not return cookie and csrf token")
	}
	return session, resp.CSRFToken
}

func decodeBody[T any](t *testing.T, rr *httptest.ResponseRecorder) T {
	t.Helper()
	var v T
	if err := json.Unmarshal(rr.Body.Bytes(), &v); err != nil {
		t.Fatalf("decode %q: %v", rr.Body.String(), err)
	}
	return v
}

func errorCode(t *testing.T, rr *httptest.ResponseRecorder) string {
	t.Helper()
	body := decodeBody[struct {
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}](t, rr)
	return body.Error.Code
}
