package httpapi

import (
	"net/http"
	"strconv"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/rzhbadhon/Teamboard/internal/service"
)

func TestAdminManagesUsers(t *testing.T) {
	env := newTestEnv(t)
	team := env.addTeam("Development")
	env.addUser("admin1", testAdminPass, "admin", nil)
	cookie, csrf := env.login("admin1", testAdminPass)

	// List.
	rr := env.do(http.MethodGet, "/api/v1/users", nil, cookie, "")
	if rr.Code != http.StatusOK {
		t.Fatalf("list users: %d %s", rr.Code, rr.Body.String())
	}
	list := decodeBody[struct {
		Users []service.User `json:"users"`
	}](t, rr)
	if len(list.Users) != 1 || list.Users[0].Username != "admin1" {
		t.Fatalf("unexpected users: %+v", list.Users)
	}

	// Create a lead.
	rr = env.do(http.MethodPost, "/api/v1/users", gin.H{
		"username": "newbie", "display_name": "New Bie", "password": "newbie-password", "role": "lead", "team_id": team.ID,
	}, cookie, csrf)
	if rr.Code != http.StatusCreated {
		t.Fatalf("create user: %d %s", rr.Code, rr.Body.String())
	}
	created := decodeBody[struct {
		User service.User `json:"user"`
	}](t, rr)
	if created.User.Role != "lead" || created.User.TeamID == nil || *created.User.TeamID != team.ID {
		t.Fatalf("unexpected created user: %+v", created.User)
	}
	if !created.User.MustChangePassword {
		t.Error("admin-created users must change their password on first login")
	}

	// Duplicate username.
	rr = env.do(http.MethodPost, "/api/v1/users", gin.H{
		"username": "newbie", "display_name": "Dup", "password": "newbie-password", "role": "member", "team_id": team.ID,
	}, cookie, csrf)
	if rr.Code != http.StatusConflict {
		t.Fatalf("duplicate: %d", rr.Code)
	}

	// Invalid role.
	rr = env.do(http.MethodPost, "/api/v1/users", gin.H{
		"username": "badrole", "display_name": "Bad", "password": "badrole-password", "role": "owner",
	}, cookie, csrf)
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("invalid role: %d", rr.Code)
	}

	// Lead without a team.
	rr = env.do(http.MethodPost, "/api/v1/users", gin.H{
		"username": "noteam", "display_name": "No Team", "password": "noteam-password", "role": "lead",
	}, cookie, csrf)
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("lead without team: %d", rr.Code)
	}

	// Update role and team.
	rr = env.do(http.MethodPatch, "/api/v1/users/"+strconv.FormatInt(created.User.ID, 10), gin.H{
		"display_name": "New Bie 2", "role": "member", "team_id": team.ID,
	}, cookie, csrf)
	if rr.Code != http.StatusOK {
		t.Fatalf("update: %d %s", rr.Code, rr.Body.String())
	}
	updated := decodeBody[struct {
		User service.User `json:"user"`
	}](t, rr)
	if updated.User.Role != "member" || updated.User.DisplayName != "New Bie 2" {
		t.Fatalf("unexpected updated user: %+v", updated.User)
	}

	// Reset the password; the target must be able to log in with it.
	rr = env.do(http.MethodPost, "/api/v1/users/"+strconv.FormatInt(created.User.ID, 10)+"/reset-password",
		gin.H{"new_password": "reset-password-1"}, cookie, csrf)
	if rr.Code != http.StatusNoContent {
		t.Fatalf("reset password: %d %s", rr.Code, rr.Body.String())
	}
	env.login("newbie", "reset-password-1")

	// Disable: login stops working.
	rr = env.do(http.MethodPost, "/api/v1/users/"+strconv.FormatInt(created.User.ID, 10)+"/disable", nil, cookie, csrf)
	if rr.Code != http.StatusOK {
		t.Fatalf("disable: %d %s", rr.Code, rr.Body.String())
	}
	disabled := decodeBody[struct {
		User service.User `json:"user"`
	}](t, rr)
	if !disabled.User.Disabled {
		t.Error("user should be disabled")
	}
	rr = env.do(http.MethodPost, "/api/v1/auth/login", gin.H{"username": "newbie", "password": "reset-password-1"}, nil, "")
	if rr.Code != http.StatusUnauthorized {
		t.Fatalf("disabled login: %d", rr.Code)
	}

	// Enable again.
	rr = env.do(http.MethodPost, "/api/v1/users/"+strconv.FormatInt(created.User.ID, 10)+"/enable", nil, cookie, csrf)
	if rr.Code != http.StatusOK {
		t.Fatalf("enable: %d", rr.Code)
	}
	env.login("newbie", "reset-password-1")

	// Unknown user and invalid id.
	rr = env.do(http.MethodPatch, "/api/v1/users/9999", gin.H{"display_name": "X", "role": "viewer"}, cookie, csrf)
	if rr.Code != http.StatusNotFound {
		t.Fatalf("unknown user: %d", rr.Code)
	}
	rr = env.do(http.MethodPatch, "/api/v1/users/abc", gin.H{"display_name": "X", "role": "viewer"}, cookie, csrf)
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("invalid id: %d", rr.Code)
	}
}

func TestNonAdminsCannotManageUsers(t *testing.T) {
	env := newTestEnv(t)
	team := env.addTeam("Development")
	env.addUser("lead1", testLeadPass, "lead", &team.ID)
	env.addUser("member1", testMemberPass, "member", &team.ID)
	env.addUser("viewer1", testViewerPass, "viewer", nil)

	for _, u := range []struct{ username, password string }{
		{"lead1", testLeadPass},
		{"member1", testMemberPass},
		{"viewer1", testViewerPass},
	} {
		cookie, csrf := env.login(u.username, u.password)
		rr := env.do(http.MethodGet, "/api/v1/users", nil, cookie, "")
		if rr.Code != http.StatusForbidden {
			t.Errorf("%s list users: %d", u.username, rr.Code)
		}
		rr = env.do(http.MethodPost, "/api/v1/users", gin.H{
			"username": "sneaky", "display_name": "Sneaky", "password": "sneaky-password", "role": "member", "team_id": team.ID,
		}, cookie, csrf)
		if rr.Code != http.StatusForbidden {
			t.Errorf("%s create user: %d", u.username, rr.Code)
		}
		rr = env.do(http.MethodPost, "/api/v1/teams", gin.H{"name": "Sneaky Team"}, cookie, csrf)
		if rr.Code != http.StatusForbidden {
			t.Errorf("%s create team: %d", u.username, rr.Code)
		}
	}
}

func TestLastAdminIsProtected(t *testing.T) {
	env := newTestEnv(t)
	team := env.addTeam("Development")
	admin := env.addUser("admin1", testAdminPass, "admin", nil)
	cookie, csrf := env.login("admin1", testAdminPass)
	id := strconv.FormatInt(admin.ID, 10)

	rr := env.do(http.MethodPatch, "/api/v1/users/"+id, gin.H{
		"display_name": "Admin", "role": "member", "team_id": team.ID,
	}, cookie, csrf)
	if rr.Code != http.StatusConflict {
		t.Fatalf("demote last admin: %d %s", rr.Code, rr.Body.String())
	}

	rr = env.do(http.MethodPost, "/api/v1/users/"+id+"/disable", nil, cookie, csrf)
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("disable self: %d", rr.Code)
	}

	// A second admin makes the demotion allowed.
	env.addUser("admin2", testAdminPass, "admin", nil)
	rr = env.do(http.MethodPatch, "/api/v1/users/"+id, gin.H{
		"display_name": "Admin", "role": "member", "team_id": team.ID,
	}, cookie, csrf)
	if rr.Code != http.StatusOK {
		t.Fatalf("demote with second admin: %d %s", rr.Code, rr.Body.String())
	}
}
