package httpapi

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/rzhbadhon/teamboard/internal/service"
)

type taskBody struct {
	Task service.Task `json:"task"`
}

// TestTaskLifecycleEndToEnd is the Phase 2 acceptance flow:
// lead assigns → member moves to Review → lead approves to Done.
func TestTaskLifecycleEndToEnd(t *testing.T) {
	env := newTestEnv(t)
	team := env.addTeam("Development")
	env.addUser("lead1", testLeadPass, "lead", &team.ID)
	member := env.addUser("member1", testMemberPass, "member", &team.ID)

	leadCookie, leadCSRF := env.login("lead1", testLeadPass)

	rr := env.do(http.MethodPost, "/api/v1/tasks", gin.H{
		"team_id": team.ID, "assignee_id": member.ID, "title": "Write the docs", "priority": "high",
	}, leadCookie, leadCSRF)
	if rr.Code != http.StatusCreated {
		t.Fatalf("create task: %d %s", rr.Code, rr.Body.String())
	}
	created := decodeBody[taskBody](t, rr)
	if created.Task.Status != "todo" || created.Task.AssigneeName != "Test member1" {
		t.Fatalf("unexpected task: %+v", created.Task)
	}
	taskURL := fmt.Sprintf("/api/v1/tasks/%d", created.Task.ID)

	memberCookie, memberCSRF := env.login("member1", testMemberPass)

	// My Week source: the member sees exactly this task.
	rr = env.do(http.MethodGet, "/api/v1/tasks", nil, memberCookie, "")
	if rr.Code != http.StatusOK {
		t.Fatalf("member list: %d", rr.Code)
	}
	list := decodeBody[struct {
		Tasks []service.Task `json:"tasks"`
	}](t, rr)
	if len(list.Tasks) != 1 || list.Tasks[0].ID != created.Task.ID {
		t.Fatalf("member tasks: %+v", list.Tasks)
	}

	// Member moves it to review.
	rr = env.do(http.MethodPost, taskURL+"/status", gin.H{"status": "review"}, memberCookie, memberCSRF)
	if rr.Code != http.StatusOK {
		t.Fatalf("member review: %d %s", rr.Code, rr.Body.String())
	}
	if got := decodeBody[taskBody](t, rr); got.Task.Status != "review" {
		t.Fatalf("status = %s", got.Task.Status)
	}

	// Member may not approve.
	rr = env.do(http.MethodPost, taskURL+"/approve", nil, memberCookie, memberCSRF)
	if rr.Code != http.StatusForbidden {
		t.Fatalf("member approve: %d", rr.Code)
	}

	// Lead approves.
	rr = env.do(http.MethodPost, taskURL+"/approve", nil, leadCookie, leadCSRF)
	if rr.Code != http.StatusOK {
		t.Fatalf("lead approve: %d %s", rr.Code, rr.Body.String())
	}
	approved := decodeBody[taskBody](t, rr)
	if approved.Task.Status != "done" || approved.Task.DoneAt == nil {
		t.Fatalf("approved task: %+v", approved.Task)
	}

	// Details include the full activity trail.
	rr = env.do(http.MethodGet, taskURL, nil, leadCookie, "")
	if rr.Code != http.StatusOK {
		t.Fatalf("details: %d", rr.Code)
	}
	details := decodeBody[struct {
		Task     service.Task       `json:"task"`
		Comments []service.Comment  `json:"comments"`
		Activity []service.Activity `json:"activity"`
	}](t, rr)
	if len(details.Activity) < 3 { // created + review + done
		t.Fatalf("activity entries = %d", len(details.Activity))
	}
}

func TestTaskPermissionsHTTP(t *testing.T) {
	env := newTestEnv(t)
	dev := env.addTeam("Development")
	ops := env.addTeam("Operations")
	env.addUser("lead1", testLeadPass, "lead", &dev.ID)
	env.addUser("leadops", testLeadPass, "lead", &ops.ID)
	member := env.addUser("member1", testMemberPass, "member", &dev.ID)
	env.addUser("member2", testMemberPass, "member", &dev.ID)
	env.addUser("viewer1", testViewerPass, "viewer", nil)

	leadCookie, leadCSRF := env.login("lead1", testLeadPass)
	memberCookie, memberCSRF := env.login("member1", testMemberPass)
	opsCookie, opsCSRF := env.login("leadops", testLeadPass)
	viewerCookie, viewerCSRF := env.login("viewer1", testViewerPass)

	create := func(cookie *http.Cookie, csrf string, body gin.H) int {
		rr := env.do(http.MethodPost, "/api/v1/tasks", body, cookie, csrf)
		res := rr.Result()
		_ = res.Body.Close()
		return res.StatusCode
	}
	base := gin.H{"team_id": dev.ID, "assignee_id": member.ID, "title": "Task"}

	// Only admins and the team's lead can create tasks.
	if status := create(memberCookie, memberCSRF, base); status != http.StatusForbidden {
		t.Errorf("member create: %d", status)
	}
	if status := create(viewerCookie, viewerCSRF, base); status != http.StatusForbidden {
		t.Errorf("viewer create: %d", status)
	}
	if status := create(opsCookie, opsCSRF, base); status != http.StatusForbidden {
		t.Errorf("other lead create: %d", status)
	}
	// Missing CSRF.
	rr := env.do(http.MethodPost, "/api/v1/tasks", base, leadCookie, "")
	if rr.Code != http.StatusForbidden || errorCode(t, rr) != "invalid_csrf_token" {
		t.Fatalf("missing csrf: %d", rr.Code)
	}
	rr = env.do(http.MethodPost, "/api/v1/tasks", base, leadCookie, leadCSRF)
	if rr.Code != http.StatusCreated {
		t.Fatalf("lead create: %d %s", rr.Code, rr.Body.String())
	}
	task := decodeBody[taskBody](t, rr)
	taskURL := fmt.Sprintf("/api/v1/tasks/%d", task.Task.ID)

	// Status rules over HTTP.
	if rr := env.do(http.MethodPost, taskURL+"/status", gin.H{"status": "done"}, memberCookie, memberCSRF); rr.Code != http.StatusForbidden {
		t.Errorf("member done: %d", rr.Code)
	}
	if rr := env.do(http.MethodPost, taskURL+"/status", gin.H{"status": "blocked"}, memberCookie, memberCSRF); rr.Code != http.StatusBadRequest {
		t.Errorf("blocked without reason: %d", rr.Code)
	}
	if rr := env.do(http.MethodPost, taskURL+"/status", gin.H{"status": "blocked", "blocked_reason": "Waiting on credentials"}, memberCookie, memberCSRF); rr.Code != http.StatusOK {
		t.Errorf("blocked with reason: %d", rr.Code)
	}
	if rr := env.do(http.MethodPost, taskURL+"/status", gin.H{"status": "doing"}, viewerCookie, viewerCSRF); rr.Code != http.StatusForbidden {
		t.Errorf("viewer status: %d", rr.Code)
	}
	if rr := env.do(http.MethodPost, taskURL+"/status", gin.H{"status": "doing"}, opsCookie, opsCSRF); rr.Code != http.StatusForbidden {
		t.Errorf("other lead status: %d", rr.Code)
	}

	// Editing and deleting follow the same team rules.
	patch := gin.H{"title": "Changed", "assignee_id": member.ID}
	if rr := env.do(http.MethodPatch, taskURL, patch, memberCookie, memberCSRF); rr.Code != http.StatusForbidden {
		t.Errorf("member patch: %d", rr.Code)
	}
	if rr := env.do(http.MethodPatch, taskURL, patch, opsCookie, opsCSRF); rr.Code != http.StatusForbidden {
		t.Errorf("other lead patch: %d", rr.Code)
	}
	if rr := env.do(http.MethodPatch, taskURL, patch, leadCookie, leadCSRF); rr.Code != http.StatusOK {
		t.Errorf("lead patch: %d", rr.Code)
	}
	if rr := env.do(http.MethodDelete, taskURL, nil, memberCookie, memberCSRF); rr.Code != http.StatusForbidden {
		t.Errorf("member delete: %d", rr.Code)
	}
	if rr := env.do(http.MethodDelete, taskURL, nil, leadCookie, leadCSRF); rr.Code != http.StatusNoContent {
		t.Errorf("lead delete: %d", rr.Code)
	}
	if rr := env.do(http.MethodGet, taskURL, nil, leadCookie, ""); rr.Code != http.StatusNotFound {
		t.Errorf("deleted task details: %d", rr.Code)
	}
	if rr := env.do(http.MethodGet, "/api/v1/tasks/abc", nil, leadCookie, ""); rr.Code != http.StatusBadRequest {
		t.Errorf("invalid id: %d", rr.Code)
	}
}

func TestTaskListFiltersAndComments(t *testing.T) {
	env := newTestEnv(t)
	team := env.addTeam("Development")
	env.addUser("lead1", testLeadPass, "lead", &team.ID)
	member := env.addUser("member1", testMemberPass, "member", &team.ID)
	member2 := env.addUser("member2", testMemberPass, "member", &team.ID)
	env.addUser("viewer1", testViewerPass, "viewer", nil)

	leadCookie, leadCSRF := env.login("lead1", testLeadPass)
	for _, in := range []gin.H{
		{"team_id": team.ID, "assignee_id": member.ID, "title": "First", "due_date": "2026-12-18"},
		{"team_id": team.ID, "assignee_id": member2.ID, "title": "Second"},
	} {
		if rr := env.do(http.MethodPost, "/api/v1/tasks", in, leadCookie, leadCSRF); rr.Code != http.StatusCreated {
			t.Fatalf("create: %d %s", rr.Code, rr.Body.String())
		}
	}

	list := func(query string) []service.Task {
		rr := env.do(http.MethodGet, "/api/v1/tasks"+query, nil, leadCookie, "")
		if rr.Code != http.StatusOK {
			t.Fatalf("list %q: %d %s", query, rr.Code, rr.Body.String())
		}
		return decodeBody[struct {
			Tasks []service.Task `json:"tasks"`
		}](t, rr).Tasks
	}
	if got := list(""); len(got) != 2 {
		t.Fatalf("unfiltered = %d", len(got))
	}
	if got := list(fmt.Sprintf("?assignee_id=%d", member2.ID)); len(got) != 1 || got[0].AssigneeID != member2.ID {
		t.Fatalf("assignee filter = %+v", got)
	}
	if got := list("?status=todo"); len(got) != 2 {
		t.Fatalf("status filter = %d", len(got))
	}
	if got := list("?week=2026-12-14"); len(got) != 2 {
		t.Fatalf("week filter = %d", len(got))
	}
	if rr := env.do(http.MethodGet, "/api/v1/tasks?team_id=nope", nil, leadCookie, ""); rr.Code != http.StatusBadRequest {
		t.Errorf("bad team_id: %d", rr.Code)
	}

	// Comments: the viewer can comment on any task, then details show it.
	tasks := list("")
	viewerCookie, viewerCSRF := env.login("viewer1", testViewerPass)
	rr := env.do(http.MethodPost, fmt.Sprintf("/api/v1/tasks/%d/comments", tasks[0].ID),
		gin.H{"body": "Nice work"}, viewerCookie, viewerCSRF)
	if rr.Code != http.StatusCreated {
		t.Fatalf("viewer comment: %d %s", rr.Code, rr.Body.String())
	}
	rr = env.do(http.MethodGet, fmt.Sprintf("/api/v1/tasks/%d", tasks[0].ID), nil, leadCookie, "")
	details := decodeBody[struct {
		Comments []service.Comment `json:"comments"`
	}](t, rr)
	if len(details.Comments) != 1 || details.Comments[0].AuthorName != "Test viewer1" {
		t.Fatalf("comments = %+v", details.Comments)
	}
}
