package httpapi

import (
	"net/http"
	"strconv"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestAdminManagesTeams(t *testing.T) {
	env := newTestEnv(t)
	env.addUser("admin1", testAdminPass, "admin", nil)
	cookie, csrf := env.login("admin1", testAdminPass)

	rr := env.do(http.MethodPost, "/api/v1/teams", gin.H{"name": "Operations"}, cookie, csrf)
	if rr.Code != http.StatusCreated {
		t.Fatalf("create team: %d %s", rr.Code, rr.Body.String())
	}
	team := decodeBody[struct {
		Team struct {
			ID   int64  `json:"id"`
			Name string `json:"name"`
		} `json:"team"`
	}](t, rr)

	rr = env.do(http.MethodPost, "/api/v1/teams", gin.H{"name": "Operations"}, cookie, csrf)
	if rr.Code != http.StatusConflict {
		t.Fatalf("duplicate team: %d", rr.Code)
	}
	rr = env.do(http.MethodPost, "/api/v1/teams", gin.H{"name": "   "}, cookie, csrf)
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("empty team name: %d", rr.Code)
	}

	rr = env.do(http.MethodPatch, "/api/v1/teams/"+strconv.FormatInt(team.Team.ID, 10), gin.H{"name": "Ops"}, cookie, csrf)
	if rr.Code != http.StatusOK {
		t.Fatalf("rename: %d %s", rr.Code, rr.Body.String())
	}
	rr = env.do(http.MethodPatch, "/api/v1/teams/9999", gin.H{"name": "Ghost"}, cookie, csrf)
	if rr.Code != http.StatusNotFound {
		t.Fatalf("rename unknown: %d", rr.Code)
	}
}

func TestTeamVisibility(t *testing.T) {
	env := newTestEnv(t)
	dev := env.addTeam("Development")
	env.addTeam("Interns")
	env.addUser("admin1", testAdminPass, "admin", nil)
	env.addUser("lead1", testLeadPass, "lead", &dev.ID)
	env.addUser("member1", testMemberPass, "member", &dev.ID)
	env.addUser("viewer1", testViewerPass, "viewer", nil)

	cases := []struct {
		username string
		password string
		want     int
	}{
		{"admin1", testAdminPass, 2},
		{"viewer1", testViewerPass, 2},
		{"lead1", testLeadPass, 1},
		{"member1", testMemberPass, 1},
	}
	for _, c := range cases {
		cookie, _ := env.login(c.username, c.password)
		rr := env.do(http.MethodGet, "/api/v1/teams", nil, cookie, "")
		if rr.Code != http.StatusOK {
			t.Fatalf("%s teams: %d", c.username, rr.Code)
		}
		body := decodeBody[struct {
			Teams []struct {
				Name string `json:"name"`
			} `json:"teams"`
		}](t, rr)
		if len(body.Teams) != c.want {
			t.Errorf("%s sees %d teams, want %d", c.username, len(body.Teams), c.want)
		}
		if c.username == "lead1" && body.Teams[0].Name != "Development" {
			t.Errorf("lead should only see own team, got %q", body.Teams[0].Name)
		}
	}
}
