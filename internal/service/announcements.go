package service

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"github.com/rzhbadhon/teamboard/internal/policy"
	"github.com/rzhbadhon/teamboard/internal/store"
)

const (
	maxAnnouncementTitle = 200
	maxAnnouncementBody  = 10000
)

// Announcement is a message posted to a team, the leads or everyone.
type Announcement struct {
	ID         int64     `json:"id"`
	AuthorID   int64     `json:"author_id"`
	AuthorName string    `json:"author_name"`
	TeamID     *int64    `json:"team_id"`
	TeamName   string    `json:"team_name"`
	Title      string    `json:"title"`
	Body       string    `json:"body"`
	Audience   string    `json:"audience"`
	SeenBy     int64     `json:"seen_by"`
	SeenByMe   bool      `json:"seen_by_me"`
	CreatedAt  time.Time `json:"created_at"`
}

// CreateAnnouncementInput is what a poster submits.
type CreateAnnouncementInput struct {
	Title    string
	Body     string
	Audience string
	TeamID   *int64
}

// ListAnnouncements returns the announcements the actor is allowed to see,
// newest first, with seen-by counts.
func (s *Services) ListAnnouncements(ctx context.Context, actor User) ([]Announcement, error) {
	rows, err := s.Q.ListAnnouncements(ctx)
	if err != nil {
		return nil, Internal(err)
	}
	readIDs, err := s.Q.ListAnnouncementReadsByUser(ctx, actor.ID)
	if err != nil {
		return nil, Internal(err)
	}
	seen := make(map[int64]bool, len(readIDs))
	for _, id := range readIDs {
		seen[id] = true
	}

	p := actor.PolicyActor()
	out := make([]Announcement, 0, len(rows))
	for _, row := range rows {
		if !p.CanSeeAnnouncement(derefInt64(row.TeamID), policy.AnnouncementAudience(row.Audience)) {
			continue
		}
		teamName := ""
		if row.TeamName != nil {
			teamName = *row.TeamName
		}
		out = append(out, Announcement{
			ID: row.ID, AuthorID: row.AuthorID, AuthorName: row.AuthorName,
			TeamID: row.TeamID, TeamName: teamName,
			Title: row.Title, Body: row.Body, Audience: row.Audience,
			SeenBy: row.SeenBy, SeenByMe: seen[row.ID], CreatedAt: row.CreatedAt,
		})
	}
	return out, nil
}

// CreateAnnouncement posts an announcement according to the permission
// matrix and notifies everyone who can see it.
func (s *Services) CreateAnnouncement(ctx context.Context, actor User, in CreateAnnouncementInput) (Announcement, error) {
	title := strings.TrimSpace(in.Title)
	if title == "" {
		return Announcement{}, Validation("the announcement title is required")
	}
	if len([]rune(title)) > maxAnnouncementTitle {
		return Announcement{}, Validation("the announcement title is too long (max %d characters)", maxAnnouncementTitle)
	}
	body := strings.TrimSpace(in.Body)
	if body == "" {
		return Announcement{}, Validation("the announcement text is required")
	}
	if len([]rune(body)) > maxAnnouncementBody {
		return Announcement{}, Validation("the announcement is too long (max %d characters)", maxAnnouncementBody)
	}
	if !policy.ValidAudience(in.Audience) {
		return Announcement{}, Validation("audience must be team, leads or everyone")
	}
	audience := policy.AnnouncementAudience(in.Audience)
	p := actor.PolicyActor()

	var teamID *int64
	if audience == policy.AudienceTeam {
		teamID = in.TeamID
		if teamID == nil && p.Role == policy.RoleLead {
			teamID = p.TeamID
		}
		if teamID == nil {
			return Announcement{}, Validation("a team is required for a team announcement")
		}
		if _, err := s.Q.GetTeam(ctx, *teamID); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return Announcement{}, Validation("the selected team does not exist")
			}
			return Announcement{}, Internal(err)
		}
	}

	if !p.CanPostAnnouncement(derefInt64(teamID), audience) {
		return Announcement{}, ErrForbidden
	}

	now := s.Now()
	created, err := s.Q.CreateAnnouncement(ctx, store.CreateAnnouncementParams{
		AuthorID:  actor.ID,
		TeamID:    teamID,
		Title:     title,
		Body:      body,
		Audience:  string(audience),
		CreatedAt: now,
	})
	if err != nil {
		return Announcement{}, Internal(err)
	}

	announcement := Announcement{
		ID: created.ID, AuthorID: actor.ID, AuthorName: actor.DisplayName,
		TeamID: created.TeamID, TeamName: s.teamName(ctx, created.TeamID),
		Title: title, Body: body, Audience: string(audience), CreatedAt: now,
	}
	s.notifyAnnouncement(ctx, actor, announcement)
	return announcement, nil
}

// MarkAnnouncementRead records that the actor has seen an announcement.
// It is idempotent.
func (s *Services) MarkAnnouncementRead(ctx context.Context, actor User, id int64) error {
	announcement, err := s.Q.GetAnnouncement(ctx, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return NotFound("announcement")
		}
		return Internal(err)
	}
	if !actor.PolicyActor().CanSeeAnnouncement(derefInt64(announcement.TeamID), policy.AnnouncementAudience(announcement.Audience)) {
		return ErrForbidden
	}
	if err := s.Q.MarkAnnouncementRead(ctx, store.MarkAnnouncementReadParams{
		AnnouncementID: id,
		UserID:         actor.ID,
		ReadAt:         s.Now(),
	}); err != nil {
		return Internal(err)
	}
	return nil
}

func derefInt64(v *int64) int64 {
	if v == nil {
		return 0
	}
	return *v
}
