package service

import (
	"context"
	"testing"
	"time"
)

type taskFixture struct {
	s       *Services
	admin   User
	lead    User
	leadOps User
	member  User
	member2 User
	viewer  User
	devTeam int64
	opsTeam int64
	now     time.Time
}

func newTaskFixture(t *testing.T) *taskFixture {
	t.Helper()
	s := newTestServices(t)
	ctx := context.Background()
	now := time.Date(2026, 12, 14, 10, 0, 0, 0, time.UTC) // a Monday
	s.Now = func() time.Time { return now }

	admin, err := s.EnsureFirstAdmin(ctx, "root", "Root Admin", "root-password-1")
	if err != nil {
		t.Fatal(err)
	}
	dev, err := s.CreateTeam(ctx, admin, "Development")
	if err != nil {
		t.Fatal(err)
	}
	ops, err := s.CreateTeam(ctx, admin, "Operations")
	if err != nil {
		t.Fatal(err)
	}
	mk := func(username, role string, teamID *int64) User {
		u, err := s.CreateUser(ctx, admin, CreateUserInput{
			Username: username, DisplayName: "Test " + username, Password: "long-password-1", Role: role, TeamID: teamID,
		})
		if err != nil {
			t.Fatalf("create %s: %v", username, err)
		}
		return u
	}
	return &taskFixture{
		s:       s,
		admin:   admin,
		lead:    mk("lead", "lead", &dev.ID),
		leadOps: mk("leadops", "lead", &ops.ID),
		member:  mk("member", "member", &dev.ID),
		member2: mk("member2", "member", &dev.ID),
		viewer:  mk("viewer", "viewer", nil),
		devTeam: dev.ID,
		opsTeam: ops.ID,
		now:     now,
	}
}

func (f *taskFixture) create(t *testing.T, actor User, teamID, assigneeID int64, title string, due *string) Task {
	t.Helper()
	task, err := f.s.CreateTask(context.Background(), actor, CreateTaskInput{
		TeamID: teamID, AssigneeID: assigneeID, Title: title, Priority: "normal", DueDate: due,
	})
	if err != nil {
		t.Fatalf("create task %q: %v", title, err)
	}
	return task
}

func str(s string) *string { return &s }

func TestCreateTaskPermissions(t *testing.T) {
	f := newTaskFixture(t)
	ctx := context.Background()

	task := f.create(t, f.lead, f.devTeam, f.member.ID, "Build login", nil)
	if task.Status != "todo" || task.TeamName != "Development" || task.AssigneeName != "Test member" {
		t.Fatalf("unexpected task: %+v", task)
	}
	// Monday Dec 14 belongs to the week starting Sunday Dec 13.
	if task.WeekStart != "2026-12-13" {
		t.Fatalf("week start = %s", task.WeekStart)
	}

	// A task due next week belongs to that week.
	next := f.create(t, f.lead, f.devTeam, f.member.ID, "Next week task", str("2026-12-22"))
	if next.WeekStart != "2026-12-20" {
		t.Fatalf("next week start = %s", next.WeekStart)
	}
	// A task due in the past is overdue.
	overdue := f.create(t, f.lead, f.devTeam, f.member.ID, "Late task", str("2026-12-10"))
	if !overdue.Overdue {
		t.Fatal("task due in the past should be overdue")
	}

	// Forbidden actors.
	checks := []struct {
		name  string
		actor User
		team  int64
	}{
		{"lead other team", f.lead, f.opsTeam},
		{"member", f.member, f.devTeam},
		{"viewer", f.viewer, f.devTeam},
	}
	for _, c := range checks {
		if _, err := f.s.CreateTask(ctx, c.actor, CreateTaskInput{TeamID: c.team, AssigneeID: f.member.ID, Title: "Nope"}); err == nil {
			t.Errorf("%s: expected forbidden", c.name)
		}
	}

	// Admin can create in any team.
	if _, err := f.s.CreateTask(ctx, f.admin, CreateTaskInput{TeamID: f.opsTeam, AssigneeID: f.leadOps.ID, Title: "Ops task"}); err != nil {
		t.Fatalf("admin create: %v", err)
	}

	// Assignee must belong to the task's team.
	if _, err := f.s.CreateTask(ctx, f.admin, CreateTaskInput{TeamID: f.devTeam, AssigneeID: f.leadOps.ID, Title: "Wrong team"}); err == nil {
		t.Error("assignee from another team should be rejected")
	}
	// Admin has no team, so cannot be an assignee.
	if _, err := f.s.CreateTask(ctx, f.admin, CreateTaskInput{TeamID: f.devTeam, AssigneeID: f.admin.ID, Title: "Admin assignee"}); err == nil {
		t.Error("admin should not be assignable")
	}

	// Validation.
	bad := []CreateTaskInput{
		{TeamID: f.devTeam, AssigneeID: f.member.ID, Title: "  "},
		{TeamID: f.devTeam, AssigneeID: f.member.ID, Title: "Bad priority", Priority: "urgent"},
		{TeamID: f.devTeam, AssigneeID: f.member.ID, Title: "Bad date", DueDate: str("14-12-2026")},
		{TeamID: f.devTeam, AssigneeID: f.member.ID, Title: "Bad desc", Description: string(make([]rune, maxDescLength+1))},
	}
	for _, in := range bad {
		if _, err := f.s.CreateTask(ctx, f.admin, in); err == nil {
			t.Errorf("expected validation error for %+v", in)
		}
	}
	if _, err := f.s.CreateTask(ctx, f.admin, CreateTaskInput{TeamID: 9999, AssigneeID: f.member.ID, Title: "No team"}); err == nil {
		t.Error("unknown team should be rejected")
	}
}

func TestChangeTaskStatusRules(t *testing.T) {
	f := newTaskFixture(t)
	ctx := context.Background()
	task := f.create(t, f.lead, f.devTeam, f.member.ID, "Status task", nil)

	// Member can move own task forward.
	if _, err := f.s.ChangeTaskStatus(ctx, f.member, task.ID, "doing", ""); err != nil {
		t.Fatalf("member doing: %v", err)
	}
	// Member cannot set done.
	if _, err := f.s.ChangeTaskStatus(ctx, f.member, task.ID, "done", ""); err == nil {
		t.Fatal("member must not set done")
	}
	// Lead cannot set done directly either; approval is the way.
	if _, err := f.s.ChangeTaskStatus(ctx, f.lead, task.ID, "done", ""); err == nil {
		t.Fatal("status endpoint must refuse done")
	}
	// Blocked requires a reason.
	if _, err := f.s.ChangeTaskStatus(ctx, f.member, task.ID, "blocked", "  "); err == nil {
		t.Fatal("blocked without reason must fail")
	}
	blocked, err := f.s.ChangeTaskStatus(ctx, f.member, task.ID, "blocked", "Waiting for API access")
	if err != nil || blocked.BlockedReason != "Waiting for API access" {
		t.Fatalf("blocked: %v %+v", err, blocked)
	}
	// Leaving blocked clears the reason.
	review, err := f.s.ChangeTaskStatus(ctx, f.member, task.ID, "review", "")
	if err != nil || review.BlockedReason != "" {
		t.Fatalf("review: %v %+v", err, review)
	}

	// Member and viewer cannot approve; other team's lead cannot either.
	for _, actor := range []User{f.member, f.viewer, f.leadOps} {
		if _, err := f.s.ApproveTask(ctx, actor, task.ID); err == nil {
			t.Errorf("%s must not approve", actor.Username)
		}
	}
	// Member cannot change another member's task.
	other := f.create(t, f.lead, f.devTeam, f.member2.ID, "Other task", nil)
	if _, err := f.s.ChangeTaskStatus(ctx, f.member, other.ID, "doing", ""); err == nil {
		t.Error("member must not change another member's task")
	}
	// Unknown status.
	if _, err := f.s.ChangeTaskStatus(ctx, f.lead, task.ID, "shipped", ""); err == nil {
		t.Error("unknown status should fail")
	}
	// Reopening is for leads/admins only.
	done, err := f.s.ApproveTask(ctx, f.lead, task.ID)
	if err != nil || done.Status != "done" || done.DoneAt == nil {
		t.Fatalf("approve: %v %+v", err, done)
	}
	if _, err := f.s.ApproveTask(ctx, f.lead, task.ID); err == nil {
		t.Error("approving a non-review task should fail")
	}
	if _, err := f.s.ChangeTaskStatus(ctx, f.member, task.ID, "doing", ""); err == nil {
		t.Error("member must not reopen a done task")
	}
	if _, err := f.s.ChangeTaskStatus(ctx, f.lead, task.ID, "doing", ""); err != nil {
		t.Fatalf("lead reopen: %v", err)
	}
	// Unknown task.
	if _, err := f.s.ChangeTaskStatus(ctx, f.lead, 9999, "doing", ""); err == nil {
		t.Error("unknown task should fail")
	}
}

func TestUpdateAndDeleteTask(t *testing.T) {
	f := newTaskFixture(t)
	ctx := context.Background()
	task := f.create(t, f.lead, f.devTeam, f.member.ID, "Original", nil)

	updated, err := f.s.UpdateTask(ctx, f.lead, task.ID, UpdateTaskInput{
		Title: "Renamed", Description: "More detail", Priority: "high", AssigneeID: f.member2.ID, DueDate: str("2026-12-18"),
	})
	if err != nil {
		t.Fatalf("update: %v", err)
	}
	if updated.Title != "Renamed" || updated.AssigneeID != f.member2.ID || updated.Priority != "high" || updated.WeekStart != "2026-12-13" {
		t.Fatalf("unexpected update: %+v", updated)
	}

	details, err := f.s.GetTaskDetails(ctx, f.lead, task.ID)
	if err != nil {
		t.Fatal(err)
	}
	// created + title + description + priority + assignee + due date
	if len(details.Activity) != 6 {
		t.Fatalf("activity entries = %d, want 6: %+v", len(details.Activity), details.Activity)
	}
	foundAssign := false
	for _, a := range details.Activity {
		if a.Action == "assigned" && a.OldValue == "Test member" && a.NewValue == "Test member2" {
			foundAssign = true
		}
	}
	if !foundAssign {
		t.Error("assignment activity missing")
	}

	// Forbidden edits.
	for _, actor := range []User{f.member, f.viewer, f.leadOps} {
		if _, err := f.s.UpdateTask(ctx, actor, task.ID, UpdateTaskInput{Title: "Hack", AssigneeID: f.member.ID}); err == nil {
			t.Errorf("%s must not edit the task", actor.Username)
		}
	}
	// Invalid assignee / title.
	if _, err := f.s.UpdateTask(ctx, f.lead, task.ID, UpdateTaskInput{Title: "X", AssigneeID: f.leadOps.ID}); err == nil {
		t.Error("cross-team assignee should fail")
	}
	if _, err := f.s.UpdateTask(ctx, f.lead, task.ID, UpdateTaskInput{Title: " ", AssigneeID: f.member.ID}); err == nil {
		t.Error("empty title should fail")
	}
	if _, err := f.s.UpdateTask(ctx, f.lead, 9999, UpdateTaskInput{Title: "X", AssigneeID: f.member.ID}); err == nil {
		t.Error("unknown task should fail")
	}

	// Delete.
	if err := f.s.DeleteTask(ctx, f.member, task.ID); err == nil {
		t.Error("member must not delete")
	}
	if err := f.s.DeleteTask(ctx, f.lead, task.ID); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if _, err := f.s.GetTaskDetails(ctx, f.lead, task.ID); err == nil {
		t.Error("deleted task should be gone")
	}
	if err := f.s.DeleteTask(ctx, f.lead, task.ID); err == nil {
		t.Error("deleting twice should fail")
	}
}

func TestTaskVisibilityAndCarryOver(t *testing.T) {
	f := newTaskFixture(t)
	ctx := context.Background()

	mine := f.create(t, f.lead, f.devTeam, f.member.ID, "Mine", nil)
	other := f.create(t, f.lead, f.devTeam, f.member2.ID, "Other", nil)
	ops := f.create(t, f.leadOps, f.opsTeam, f.leadOps.ID, "Ops", nil)

	// Member sees only own tasks.
	list, err := f.s.ListTasks(ctx, f.member, TaskFilter{})
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 1 || list[0].ID != mine.ID {
		t.Fatalf("member list = %+v", list)
	}
	// Lead sees own team only.
	list, err = f.s.ListTasks(ctx, f.lead, TaskFilter{})
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 2 {
		t.Fatalf("lead sees %d tasks", len(list))
	}
	for _, task := range list {
		if task.TeamID != f.devTeam {
			t.Errorf("lead saw task from team %d", task.TeamID)
		}
	}
	// Viewer and admin see everything.
	for _, actor := range []User{f.viewer, f.admin} {
		list, err = f.s.ListTasks(ctx, actor, TaskFilter{})
		if err != nil {
			t.Fatal(err)
		}
		if len(list) != 3 {
			t.Errorf("%s sees %d tasks", actor.Username, len(list))
		}
	}
	// Admin filters.
	list, _ = f.s.ListTasks(ctx, f.admin, TaskFilter{TeamID: &f.opsTeam})
	if len(list) != 1 || list[0].ID != ops.ID {
		t.Errorf("team filter = %+v", list)
	}
	list, _ = f.s.ListTasks(ctx, f.admin, TaskFilter{AssigneeID: &f.member2.ID})
	if len(list) != 1 || list[0].ID != other.ID {
		t.Errorf("assignee filter = %+v", list)
	}
	list, _ = f.s.ListTasks(ctx, f.admin, TaskFilter{Status: "todo"})
	if len(list) != 3 {
		t.Errorf("status filter = %d", len(list))
	}
	if _, err := f.s.ListTasks(ctx, f.admin, TaskFilter{Status: "nope"}); err == nil {
		t.Error("invalid status filter should fail")
	}
	if _, err := f.s.ListTasks(ctx, f.admin, TaskFilter{WeekDate: "not-a-date"}); err == nil {
		t.Error("invalid week filter should fail")
	}

	// Carry-over: an unfinished task from last week appears this week...
	lastWeek := f.create(t, f.lead, f.devTeam, f.member.ID, "Carried over", str("2026-12-09"))
	if lastWeek.WeekStart != "2026-12-06" {
		t.Fatalf("last week start = %s", lastWeek.WeekStart)
	}
	list, _ = f.s.ListTasks(ctx, f.member, TaskFilter{})
	found := false
	for _, task := range list {
		if task.ID == lastWeek.ID {
			found = true
		}
	}
	if !found {
		t.Error("unfinished task from last week should carry over")
	}
	// ...but a finished one does not.
	if _, err := f.s.ChangeTaskStatus(ctx, f.member, lastWeek.ID, "review", ""); err != nil {
		t.Fatal(err)
	}
	if _, err := f.s.ApproveTask(ctx, f.lead, lastWeek.ID); err != nil {
		t.Fatal(err)
	}
	list, _ = f.s.ListTasks(ctx, f.member, TaskFilter{})
	for _, task := range list {
		if task.ID == lastWeek.ID {
			t.Error("done task from last week must not carry over")
		}
	}
}

func TestTaskDetailsAndComments(t *testing.T) {
	f := newTaskFixture(t)
	ctx := context.Background()
	task := f.create(t, f.lead, f.devTeam, f.member.ID, "Commentable", nil)

	// Member can see own task, not another's.
	other := f.create(t, f.lead, f.devTeam, f.member2.ID, "Not mine", nil)
	if _, err := f.s.GetTaskDetails(ctx, f.member, task.ID); err != nil {
		t.Fatalf("member details: %v", err)
	}
	if _, err := f.s.GetTaskDetails(ctx, f.member, other.ID); err == nil {
		t.Error("member must not see another's task")
	}
	if _, err := f.s.GetTaskDetails(ctx, f.viewer, other.ID); err != nil {
		t.Errorf("viewer should see any task: %v", err)
	}
	if _, err := f.s.GetTaskDetails(ctx, f.lead, 9999); err == nil {
		t.Error("unknown task should fail")
	}

	// Comments: viewer can comment anywhere, member only on own task.
	if _, err := f.s.AddComment(ctx, f.viewer, other.ID, "Looks good"); err != nil {
		t.Fatalf("viewer comment: %v", err)
	}
	if _, err := f.s.AddComment(ctx, f.member, other.ID, "Nope"); err == nil {
		t.Error("member must not comment on another's task")
	}
	comment, err := f.s.AddComment(ctx, f.member, task.ID, "  Working on it  ")
	if err != nil || comment.Body != "Working on it" || comment.AuthorName != "Test member" {
		t.Fatalf("member comment: %v %+v", err, comment)
	}
	if _, err := f.s.AddComment(ctx, f.member, task.ID, "   "); err == nil {
		t.Error("empty comment should fail")
	}
	if _, err := f.s.AddComment(ctx, f.member, 9999, "x"); err == nil {
		t.Error("comment on unknown task should fail")
	}

	details, err := f.s.GetTaskDetails(ctx, f.lead, task.ID)
	if err != nil || len(details.Comments) != 1 {
		t.Fatalf("details comments: %v %+v", err, details.Comments)
	}
}

func TestListPeopleScopes(t *testing.T) {
	f := newTaskFixture(t)
	ctx := context.Background()

	people, err := f.s.ListPeople(ctx, f.admin)
	if err != nil || len(people) != 6 {
		t.Fatalf("admin people: %v %d", err, len(people))
	}
	people, err = f.s.ListPeople(ctx, f.lead)
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range people {
		if p.TeamID == nil || *p.TeamID != f.devTeam {
			t.Errorf("lead saw person outside their team: %+v", p)
		}
	}
	people, err = f.s.ListPeople(ctx, f.viewer)
	if err != nil || len(people) != 6 {
		t.Fatalf("viewer people: %v %d", err, len(people))
	}
}
