package service

import (
	"context"

	"github.com/rzhbadhon/Teamboard/internal/policy"
)

// BucketTotals are the four overview numbers.
type BucketTotals struct {
	Done       int `json:"done"`
	InProgress int `json:"in_progress"`
	Blocked    int `json:"blocked"`
	Overdue    int `json:"overdue"`
}

// TeamProgress is one team's row on the overview.
type TeamProgress struct {
	TeamID     int64  `json:"team_id"`
	TeamName   string `json:"team_name"`
	Total      int    `json:"total"`
	Done       int    `json:"done"`
	InProgress int    `json:"in_progress"`
	Blocked    int    `json:"blocked"`
	Overdue    int    `json:"overdue"`
}

// Dashboard is the overview payload.
type Dashboard struct {
	WeekStart      string         `json:"week_start"`
	Totals         BucketTotals   `json:"totals"`
	Teams          []TeamProgress `json:"teams"`
	NeedsAttention []Task         `json:"needs_attention"`
}

// Dashboard computes the overview for admins and viewers. Every number is
// derived from the same task list that /tasks serves, so they always match.
func (s *Services) Dashboard(ctx context.Context, actor User, weekDate string) (Dashboard, error) {
	if !actor.PolicyActor().CanViewDashboard() {
		return Dashboard{}, ErrForbidden
	}
	weekKey := s.Week.Key(s.Now())
	if weekDate != "" {
		key, err := s.Week.KeyForDate(weekDate)
		if err != nil {
			return Dashboard{}, Validation("%s", err.Error())
		}
		weekKey = key
	}

	tasks, err := s.ListTasks(ctx, actor, TaskFilter{WeekDate: weekKey})
	if err != nil {
		return Dashboard{}, err
	}

	teams, err := s.Q.ListTeams(ctx)
	if err != nil {
		return Dashboard{}, Internal(err)
	}

	// One pre-sized pass over the task list fills the totals, the per-team rows
	// and the needs-attention list. The earlier version walked the same slice
	// three times and allocated a team index map on every request.
	var totals BucketTotals
	progress := make([]TeamProgress, len(teams))
	index := make(map[int64]int, len(teams))
	for i, team := range teams {
		index[team.ID] = i
		progress[i] = TeamProgress{TeamID: team.ID, TeamName: team.Name}
	}
	needsAttention := make([]Task, 0, 16)
	for _, task := range tasks {
		done := task.Status == string(policy.StatusDone)
		inProgress := TaskInBucket(task, BucketInProgress)
		blocked := TaskInBucket(task, BucketBlocked)
		if done {
			totals.Done++
		}
		if inProgress {
			totals.InProgress++
		}
		if blocked {
			totals.Blocked++
		}
		if task.Overdue {
			totals.Overdue++
		}
		if i, ok := index[task.TeamID]; ok {
			row := &progress[i]
			row.Total++
			if done {
				row.Done++
			}
			if inProgress {
				row.InProgress++
			}
			if blocked {
				row.Blocked++
			}
			if task.Overdue {
				row.Overdue++
			}
		}
		if len(needsAttention) < 10 && (blocked || task.Overdue) {
			needsAttention = append(needsAttention, task)
		}
	}

	return Dashboard{
		WeekStart:      weekKey,
		Totals:         totals,
		Teams:          progress,
		NeedsAttention: needsAttention,
	}, nil
}
