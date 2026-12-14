package policy

import "testing"

func ptr(v int64) *int64 { return &v }

func actors() map[Role]Actor {
	return map[Role]Actor{
		RoleAdmin:  {UserID: 1, Role: RoleAdmin},
		RoleLead:   {UserID: 2, Role: RoleLead, TeamID: ptr(10)},
		RoleMember: {UserID: 3, Role: RoleMember, TeamID: ptr(10)},
		RoleViewer: {UserID: 4, Role: RoleViewer},
	}
}

func TestValidRole(t *testing.T) {
	for _, r := range Roles {
		if !ValidRole(string(r)) {
			t.Fatalf("%s should be valid", r)
		}
	}
	if ValidRole("owner") || ValidRole("") {
		t.Fatal("unknown roles must be invalid")
	}
}

func TestManageUsersAndTeams(t *testing.T) {
	// Row: Manage users and teams.
	want := map[Role]bool{RoleAdmin: true, RoleLead: false, RoleMember: false, RoleViewer: false}
	for role, actor := range actors() {
		if got := actor.CanManageUsers(); got != want[role] {
			t.Errorf("%s CanManageUsers = %v", role, got)
		}
		if got := actor.CanManageTeams(); got != want[role] {
			t.Errorf("%s CanManageTeams = %v", role, got)
		}
	}
}

func TestCanViewTeam(t *testing.T) {
	cases := []struct {
		role   Role
		teamID int64
		want   bool
	}{
		{RoleAdmin, 10, true}, {RoleAdmin, 99, true},
		{RoleViewer, 10, true}, {RoleViewer, 99, true},
		{RoleLead, 10, true}, {RoleLead, 99, false},
		{RoleMember, 10, true}, {RoleMember, 99, false},
	}
	for _, c := range cases {
		if got := actors()[c.role].CanViewTeam(c.teamID); got != c.want {
			t.Errorf("%s CanViewTeam(%d) = %v, want %v", c.role, c.teamID, got, c.want)
		}
	}
}

func TestCanViewDashboard(t *testing.T) {
	want := map[Role]bool{RoleAdmin: true, RoleViewer: true, RoleLead: false, RoleMember: false}
	for role, actor := range actors() {
		if got := actor.CanViewDashboard(); got != want[role] {
			t.Errorf("%s CanViewDashboard = %v, want %v", role, got, want[role])
		}
	}
}

func TestCanCreateTask(t *testing.T) {
	// Row: Create / edit / assign / delete tasks.
	cases := []struct {
		role   Role
		teamID int64
		want   bool
	}{
		{RoleAdmin, 10, true}, {RoleAdmin, 99, true},
		{RoleLead, 10, true}, {RoleLead, 99, false},
		{RoleMember, 10, false},
		{RoleViewer, 10, false},
	}
	for _, c := range cases {
		actor := actors()[c.role]
		if got := actor.CanCreateTask(c.teamID); got != c.want {
			t.Errorf("%s CanCreateTask(%d) = %v, want %v", c.role, c.teamID, got, c.want)
		}
		task := Task{TeamID: c.teamID, AssigneeID: 3}
		if got := actor.CanEditTask(task); got != c.want {
			t.Errorf("%s CanEditTask = %v, want %v", c.role, got, c.want)
		}
		if got := actor.CanDeleteTask(task); got != c.want {
			t.Errorf("%s CanDeleteTask = %v, want %v", c.role, got, c.want)
		}
	}
}

func TestCanViewTask(t *testing.T) {
	// Row: See tasks.
	cases := []struct {
		name  string
		actor Actor
		task  Task
		want  bool
	}{
		{"admin other team", actors()[RoleAdmin], Task{TeamID: 99, AssigneeID: 3}, true},
		{"viewer any team", actors()[RoleViewer], Task{TeamID: 99, AssigneeID: 3}, true},
		{"lead own team", actors()[RoleLead], Task{TeamID: 10, AssigneeID: 3}, true},
		{"lead other team", actors()[RoleLead], Task{TeamID: 99, AssigneeID: 3}, false},
		{"member own task", actors()[RoleMember], Task{TeamID: 10, AssigneeID: 3}, true},
		{"member someone else's task", actors()[RoleMember], Task{TeamID: 10, AssigneeID: 2}, false},
	}
	for _, c := range cases {
		if got := c.actor.CanViewTask(c.task); got != c.want {
			t.Errorf("%s: got %v, want %v", c.name, got, c.want)
		}
	}
}

func TestCanChangeTaskStatus(t *testing.T) {
	// Row: Change task status.
	own := Task{TeamID: 10, AssigneeID: 3}
	other := Task{TeamID: 10, AssigneeID: 99}
	foreign := Task{TeamID: 99, AssigneeID: 3}

	if !actors()[RoleAdmin].CanChangeTaskStatus(foreign, StatusDone) {
		t.Error("admin should change any task to done")
	}
	if !actors()[RoleLead].CanChangeTaskStatus(own, StatusDone) {
		t.Error("lead should change own-team task to done")
	}
	if actors()[RoleLead].CanChangeTaskStatus(foreign, StatusDoing) {
		t.Error("lead must not touch another team")
	}
	if !actors()[RoleMember].CanChangeTaskStatus(own, StatusReview) {
		t.Error("member should move own task to review")
	}
	if actors()[RoleMember].CanChangeTaskStatus(own, StatusDone) {
		t.Error("member must not set done")
	}
	if actors()[RoleMember].CanChangeTaskStatus(other, StatusDoing) {
		t.Error("member must not touch another member's task")
	}
	if actors()[RoleViewer].CanChangeTaskStatus(own, StatusDoing) {
		t.Error("viewer must not change status")
	}
}

func TestCanApproveTask(t *testing.T) {
	// Row: Approve Review → Done.
	if !actors()[RoleAdmin].CanApproveTask(99) {
		t.Error("admin should approve anywhere")
	}
	if !actors()[RoleLead].CanApproveTask(10) {
		t.Error("lead should approve own team")
	}
	if actors()[RoleLead].CanApproveTask(99) {
		t.Error("lead must not approve other team")
	}
	if actors()[RoleMember].CanApproveTask(10) {
		t.Error("member must not approve")
	}
	if actors()[RoleViewer].CanApproveTask(10) {
		t.Error("viewer must not approve")
	}
}

func TestCanCommentOnTask(t *testing.T) {
	// Row: Comment, attach files.
	own := Task{TeamID: 10, AssigneeID: 3}
	other := Task{TeamID: 10, AssigneeID: 99}
	foreign := Task{TeamID: 99, AssigneeID: 3}

	if !actors()[RoleAdmin].CanCommentOnTask(foreign) {
		t.Error("admin should comment anywhere")
	}
	if !actors()[RoleViewer].CanCommentOnTask(foreign) {
		t.Error("viewer should comment")
	}
	if !actors()[RoleLead].CanCommentOnTask(other) {
		t.Error("lead should comment in own team")
	}
	if actors()[RoleLead].CanCommentOnTask(foreign) {
		t.Error("lead must not comment in other team")
	}
	if !actors()[RoleMember].CanCommentOnTask(own) {
		t.Error("member should comment on own task")
	}
	if actors()[RoleMember].CanCommentOnTask(other) {
		t.Error("member must not comment on another's task")
	}
}

func TestAnnouncements(t *testing.T) {
	a := actors()
	// Posting: admin anywhere, lead own team only, viewer leads/everyone,
	// member never.
	if !a[RoleAdmin].CanPostAnnouncement(99, AudienceTeam) {
		t.Error("admin should post team announcements anywhere")
	}
	if !a[RoleLead].CanPostAnnouncement(10, AudienceTeam) {
		t.Error("lead should post to own team")
	}
	if a[RoleLead].CanPostAnnouncement(99, AudienceTeam) {
		t.Error("lead must not post to another team")
	}
	if a[RoleLead].CanPostAnnouncement(10, AudienceEveryone) {
		t.Error("lead should not address everyone")
	}
	if !a[RoleViewer].CanPostAnnouncement(0, AudienceLeads) || !a[RoleViewer].CanPostAnnouncement(0, AudienceEveryone) {
		t.Error("viewer should address leads or everyone")
	}
	if a[RoleViewer].CanPostAnnouncement(10, AudienceTeam) {
		t.Error("viewer should not post team announcements")
	}
	if a[RoleMember].CanPostAnnouncement(10, AudienceTeam) {
		t.Error("member must not post")
	}

	// Seeing.
	if !a[RoleMember].CanSeeAnnouncement(10, AudienceEveryone) {
		t.Error("everyone sees everyone-audience")
	}
	if !a[RoleMember].CanSeeAnnouncement(10, AudienceTeam) {
		t.Error("member sees own team audience")
	}
	if a[RoleMember].CanSeeAnnouncement(99, AudienceTeam) {
		t.Error("member must not see other team audience")
	}
	if !a[RoleLead].CanSeeAnnouncement(10, AudienceLeads) {
		t.Error("lead sees leads-audience")
	}
	if a[RoleMember].CanSeeAnnouncement(10, AudienceLeads) {
		t.Error("member must not see leads-audience")
	}
}
