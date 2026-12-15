package service

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/rzhbadhon/Teamboard/internal/policy"
	"github.com/rzhbadhon/Teamboard/internal/store"
)

// Notification types.
const (
	NotificationTaskAssigned = "task_assigned"
	NotificationComment      = "comment"
	NotificationReviewReturn = "review_returned"
	NotificationAnnouncement = "announcement"
)

// Notification is one in-app message for a user.
type Notification struct {
	ID        int64     `json:"id"`
	Type      string    `json:"type"`
	Title     string    `json:"title"`
	Body      string    `json:"body"`
	Link      string    `json:"link"`
	Read      bool      `json:"read"`
	CreatedAt time.Time `json:"created_at"`
}

// NotificationsView is the notification list plus the unread badge count.
type NotificationsView struct {
	Notifications []Notification `json:"notifications"`
	UnreadCount   int64          `json:"unread_count"`
}

// ListNotifications returns the latest notifications of the actor.
func (s *Services) ListNotifications(ctx context.Context, actor User) (NotificationsView, error) {
	rows, err := s.Q.ListNotificationsByUser(ctx, actor.ID)
	if err != nil {
		return NotificationsView{}, Internal(err)
	}
	unread, err := s.Q.CountUnreadNotifications(ctx, actor.ID)
	if err != nil {
		return NotificationsView{}, Internal(err)
	}
	items := make([]Notification, 0, len(rows))
	for _, row := range rows {
		items = append(items, Notification{
			ID: row.ID, Type: row.Type, Title: row.Title, Body: row.Body,
			Link: row.Link, Read: row.ReadAt != nil, CreatedAt: row.CreatedAt,
		})
	}
	return NotificationsView{Notifications: items, UnreadCount: unread}, nil
}

// MarkNotificationRead marks one of the actor's notifications as read.
func (s *Services) MarkNotificationRead(ctx context.Context, actor User, id int64) error {
	notification, err := s.Q.GetNotification(ctx, store.GetNotificationParams{ID: id, UserID: actor.ID})
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return NotFound("notification")
		}
		return Internal(err)
	}
	now := s.Now()
	if err := s.Q.MarkNotificationRead(ctx, store.MarkNotificationReadParams{
		ReadAt: &now,
		ID:     notification.ID,
		UserID: actor.ID,
	}); err != nil {
		return Internal(err)
	}
	return nil
}

// MarkAllNotificationsRead clears the unread badge.
func (s *Services) MarkAllNotificationsRead(ctx context.Context, actor User) error {
	now := s.Now()
	if err := s.Q.MarkAllNotificationsRead(ctx, store.MarkAllNotificationsReadParams{
		ReadAt: &now,
		UserID: actor.ID,
	}); err != nil {
		return Internal(err)
	}
	return nil
}

// notify writes a notification. Notifications are a side effect: a failure
// must never fail the main action.
func (s *Services) notify(ctx context.Context, userID int64, ntype, title, body, link string) {
	_, _ = s.Q.CreateNotification(ctx, store.CreateNotificationParams{
		UserID:    userID,
		Type:      ntype,
		Title:     title,
		Body:      body,
		Link:      link,
		CreatedAt: s.Now(),
	})
}

// taskLink points to the page where a role can open the task drawer.
func taskLink(role policy.Role, taskID int64) string {
	if role == policy.RoleMember {
		return fmt.Sprintf("/week?task=%d", taskID)
	}
	return fmt.Sprintf("/board?task=%d", taskID)
}

func announcementLink(role policy.Role) string {
	switch role {
	case policy.RoleMember:
		return "/week"
	case policy.RoleLead:
		return "/board"
	default:
		return "/overview"
	}
}

func (s *Services) notifyTaskAssigned(ctx context.Context, actorID int64, task Task) {
	if task.AssigneeID == actorID {
		return
	}
	assignee, err := s.Q.GetUserByID(ctx, task.AssigneeID)
	if err != nil || assignee.DisabledAt != nil {
		return
	}
	s.notify(ctx, assignee.ID, NotificationTaskAssigned,
		"New task: "+task.Title, "", taskLink(policy.Role(assignee.Role), task.ID))
}

func (s *Services) notifyComment(ctx context.Context, actor User, task Task, commentBody string) {
	users, err := s.Q.ListUsers(ctx)
	if err != nil {
		return
	}
	snippet := truncateRunes(commentBody, 140)
	for _, u := range users {
		if u.ID == actor.ID || u.DisabledAt != nil {
			continue
		}
		isAssignee := u.ID == task.AssigneeID
		isTeamLead := u.Role == string(policy.RoleLead) && u.TeamID != nil && *u.TeamID == task.TeamID
		if !isAssignee && !isTeamLead {
			continue
		}
		s.notify(ctx, u.ID, NotificationComment,
			"New comment on "+task.Title, snippet, taskLink(policy.Role(u.Role), task.ID))
	}
}

func (s *Services) notifyReviewReturned(ctx context.Context, actor User, task Task) {
	if task.AssigneeID == actor.ID {
		return
	}
	assignee, err := s.Q.GetUserByID(ctx, task.AssigneeID)
	if err != nil || assignee.DisabledAt != nil {
		return
	}
	s.notify(ctx, assignee.ID, NotificationReviewReturn,
		"Returned from review: "+task.Title, "", taskLink(policy.Role(assignee.Role), task.ID))
}

func (s *Services) notifyAnnouncement(ctx context.Context, author User, announcement Announcement) {
	users, err := s.Q.ListUsers(ctx)
	if err != nil {
		return
	}
	audience := policy.AnnouncementAudience(announcement.Audience)
	teamID := derefInt64(announcement.TeamID)
	snippet := truncateRunes(announcement.Body, 140)
	for _, u := range users {
		if u.ID == author.ID || u.DisabledAt != nil {
			continue
		}
		if !canReceiveAnnouncement(u, audience, teamID) {
			continue
		}
		s.notify(ctx, u.ID, NotificationAnnouncement,
			"Announcement: "+announcement.Title, snippet, announcementLink(policy.Role(u.Role)))
	}
}

// canReceiveAnnouncement mirrors the visibility rules for notifications.
func canReceiveAnnouncement(u store.User, audience policy.AnnouncementAudience, teamID int64) bool {
	switch audience {
	case policy.AudienceEveryone:
		return true
	case policy.AudienceLeads:
		return u.Role == string(policy.RoleLead) || u.Role == string(policy.RoleAdmin) || u.Role == string(policy.RoleViewer)
	case policy.AudienceTeam:
		if u.Role == string(policy.RoleAdmin) {
			return true
		}
		return u.TeamID != nil && *u.TeamID == teamID
	default:
		return false
	}
}

// truncateRunes shortens text for notification bodies.
func truncateRunes(text string, max int) string {
	runes := []rune(text)
	if len(runes) <= max {
		return text
	}
	return string(runes[:max]) + "…"
}
