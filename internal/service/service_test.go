package service

import (
	"context"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/rzhbadhon/teamboard/internal/config"
	"github.com/rzhbadhon/teamboard/internal/db"
	"github.com/rzhbadhon/teamboard/internal/policy"
	"github.com/rzhbadhon/teamboard/internal/week"
)

func newTestServices(t *testing.T) *Services {
	t.Helper()
	cfg := config.Default()
	cfg.DBPath = filepath.Join(t.TempDir(), "service.db")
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
	return New(cfg, conn, wk)
}

func TestValidateUsername(t *testing.T) {
	valid := []string{"abc", "alice", "a.b_c-1", strings.Repeat("a", 32)}
	for _, username := range valid {
		if err := ValidateUsername(username); err != nil {
			t.Errorf("%q should be valid: %v", username, err)
		}
	}
	invalid := []string{"", "ab", "Alice", "-leading", "with space", "bäd", strings.Repeat("a", 33)}
	for _, username := range invalid {
		if err := ValidateUsername(username); err == nil {
			t.Errorf("%q should be invalid", username)
		}
	}
	if got := NormalizeUsername("  Alice "); got != "alice" {
		t.Errorf("NormalizeUsername = %q", got)
	}
}

func TestValidatePassword(t *testing.T) {
	if err := ValidatePassword("short", "alice"); err == nil {
		t.Error("short password should fail")
	}
	if err := ValidatePassword(strings.Repeat("x", 257), "alice"); err == nil {
		t.Error("overlong password should fail")
	}
	if err := ValidatePassword("alice", "alice"); err == nil {
		t.Error("password equal to username should fail")
	}
	if err := ValidatePassword("ALICE", "alice"); err == nil {
		t.Error("password equal to username (case-insensitive) should fail")
	}
	if err := ValidatePassword("long-enough-password", "alice"); err != nil {
		t.Errorf("valid password rejected: %v", err)
	}
}

func TestSeedDemoIsIdempotent(t *testing.T) {
	s := newTestServices(t)
	ctx := context.Background()

	first, err := s.SeedDemo(ctx)
	if err != nil {
		t.Fatalf("seed: %v", err)
	}
	if len(first.Teams) != 3 || len(first.Users) != 6 {
		t.Fatalf("unexpected seed result: %+v", first)
	}
	if first.Tasks != 30 {
		t.Fatalf("seeded tasks = %d, want 30", first.Tasks)
	}
	roles := map[policy.Role]bool{}
	for _, u := range first.Users {
		roles[u.Role] = true
		if !u.Created {
			t.Errorf("first seed should create %s", u.Username)
		}
	}
	for _, role := range policy.Roles {
		if !roles[role] {
			t.Errorf("seed is missing role %s", role)
		}
	}

	second, err := s.SeedDemo(ctx)
	if err != nil {
		t.Fatalf("second seed: %v", err)
	}
	if second.Tasks != 0 {
		t.Errorf("second seed should not add tasks, got %d", second.Tasks)
	}
	for _, u := range second.Users {
		if u.Created {
			t.Errorf("second seed should not create %s again", u.Username)
		}
	}
	users, err := s.Q.ListUsers(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(users) != 6 {
		t.Fatalf("user count after two seeds = %d, want 6", len(users))
	}
}

func TestEnsureFirstAdmin(t *testing.T) {
	s := newTestServices(t)
	ctx := context.Background()

	if _, err := s.EnsureFirstAdmin(ctx, "root", "Root", "short"); err == nil {
		t.Fatal("weak password should fail")
	}
	admin, err := s.EnsureFirstAdmin(ctx, "root", "Root User", "root-password-1")
	if err != nil {
		t.Fatalf("create first admin: %v", err)
	}
	if admin.Role != policy.RoleAdmin || admin.MustChangePassword {
		t.Fatalf("unexpected admin: %+v", admin)
	}
	if _, err := s.EnsureFirstAdmin(ctx, "root2", "Root Two", "root-password-2"); err == nil {
		t.Fatal("second admin via create-admin should be refused")
	}
}

func TestLoginExpiredSession(t *testing.T) {
	s := newTestServices(t)
	ctx := context.Background()
	if _, err := s.EnsureFirstAdmin(ctx, "root", "Root", "root-password-1"); err != nil {
		t.Fatal(err)
	}
	base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	s.Now = func() time.Time { return base }
	result, err := s.Login(ctx, "root", "root-password-1", "127.0.0.1")
	if err != nil {
		t.Fatalf("login: %v", err)
	}
	if _, err := s.Authenticate(ctx, result.SessionToken); err != nil {
		t.Fatalf("authenticate fresh session: %v", err)
	}

	// Move past the 7 day TTL.
	s.Now = func() time.Time { return base.Add(8 * 24 * time.Hour) }
	if _, err := s.Authenticate(ctx, result.SessionToken); err == nil {
		t.Fatal("expired session should be rejected")
	}
	// The expired session should have been deleted.
	s.Now = func() time.Time { return base }
	if _, err := s.Authenticate(ctx, result.SessionToken); err == nil {
		t.Fatal("expired session should stay deleted")
	}
}

func TestCreateUserRequiresAdmin(t *testing.T) {
	s := newTestServices(t)
	ctx := context.Background()
	team, err := s.CreateTeam(ctx, User{Role: policy.RoleAdmin}, "Development")
	if err != nil {
		t.Fatalf("admin creates team: %v", err)
	}
	lead := User{ID: 2, Role: policy.RoleLead, TeamID: &team.ID}

	if _, err := s.CreateUser(ctx, lead, CreateUserInput{
		Username: "x", DisplayName: "X", Password: "long-password-1", Role: "member", TeamID: &team.ID,
	}); err == nil {
		t.Fatal("lead must not create users")
	}
	created, err := s.CreateUser(ctx, User{ID: 1, Role: policy.RoleAdmin}, CreateUserInput{
		Username: "newmember", DisplayName: "New Member", Password: "long-password-1", Role: "member", TeamID: &team.ID,
	})
	if err != nil {
		t.Fatalf("admin creates user: %v", err)
	}
	if created.TeamName != "Development" || !created.MustChangePassword {
		t.Fatalf("unexpected user: %+v", created)
	}

	// Admins and viewers never keep a team.
	admin, err := s.CreateUser(ctx, User{ID: 1, Role: policy.RoleAdmin}, CreateUserInput{
		Username: "otheradmin", DisplayName: "Other Admin", Password: "long-password-1", Role: "admin", TeamID: &team.ID,
	})
	if err != nil {
		t.Fatalf("create admin: %v", err)
	}
	if admin.TeamID != nil {
		t.Fatalf("admin should not have a team, got %v", *admin.TeamID)
	}
}

func TestListTeamsUsesPolicy(t *testing.T) {
	s := newTestServices(t)
	ctx := context.Background()
	admin := User{ID: 1, Role: policy.RoleAdmin}
	if _, err := s.CreateTeam(ctx, admin, "Alpha"); err != nil {
		t.Fatal(err)
	}
	beta, err := s.CreateTeam(ctx, admin, "Beta")
	if err != nil {
		t.Fatal(err)
	}

	lead := User{ID: 2, Role: policy.RoleLead, TeamID: &beta.ID}
	teams, err := s.ListTeams(ctx, lead)
	if err != nil {
		t.Fatal(err)
	}
	if len(teams) != 1 || teams[0].Name != "Beta" {
		t.Fatalf("lead teams = %+v", teams)
	}

	viewer := User{ID: 3, Role: policy.RoleViewer}
	teams, err = s.ListTeams(ctx, viewer)
	if err != nil {
		t.Fatal(err)
	}
	if len(teams) != 2 {
		t.Fatalf("viewer sees %d teams", len(teams))
	}
}

func TestRenameTeam(t *testing.T) {
	s := newTestServices(t)
	ctx := context.Background()
	admin := User{ID: 1, Role: policy.RoleAdmin}
	team, err := s.CreateTeam(ctx, admin, "Old")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.CreateTeam(ctx, admin, "Taken"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.RenameTeam(ctx, admin, team.ID, "Taken"); err == nil {
		t.Fatal("rename to an existing name should fail")
	}
	renamed, err := s.RenameTeam(ctx, admin, team.ID, "New")
	if err != nil {
		t.Fatalf("rename: %v", err)
	}
	if renamed.Name != "New" {
		t.Fatalf("name = %q", renamed.Name)
	}
	if _, err := s.RenameTeam(ctx, User{ID: 2, Role: policy.RoleViewer}, team.ID, "Nope"); err == nil {
		t.Fatal("viewer must not rename teams")
	}
}
