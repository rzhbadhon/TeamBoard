package service

import "context"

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

	var totals BucketTotals
	for _, task := range tasks {
		if TaskInBucket(task, BucketDone) {
			totals.Done++
		}
		if TaskInBucket(task, BucketInProgress) {
			totals.InProgress++
		}
		if TaskInBucket(task, BucketBlocked) {
			totals.Blocked++
		}
		if TaskInBucket(task, BucketOverdue) {
			totals.Overdue++
		}
	}

	teams, err := s.Q.ListTeams(ctx)
	if err != nil {
		return Dashboard{}, Internal(err)
	}
	progress := make([]TeamProgress, 0, len(teams))
	index := make(map[int64]int, len(teams))
	for _, team := range teams {
		index[team.ID] = len(progress)
		progress = append(progress, TeamProgress{TeamID: team.ID, TeamName: team.Name})
	}
	for _, task := range tasks {
		i, ok := index[task.TeamID]
		if !ok {
			continue
		}
		row := &progress[i]
		row.Total++
		if TaskInBucket(task, BucketDone) {
			row.Done++
		}
		if TaskInBucket(task, BucketInProgress) {
			row.InProgress++
		}
		if TaskInBucket(task, BucketBlocked) {
			row.Blocked++
		}
		if TaskInBucket(task, BucketOverdue) {
			row.Overdue++
		}
	}

	needsAttention := make([]Task, 0, 10)
	for _, task := range tasks {
		if task.Status == "blocked" || task.Overdue {
			needsAttention = append(needsAttention, task)
			if len(needsAttention) == 10 {
				break
			}
		}
	}

	return Dashboard{
		WeekStart:      weekKey,
		Totals:         totals,
		Teams:          progress,
		NeedsAttention: needsAttention,
	}, nil
}
