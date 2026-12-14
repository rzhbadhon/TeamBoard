package service

import (
	"context"
	"testing"
)

func TestDashboardMatchesTaskList(t *testing.T) {
	f := newTaskFixture(t)
	ctx := context.Background()

	// A mix that hits every bucket.
	todo := f.create(t, f.lead, f.devTeam, f.member.ID, "Todo task", nil)
	doing := f.create(t, f.lead, f.devTeam, f.member.ID, "Doing task", nil)
	if _, err := f.s.ChangeTaskStatus(ctx, f.lead, doing.ID, "doing", ""); err != nil {
		t.Fatal(err)
	}
	review := f.create(t, f.lead, f.devTeam, f.member.ID, "Review task", nil)
	if _, err := f.s.ChangeTaskStatus(ctx, f.lead, review.ID, "review", ""); err != nil {
		t.Fatal(err)
	}
	blocked := f.create(t, f.lead, f.devTeam, f.member.ID, "Blocked task", nil)
	if _, err := f.s.ChangeTaskStatus(ctx, f.lead, blocked.ID, "blocked", "Waiting on access"); err != nil {
		t.Fatal(err)
	}
	done := f.create(t, f.lead, f.devTeam, f.member.ID, "Done task", nil)
	if _, err := f.s.ChangeTaskStatus(ctx, f.lead, done.ID, "review", ""); err != nil {
		t.Fatal(err)
	}
	if _, err := f.s.ApproveTask(ctx, f.lead, done.ID); err != nil {
		t.Fatal(err)
	}
	overdue := f.create(t, f.lead, f.devTeam, f.member.ID, "Overdue task", str("2026-12-10"))
	overdueOps := f.create(t, f.leadOps, f.opsTeam, f.leadOps.ID, "Ops overdue", str("2026-12-09"))
	_ = todo
	_ = overdue
	_ = overdueOps

	dashboard, err := f.s.Dashboard(ctx, f.viewer, "")
	if err != nil {
		t.Fatalf("dashboard: %v", err)
	}
	if dashboard.WeekStart != "2026-12-13" {
		t.Fatalf("week start = %s", dashboard.WeekStart)
	}

	// The core guarantee: every dashboard number equals its filtered list.
	want := map[string]int{
		BucketDone:       dashboard.Totals.Done,
		BucketInProgress: dashboard.Totals.InProgress,
		BucketBlocked:    dashboard.Totals.Blocked,
		BucketOverdue:    dashboard.Totals.Overdue,
	}
	for bucket, total := range want {
		list, err := f.s.ListTasks(ctx, f.viewer, TaskFilter{Bucket: bucket})
		if err != nil {
			t.Fatalf("list %s: %v", bucket, err)
		}
		if len(list) != total {
			t.Errorf("bucket %s: dashboard %d, list %d", bucket, total, len(list))
		}
	}
	if dashboard.Totals.Done != 1 || dashboard.Totals.InProgress != 2 || dashboard.Totals.Blocked != 1 || dashboard.Totals.Overdue != 2 {
		t.Fatalf("unexpected totals: %+v", dashboard.Totals)
	}

	// Team progress matches team-filtered lists too.
	for _, team := range dashboard.Teams {
		teamID := team.TeamID
		for bucket, count := range map[string]int{
			BucketDone: team.Done, BucketInProgress: team.InProgress,
			BucketBlocked: team.Blocked, BucketOverdue: team.Overdue,
		} {
			list, err := f.s.ListTasks(ctx, f.viewer, TaskFilter{TeamID: &teamID, Bucket: bucket})
			if err != nil {
				t.Fatal(err)
			}
			if len(list) != count {
				t.Errorf("team %s bucket %s: dashboard %d, list %d", team.TeamName, bucket, count, len(list))
			}
		}
	}

	// Needs attention holds blocked or overdue tasks only.
	if len(dashboard.NeedsAttention) != 3 {
		t.Fatalf("needs attention = %d", len(dashboard.NeedsAttention))
	}
	for _, task := range dashboard.NeedsAttention {
		if task.Status != "blocked" && !task.Overdue {
			t.Errorf("task %q should not need attention", task.Title)
		}
	}

	// Permissions: only admin and viewer.
	if _, err := f.s.Dashboard(ctx, f.lead, ""); err == nil {
		t.Error("lead must not see the dashboard")
	}
	if _, err := f.s.Dashboard(ctx, f.member, ""); err == nil {
		t.Error("member must not see the dashboard")
	}
	if _, err := f.s.Dashboard(ctx, f.admin, ""); err != nil {
		t.Errorf("admin dashboard: %v", err)
	}
	if _, err := f.s.Dashboard(ctx, f.viewer, "not-a-date"); err == nil {
		t.Error("bad week should fail")
	}
}

func TestAnnouncements(t *testing.T) {
	f := newTaskFixture(t)
	ctx := context.Background()

	everyone, err := f.s.CreateAnnouncement(ctx, f.admin, CreateAnnouncementInput{
		Title: "Welcome", Body: "Hello team", Audience: "everyone",
	})
	if err != nil {
		t.Fatalf("admin everyone: %v", err)
	}
	for _, actor := range []User{f.admin, f.viewer, f.lead, f.member} {
		list, err := f.s.ListAnnouncements(ctx, actor)
		if err != nil {
			t.Fatal(err)
		}
		if len(list) != 1 || list[0].ID != everyone.ID {
			t.Errorf("%s should see the everyone announcement: %+v", actor.Username, list)
		}
	}

	// Lead posts to their own team.
	teamAnn, err := f.s.CreateAnnouncement(ctx, f.lead, CreateAnnouncementInput{
		Title: "Team update", Body: "Dev standup moved", Audience: "team", TeamID: &f.devTeam,
	})
	if err != nil {
		t.Fatalf("lead team: %v", err)
	}
	// Admin can post to any team; lead cannot post to another team.
	if _, err := f.s.CreateAnnouncement(ctx, f.lead, CreateAnnouncementInput{
		Title: "Other team", Body: "x", Audience: "team", TeamID: &f.opsTeam,
	}); err == nil {
		t.Error("lead must not post to another team")
	}
	// Team audience without a team fails.
	if _, err := f.s.CreateAnnouncement(ctx, f.admin, CreateAnnouncementInput{
		Title: "No team", Body: "x", Audience: "team",
	}); err == nil {
		t.Error("team audience without team should fail")
	}
	// Viewer posts to leads only.
	leadsAnn, err := f.s.CreateAnnouncement(ctx, f.viewer, CreateAnnouncementInput{
		Title: "For leads", Body: "Quarterly note", Audience: "leads",
	})
	if err != nil {
		t.Fatalf("viewer leads: %v", err)
	}
	// Viewer cannot post team announcements, members cannot post at all.
	if _, err := f.s.CreateAnnouncement(ctx, f.viewer, CreateAnnouncementInput{
		Title: "Team", Body: "x", Audience: "team", TeamID: &f.devTeam,
	}); err == nil {
		t.Error("viewer must not post team announcements")
	}
	if _, err := f.s.CreateAnnouncement(ctx, f.member, CreateAnnouncementInput{
		Title: "Member", Body: "x", Audience: "everyone",
	}); err == nil {
		t.Error("member must not post")
	}

	// Visibility of team and leads audiences.
	memberList, _ := f.s.ListAnnouncements(ctx, f.member)
	if len(memberList) != 2 { // everyone + team
		t.Errorf("member sees %d announcements, want 2", len(memberList))
	}
	viewerList, _ := f.s.ListAnnouncements(ctx, f.viewer)
	if len(viewerList) != 2 { // everyone + leads
		t.Errorf("viewer sees %d announcements, want 2", len(viewerList))
	}
	opsLeadList, _ := f.s.ListAnnouncements(ctx, f.leadOps)
	if len(opsLeadList) != 2 { // everyone + leads
		t.Errorf("ops lead sees %d announcements, want 2", len(opsLeadList))
	}

	// Seen-by counts.
	if err := f.s.MarkAnnouncementRead(ctx, f.member, teamAnn.ID); err != nil {
		t.Fatalf("mark read: %v", err)
	}
	if err := f.s.MarkAnnouncementRead(ctx, f.member, teamAnn.ID); err != nil {
		t.Fatalf("mark read twice should be idempotent: %v", err)
	}
	adminList, _ := f.s.ListAnnouncements(ctx, f.admin)
	var seen int64 = -1
	var seenByMe bool
	for _, a := range adminList {
		if a.ID == teamAnn.ID {
			seen = a.SeenBy
		}
		if a.ID == everyone.ID {
			seenByMe = a.SeenByMe
		}
	}
	if seen != 1 {
		t.Errorf("seen-by = %d, want 1", seen)
	}
	if seenByMe {
		t.Error("admin has not read the everyone announcement")
	}
	// Users who cannot see it cannot mark it read; unknown ids 404.
	if err := f.s.MarkAnnouncementRead(ctx, f.viewer, teamAnn.ID); err == nil {
		t.Error("viewer must not mark a team announcement read")
	}
	if err := f.s.MarkAnnouncementRead(ctx, f.admin, 9999); err == nil {
		t.Error("unknown announcement should fail")
	}

	// Validation.
	if _, err := f.s.CreateAnnouncement(ctx, f.admin, CreateAnnouncementInput{Body: "x", Audience: "everyone"}); err == nil {
		t.Error("missing title should fail")
	}
	if _, err := f.s.CreateAnnouncement(ctx, f.admin, CreateAnnouncementInput{Title: "x", Audience: "everyone"}); err == nil {
		t.Error("missing body should fail")
	}
	if _, err := f.s.CreateAnnouncement(ctx, f.admin, CreateAnnouncementInput{Title: "x", Body: "y", Audience: "nobody"}); err == nil {
		t.Error("bad audience should fail")
	}
	_ = leadsAnn
}

func announcementNotifications(t *testing.T, s *Services, userID int64) int {
	t.Helper()
	view, err := s.ListNotifications(context.Background(), User{ID: userID})
	if err != nil {
		t.Fatal(err)
	}
	count := 0
	for _, n := range view.Notifications {
		if n.Type == NotificationAnnouncement {
			count++
		}
	}
	return count
}

func TestNotificationRules(t *testing.T) {
	f := newTaskFixture(t)
	ctx := context.Background()

	// New task notifies the assignee, not the creator.
	task := f.create(t, f.lead, f.devTeam, f.member.ID, "Notify me", nil)
	memberView, err := f.s.ListNotifications(ctx, f.member)
	if err != nil {
		t.Fatal(err)
	}
	if memberView.UnreadCount != 1 || memberView.Notifications[0].Type != NotificationTaskAssigned {
		t.Fatalf("member notifications: %+v", memberView)
	}
	if memberView.Notifications[0].Link != "/week?task=1" {
		t.Errorf("member link = %q", memberView.Notifications[0].Link)
	}
	leadView, _ := f.s.ListNotifications(ctx, f.lead)
	if leadView.UnreadCount != 0 {
		t.Errorf("creator should not be notified, got %d", leadView.UnreadCount)
	}

	// A comment notifies the assignee and the team lead, not the commenter.
	if _, err := f.s.AddComment(ctx, f.member, task.ID, "Progress update"); err != nil {
		t.Fatal(err)
	}
	leadView, _ = f.s.ListNotifications(ctx, f.lead)
	if leadView.UnreadCount != 1 || leadView.Notifications[0].Type != NotificationComment {
		t.Errorf("lead comment notification: %+v", leadView)
	}
	memberView, _ = f.s.ListNotifications(ctx, f.member)
	if memberView.UnreadCount != 1 {
		t.Errorf("commenter/assignee should not get a second notification, got %d", memberView.UnreadCount)
	}

	// A lead comment notifies the member.
	if _, err := f.s.AddComment(ctx, f.lead, task.ID, "Please fix"); err != nil {
		t.Fatal(err)
	}
	memberView, _ = f.s.ListNotifications(ctx, f.member)
	if memberView.UnreadCount != 2 {
		t.Errorf("member unread after lead comment = %d", memberView.UnreadCount)
	}

	// review -> doing notifies the assignee as "returned from review".
	if _, err := f.s.ChangeTaskStatus(ctx, f.member, task.ID, "review", ""); err != nil {
		t.Fatal(err)
	}
	if _, err := f.s.ChangeTaskStatus(ctx, f.lead, task.ID, "doing", ""); err != nil {
		t.Fatal(err)
	}
	memberView, _ = f.s.ListNotifications(ctx, f.member)
	foundReturn := false
	for _, n := range memberView.Notifications {
		if n.Type == NotificationReviewReturn {
			foundReturn = true
		}
	}
	if !foundReturn {
		t.Error("returned-from-review notification missing")
	}

	// Approval does not create a return notification.
	reviewTask := f.create(t, f.lead, f.devTeam, f.member.ID, "Approve me", nil)
	if _, err := f.s.ChangeTaskStatus(ctx, f.member, reviewTask.ID, "review", ""); err != nil {
		t.Fatal(err)
	}
	before, _ := f.s.ListNotifications(ctx, f.member)
	if _, err := f.s.ApproveTask(ctx, f.lead, reviewTask.ID); err != nil {
		t.Fatal(err)
	}
	after, _ := f.s.ListNotifications(ctx, f.member)
	if after.UnreadCount != before.UnreadCount {
		t.Error("approval should not notify the assignee as returned")
	}

	// Announcements notify the audience, never the author.
	if _, err := f.s.CreateAnnouncement(ctx, f.admin, CreateAnnouncementInput{Title: "All", Body: "Everybody", Audience: "everyone"}); err != nil {
		t.Fatal(err)
	}
	users := []int64{f.admin.ID, f.viewer.ID, f.lead.ID, f.member.ID}
	for _, id := range users {
		got := announcementNotifications(t, f.s, id)
		if id == f.admin.ID && got != 0 {
			t.Errorf("author got %d announcement notifications", got)
		}
		if id != f.admin.ID && got != 1 {
			t.Errorf("user %d got %d announcement notifications, want 1", id, got)
		}
	}
	if _, err := f.s.CreateAnnouncement(ctx, f.viewer, CreateAnnouncementInput{Title: "Leads", Body: "Only leads", Audience: "leads"}); err != nil {
		t.Fatal(err)
	}
	if got := announcementNotifications(t, f.s, f.member.ID); got != 1 {
		t.Errorf("member must not get leads-only announcements, got %d", got)
	}
	if got := announcementNotifications(t, f.s, f.lead.ID); got != 2 {
		t.Errorf("lead announcement notifications = %d, want 2", got)
	}

	// Mark read, ownership guard and mark all.
	memberView, _ = f.s.ListNotifications(ctx, f.member)
	unreadBefore := memberView.UnreadCount
	first := memberView.Notifications[0]
	if err := f.s.MarkNotificationRead(ctx, f.member, first.ID); err != nil {
		t.Fatal(err)
	}
	memberView, _ = f.s.ListNotifications(ctx, f.member)
	if memberView.UnreadCount != unreadBefore-1 {
		t.Errorf("unread after one read = %d, want %d", memberView.UnreadCount, unreadBefore-1)
	}
	if err := f.s.MarkNotificationRead(ctx, f.lead, first.ID); err == nil {
		t.Error("marking someone else's notification should fail")
	}
	if err := f.s.MarkNotificationRead(ctx, f.member, 9999); err == nil {
		t.Error("unknown notification should fail")
	}
	if err := f.s.MarkAllNotificationsRead(ctx, f.member); err != nil {
		t.Fatal(err)
	}
	memberView, _ = f.s.ListNotifications(ctx, f.member)
	if memberView.UnreadCount != 0 {
		t.Errorf("unread after mark all = %d", memberView.UnreadCount)
	}

	// Disabled users get no new notifications.
	beforeDisable := announcementNotifications(t, f.s, f.member2.ID)
	if _, err := f.s.SetUserDisabled(ctx, f.admin, f.member2.ID, true); err != nil {
		t.Fatal(err)
	}
	if _, err := f.s.CreateAnnouncement(ctx, f.admin, CreateAnnouncementInput{Title: "Again", Body: "x", Audience: "everyone"}); err != nil {
		t.Fatal(err)
	}
	if got := announcementNotifications(t, f.s, f.member2.ID); got != beforeDisable {
		t.Errorf("disabled user got a new notification (%d -> %d)", beforeDisable, got)
	}
}

func TestBucketValidation(t *testing.T) {
	f := newTaskFixture(t)
	ctx := context.Background()
	f.create(t, f.lead, f.devTeam, f.member.ID, "Task", nil)
	if _, err := f.s.ListTasks(ctx, f.viewer, TaskFilter{Bucket: "everything"}); err == nil {
		t.Error("invalid bucket should fail")
	}
	for _, bucket := range Buckets {
		if _, err := f.s.ListTasks(ctx, f.viewer, TaskFilter{Bucket: bucket}); err != nil {
			t.Errorf("bucket %s: %v", bucket, err)
		}
	}
}
