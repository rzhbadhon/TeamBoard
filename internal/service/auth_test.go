package service

import (
	"context"
	"testing"
	"time"

	"github.com/rzhbadhon/teamboard/internal/auth"
)

func TestLoginSessionLifecycle(t *testing.T) {
	s := newTestServices(t)
	ctx := context.Background()
	if _, err := s.EnsureFirstAdmin(ctx, "root", "Root", "root-password-1"); err != nil {
		t.Fatal(err)
	}

	if _, err := s.Login(ctx, "root", "wrong-password", "10.0.0.1"); err == nil {
		t.Fatal("wrong password should fail")
	}

	first, err := s.Login(ctx, "root", "root-password-1", "10.0.0.1")
	if err != nil {
		t.Fatalf("login: %v", err)
	}
	if first.SessionToken == "" || first.CSRFToken == "" {
		t.Fatal("login must return a session and csrf token")
	}

	session, err := s.Authenticate(ctx, first.SessionToken)
	if err != nil {
		t.Fatalf("authenticate: %v", err)
	}
	if session.CSRFToken != first.CSRFToken || session.User.Username != "root" {
		t.Fatalf("unexpected session: %+v", session)
	}
	if _, err := s.Authenticate(ctx, "not-a-session"); err == nil {
		t.Fatal("bogus token should not authenticate")
	}

	second, err := s.Login(ctx, "root", "root-password-1", "10.0.0.2")
	if err != nil {
		t.Fatal(err)
	}

	if err := s.ChangePassword(ctx, session, "wrong-current", "new-password-123"); err == nil {
		t.Fatal("wrong current password should fail")
	}
	if err := s.ChangePassword(ctx, session, "root-password-1", "short"); err == nil {
		t.Fatal("weak new password should fail")
	}
	if err := s.ChangePassword(ctx, session, "root-password-1", "root-password-1"); err == nil {
		t.Fatal("reusing the current password should fail")
	}
	if err := s.ChangePassword(ctx, session, "root-password-1", "new-password-123"); err != nil {
		t.Fatalf("change password: %v", err)
	}

	// The other session is gone; the current one survives.
	if _, err := s.Authenticate(ctx, second.SessionToken); err == nil {
		t.Fatal("other session should be invalidated")
	}
	if _, err := s.Authenticate(ctx, first.SessionToken); err != nil {
		t.Fatalf("current session should survive: %v", err)
	}

	// The old password no longer works, the new one does.
	if _, err := s.Login(ctx, "root", "root-password-1", "10.0.0.3"); err == nil {
		t.Fatal("old password should not log in")
	}
	if _, err := s.Login(ctx, "root", "new-password-123", "10.0.0.3"); err != nil {
		t.Fatalf("new password should log in: %v", err)
	}

	if err := s.Logout(ctx, first.SessionToken); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Authenticate(ctx, first.SessionToken); err == nil {
		t.Fatal("logged out session should not authenticate")
	}
	if err := s.Logout(ctx, ""); err != nil {
		t.Fatalf("logout without token should be a no-op: %v", err)
	}
}

func TestLoginRateLimitedAtService(t *testing.T) {
	s := newTestServices(t)
	ctx := context.Background()
	if _, err := s.EnsureFirstAdmin(ctx, "root", "Root", "root-password-1"); err != nil {
		t.Fatal(err)
	}
	s.Limiter = auth.NewLimiter(1, time.Minute)

	if _, err := s.Login(ctx, "root", "wrong-password", "10.0.0.1"); err == nil {
		t.Fatal("first wrong attempt should fail normally")
	}
	_, err := s.Login(ctx, "root", "root-password-1", "10.0.0.1")
	if err == nil {
		t.Fatal("second attempt should be rate limited")
	}
	domainErr := AsError(err)
	if domainErr.Code != CodeRateLimited || domainErr.RetryAfter <= 0 {
		t.Fatalf("unexpected error: %+v", domainErr)
	}
}

func TestAdminManagementServices(t *testing.T) {
	s := newTestServices(t)
	ctx := context.Background()
	root, err := s.EnsureFirstAdmin(ctx, "root", "Root", "root-password-1")
	if err != nil {
		t.Fatal(err)
	}
	team, err := s.CreateTeam(ctx, root, "Development")
	if err != nil {
		t.Fatal(err)
	}

	// Validation on user creation.
	for name, in := range map[string]CreateUserInput{
		"duplicate":  {Username: "root", DisplayName: "Dup", Password: "long-password-1", Role: "member", TeamID: &team.ID},
		"bad role":   {Username: "someone", DisplayName: "Bad", Password: "long-password-1", Role: "owner", TeamID: &team.ID},
		"no team":    {Username: "someone", DisplayName: "No Team", Password: "long-password-1", Role: "lead"},
		"bad name":   {Username: "Bad Name", DisplayName: "Bad", Password: "long-password-1", Role: "member", TeamID: &team.ID},
		"short pass": {Username: "someone", DisplayName: "Short", Password: "short", Role: "member", TeamID: &team.ID},
	} {
		if _, err := s.CreateUser(ctx, root, in); err == nil {
			t.Errorf("%s: expected an error", name)
		}
	}

	created, err := s.CreateUser(ctx, root, CreateUserInput{
		Username: "newperson", DisplayName: "New Person", Password: "long-password-1", Role: "member", TeamID: &team.ID,
	})
	if err != nil {
		t.Fatal(err)
	}

	// Only admins may list users.
	if _, err := s.ListUsers(ctx, created); err == nil {
		t.Fatal("member must not list users")
	}
	users, err := s.ListUsers(ctx, root)
	if err != nil || len(users) != 2 {
		t.Fatalf("list users: %v %d", err, len(users))
	}

	// Update role/team/display name.
	updated, err := s.UpdateUser(ctx, root, created.ID, UpdateUserInput{DisplayName: "Renamed", Role: "lead", TeamID: &team.ID})
	if err != nil {
		t.Fatalf("update user: %v", err)
	}
	if updated.DisplayName != "Renamed" || updated.Role != "lead" {
		t.Fatalf("unexpected update: %+v", updated)
	}
	if _, err := s.UpdateUser(ctx, root, 9999, UpdateUserInput{DisplayName: "X", Role: "viewer"}); err == nil {
		t.Fatal("unknown user should not update")
	}
	// The last admin cannot lose the role.
	if _, err := s.UpdateUser(ctx, root, root.ID, UpdateUserInput{DisplayName: "Root", Role: "viewer"}); err == nil {
		t.Fatal("demoting the last admin should fail")
	}
	if _, err := s.UpdateUser(ctx, created, root.ID, UpdateUserInput{DisplayName: "Root", Role: "viewer"}); err == nil {
		t.Fatal("non-admin must not update users")
	}

	// Password reset: temporary password + forced change.
	if err := s.ResetPassword(ctx, root, created.ID, "temp-password-1"); err != nil {
		t.Fatalf("reset password: %v", err)
	}
	tempLogin, err := s.Login(ctx, "newperson", "temp-password-1", "10.0.0.5")
	if err != nil {
		t.Fatalf("login with temporary password: %v", err)
	}
	if !tempLogin.User.MustChangePassword {
		t.Fatal("reset password must force a change")
	}
	if err := s.ResetPassword(ctx, root, 9999, "temp-password-1"); err == nil {
		t.Fatal("unknown user should not reset")
	}
	if err := s.ResetPassword(ctx, created, root.ID, "temp-password-1"); err == nil {
		t.Fatal("non-admin must not reset passwords")
	}

	// Disable and enable.
	disabled, err := s.SetUserDisabled(ctx, root, created.ID, true)
	if err != nil || !disabled.Disabled {
		t.Fatalf("disable: %v %+v", err, disabled)
	}
	if _, err := s.Login(ctx, "newperson", "temp-password-1", "10.0.0.6"); err == nil {
		t.Fatal("disabled user must not log in")
	}
	enabled, err := s.SetUserDisabled(ctx, root, created.ID, false)
	if err != nil || enabled.Disabled {
		t.Fatalf("enable: %v %+v", err, enabled)
	}
	if _, err := s.SetUserDisabled(ctx, root, root.ID, true); err == nil {
		t.Fatal("admin must not disable themselves")
	}
	if _, err := s.SetUserDisabled(ctx, created, root.ID, true); err == nil {
		t.Fatal("non-admin must not disable others")
	}
	if _, err := s.SetUserDisabled(ctx, root, 9999, true); err == nil {
		t.Fatal("unknown user should not disable")
	}

	// With a second admin, the first can be disabled by the other.
	otherAdmin, err := s.CreateUser(ctx, root, CreateUserInput{
		Username: "otheradmin", DisplayName: "Other Admin", Password: "long-password-1", Role: "admin",
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.SetUserDisabled(ctx, otherAdmin, root.ID, true); err != nil {
		t.Fatalf("second admin should disable the first: %v", err)
	}
	if _, err := s.SetUserDisabled(ctx, otherAdmin, root.ID, false); err != nil {
		t.Fatalf("second admin should re-enable the first: %v", err)
	}
	// An admin still cannot disable their own account.
	if _, err := s.SetUserDisabled(ctx, otherAdmin, otherAdmin.ID, true); err == nil {
		t.Fatal("admin must not disable themselves")
	}
}
