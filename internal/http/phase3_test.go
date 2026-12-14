package httpapi

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/rzhbadhon/teamboard/internal/service"
)

type dashboardBody struct {
	WeekStart string `json:"week_start"`
	Totals    struct {
		Done       int `json:"done"`
		InProgress int `json:"in_progress"`
		Blocked    int `json:"blocked"`
		Overdue    int `json:"overdue"`
	} `json:"totals"`
	NeedsAttention []service.Task `json:"needs_attention"`
}

func TestDashboardHTTP(t *testing.T) {
	env := newTestEnv(t)
	team := env.addTeam("Development")
	env.addUser("lead1", testLeadPass, "lead", &team.ID)
	member := env.addUser("member1", testMemberPass, "member", &team.ID)
	env.addUser("viewer1", testViewerPass, "viewer", nil)
	env.addUser("admin1", testAdminPass, "admin", nil)

	leadCookie, leadCSRF := env.login("lead1", testLeadPass)
	memberCookie, memberCSRF := env.login("member1", testMemberPass)

	createTask := func(title string, due string) int64 {
		body := gin.H{"team_id": team.ID, "assignee_id": member.ID, "title": title}
		if due != "" {
			body["due_date"] = due
		}
		rr := env.do(http.MethodPost, "/api/v1/tasks", body, leadCookie, leadCSRF)
		if rr.Code != http.StatusCreated {
			t.Fatalf("create task: %d %s", rr.Code, rr.Body.String())
		}
		return decodeBody[taskBody](t, rr).Task.ID
	}

	overdueID := createTask("Overdue", "2026-12-01")
	doingID := createTask("Doing", "")
	blockedID := createTask("Blocked", "")
	reviewID := createTask("Review", "")
	_ = overdueID

	move := func(id int64, status string, reason string) {
		rr := env.do(http.MethodPost, fmt.Sprintf("/api/v1/tasks/%d/status", id),
			gin.H{"status": status, "blocked_reason": reason}, memberCookie, memberCSRF)
		if rr.Code != http.StatusOK {
			t.Fatalf("move %d to %s: %d %s", id, status, rr.Code, rr.Body.String())
		}
	}
	move(doingID, "doing", "")
	move(blockedID, "blocked", "Waiting on credentials")
	move(reviewID, "review", "")

	viewerCookie, _ := env.login("viewer1", testViewerPass)

	rr := env.do(http.MethodGet, "/api/v1/dashboard", nil, viewerCookie, "")
	if rr.Code != http.StatusOK {
		t.Fatalf("dashboard: %d %s", rr.Code, rr.Body.String())
	}
	dashboard := decodeBody[dashboardBody](t, rr)
	if dashboard.WeekStart == "" {
		t.Fatal("week_start missing")
	}
	if dashboard.Totals.Done != 0 || dashboard.Totals.InProgress != 2 || dashboard.Totals.Blocked != 1 || dashboard.Totals.Overdue != 1 {
		t.Fatalf("unexpected totals: %+v", dashboard.Totals)
	}
	if len(dashboard.NeedsAttention) != 2 { // blocked + overdue
		t.Fatalf("needs attention = %d", len(dashboard.NeedsAttention))
	}

	// Every dashboard number equals its filtered task list over HTTP.
	check := map[string]int{
		"done":        dashboard.Totals.Done,
		"in_progress": dashboard.Totals.InProgress,
		"blocked":     dashboard.Totals.Blocked,
		"overdue":     dashboard.Totals.Overdue,
	}
	for bucket, want := range check {
		rr := env.do(http.MethodGet, "/api/v1/tasks?week="+dashboard.WeekStart+"&bucket="+bucket, nil, viewerCookie, "")
		if rr.Code != http.StatusOK {
			t.Fatalf("tasks %s: %d", bucket, rr.Code)
		}
		got := len(decodeBody[struct {
			Tasks []service.Task `json:"tasks"`
		}](t, rr).Tasks)
		if got != want {
			t.Errorf("bucket %s: dashboard %d, list %d", bucket, want, got)
		}
	}

	// Only admin and viewer may see the dashboard.
	rr = env.do(http.MethodGet, "/api/v1/dashboard", nil, leadCookie, "")
	if rr.Code != http.StatusForbidden {
		t.Errorf("lead dashboard: %d", rr.Code)
	}
	adminCookie, _ := env.login("admin1", testAdminPass)
	rr = env.do(http.MethodGet, "/api/v1/dashboard", nil, adminCookie, "")
	if rr.Code != http.StatusOK {
		t.Errorf("admin dashboard: %d", rr.Code)
	}
}

func TestAnnouncementsHTTP(t *testing.T) {
	env := newTestEnv(t)
	team := env.addTeam("Development")
	env.addUser("lead1", testLeadPass, "lead", &team.ID)
	env.addUser("member1", testMemberPass, "member", &team.ID)
	env.addUser("viewer1", testViewerPass, "viewer", nil)

	viewerCookie, viewerCSRF := env.login("viewer1", testViewerPass)
	memberCookie, memberCSRF := env.login("member1", testMemberPass)
	leadCookie, leadCSRF := env.login("lead1", testLeadPass)

	rr := env.do(http.MethodPost, "/api/v1/announcements", gin.H{
		"title": "Quarterly update", "body": "Good numbers", "audience": "everyone",
	}, viewerCookie, viewerCSRF)
	if rr.Code != http.StatusCreated {
		t.Fatalf("viewer post: %d %s", rr.Code, rr.Body.String())
	}
	announcement := decodeBody[struct {
		Announcement service.Announcement `json:"announcement"`
	}](t, rr)

	// Members read it and mark it seen.
	rr = env.do(http.MethodGet, "/api/v1/announcements", nil, memberCookie, "")
	if rr.Code != http.StatusOK {
		t.Fatalf("member list: %d", rr.Code)
	}
	list := decodeBody[struct {
		Announcements []service.Announcement `json:"announcements"`
	}](t, rr)
	if len(list.Announcements) != 1 || list.Announcements[0].SeenBy != 0 || list.Announcements[0].SeenByMe {
		t.Fatalf("unexpected list: %+v", list.Announcements)
	}
	readURL := fmt.Sprintf("/api/v1/announcements/%d/read", announcement.Announcement.ID)
	rr = env.do(http.MethodPost, readURL, nil, memberCookie, memberCSRF)
	if rr.Code != http.StatusNoContent {
		t.Fatalf("mark read: %d %s", rr.Code, rr.Body.String())
	}
	rr = env.do(http.MethodGet, "/api/v1/announcements", nil, viewerCookie, "")
	list = decodeBody[struct {
		Announcements []service.Announcement `json:"announcements"`
	}](t, rr)
	if list.Announcements[0].SeenBy != 1 {
		t.Fatalf("seen_by = %d", list.Announcements[0].SeenBy)
	}

	// CSRF is required on writes.
	rr = env.do(http.MethodPost, "/api/v1/announcements", gin.H{
		"title": "No csrf", "body": "x", "audience": "everyone",
	}, viewerCookie, "")
	if rr.Code != http.StatusForbidden || errorCode(t, rr) != "invalid_csrf_token" {
		t.Fatalf("missing csrf: %d", rr.Code)
	}

	// Roles: member never posts; lead posts to own team only; viewer cannot
	// post a team announcement.
	rr = env.do(http.MethodPost, "/api/v1/announcements", gin.H{
		"title": "Member", "body": "x", "audience": "everyone",
	}, memberCookie, memberCSRF)
	if rr.Code != http.StatusForbidden {
		t.Errorf("member post: %d", rr.Code)
	}
	rr = env.do(http.MethodPost, "/api/v1/announcements", gin.H{
		"title": "Team update", "body": "Standup moved", "audience": "team", "team_id": team.ID,
	}, leadCookie, leadCSRF)
	if rr.Code != http.StatusCreated {
		t.Errorf("lead team post: %d %s", rr.Code, rr.Body.String())
	}
	rr = env.do(http.MethodPost, "/api/v1/announcements", gin.H{
		"title": "Team", "body": "x", "audience": "team", "team_id": team.ID,
	}, viewerCookie, viewerCSRF)
	if rr.Code != http.StatusForbidden {
		t.Errorf("viewer team post: %d", rr.Code)
	}

	// Validation and unknown ids.
	rr = env.do(http.MethodPost, "/api/v1/announcements", gin.H{
		"title": "", "body": "x", "audience": "everyone",
	}, viewerCookie, viewerCSRF)
	if rr.Code != http.StatusBadRequest {
		t.Errorf("empty title: %d", rr.Code)
	}
	rr = env.do(http.MethodPost, "/api/v1/announcements/9999/read", nil, viewerCookie, viewerCSRF)
	if rr.Code != http.StatusNotFound {
		t.Errorf("unknown announcement: %d", rr.Code)
	}
}

func TestNotificationsHTTP(t *testing.T) {
	env := newTestEnv(t)
	team := env.addTeam("Development")
	env.addUser("lead1", testLeadPass, "lead", &team.ID)
	member := env.addUser("member1", testMemberPass, "member", &team.ID)

	leadCookie, leadCSRF := env.login("lead1", testLeadPass)
	memberCookie, memberCSRF := env.login("member1", testMemberPass)

	rr := env.do(http.MethodPost, "/api/v1/tasks", gin.H{
		"team_id": team.ID, "assignee_id": member.ID, "title": "Please do this",
	}, leadCookie, leadCSRF)
	if rr.Code != http.StatusCreated {
		t.Fatalf("create task: %d", rr.Code)
	}

	rr = env.do(http.MethodGet, "/api/v1/notifications", nil, memberCookie, "")
	if rr.Code != http.StatusOK {
		t.Fatalf("notifications: %d", rr.Code)
	}
	view := decodeBody[service.NotificationsView](t, rr)
	if view.UnreadCount != 1 || len(view.Notifications) != 1 {
		t.Fatalf("unexpected notifications: %+v", view)
	}
	notificationID := view.Notifications[0].ID

	// CSRF required.
	readURL := fmt.Sprintf("/api/v1/notifications/%d/read", notificationID)
	rr = env.do(http.MethodPost, readURL, nil, memberCookie, "")
	if rr.Code != http.StatusForbidden {
		t.Fatalf("missing csrf: %d", rr.Code)
	}
	// Other users cannot mark it read.
	rr = env.do(http.MethodPost, readURL, nil, leadCookie, leadCSRF)
	if rr.Code != http.StatusNotFound {
		t.Fatalf("foreign notification: %d", rr.Code)
	}
	// Owner can.
	rr = env.do(http.MethodPost, readURL, nil, memberCookie, memberCSRF)
	if rr.Code != http.StatusNoContent {
		t.Fatalf("mark read: %d %s", rr.Code, rr.Body.String())
	}
	rr = env.do(http.MethodGet, "/api/v1/notifications", nil, memberCookie, "")
	if view := decodeBody[service.NotificationsView](t, rr); view.UnreadCount != 0 {
		t.Fatalf("unread after read = %d", view.UnreadCount)
	}

	// A comment creates another one; mark-all clears it.
	rr = env.do(http.MethodPost, fmt.Sprintf("/api/v1/tasks/%d/comments", 1), gin.H{"body": "any update?"}, leadCookie, leadCSRF)
	if rr.Code != http.StatusCreated {
		t.Fatalf("comment: %d", rr.Code)
	}
	rr = env.do(http.MethodPost, "/api/v1/notifications/read-all", nil, memberCookie, memberCSRF)
	if rr.Code != http.StatusNoContent {
		t.Fatalf("read all: %d", rr.Code)
	}
	rr = env.do(http.MethodGet, "/api/v1/notifications", nil, memberCookie, "")
	if view := decodeBody[service.NotificationsView](t, rr); view.UnreadCount != 0 {
		t.Fatalf("unread after read-all = %d", view.UnreadCount)
	}
}
