package service

import (
	"context"
	"crypto/rand"
	"database/sql"
	"errors"
	"math/big"
	"time"

	"github.com/rzhbadhon/Teamboard/internal/auth"
	"github.com/rzhbadhon/Teamboard/internal/policy"
	"github.com/rzhbadhon/Teamboard/internal/store"
	"github.com/rzhbadhon/Teamboard/internal/week"
)

// DemoUsernames lists the fake accounts the seed command creates. They exist
// only for local development; the seed command refuses to run in production.
var DemoUsernames = []string{"admin", "lead", "member", "intern", "ops", "viewer"}

// demoPasswordAlphabet avoids characters that are easy to mix up when a
// generated password is copied from a terminal.
const demoPasswordAlphabet = "abcdefghijkmnpqrstuvwxyzABCDEFGHJKLMNPQRSTUVWXYZ23456789"

// generateDemoPassword returns a random 16-character password. Seed passwords
// are never fixed: each run prints fresh ones once and stores only the hash.
func generateDemoPassword() (string, error) {
	const length = 16
	out := make([]byte, length)
	max := big.NewInt(int64(len(demoPasswordAlphabet)))
	for i := range out {
		n, err := rand.Int(rand.Reader, max)
		if err != nil {
			return "", err
		}
		out[i] = demoPasswordAlphabet[n.Int64()]
	}
	return string(out), nil
}

// SeedUser is one demo account that was ensured by SeedDemo. Password is only
// set when this run created the account; it is printed once and never stored.
type SeedUser struct {
	Username    string
	DisplayName string
	Role        policy.Role
	Team        string
	Created     bool
	Password    string
}

// SeedResult summarizes what SeedDemo did.
type SeedResult struct {
	Teams []string
	Users []SeedUser
	Tasks int
}

// DemoAccountsPresent returns the demo usernames that exist in the database.
// The server uses it to warn when a production database still carries the
// accounts created by `teamboard seed`.
func (s *Services) DemoAccountsPresent(ctx context.Context) ([]string, error) {
	found := make([]string, 0, len(DemoUsernames))
	for _, username := range DemoUsernames {
		_, err := s.Q.GetUserByUsername(ctx, username)
		switch {
		case err == nil:
			found = append(found, username)
		case errors.Is(err, sql.ErrNoRows):
			continue
		default:
			return nil, Internal(err)
		}
	}
	return found, nil
}

// SeedDemo ensures the demo teams and one fake account per role exist. It is
// idempotent: existing rows are left untouched, and new accounts get a random
// password that is returned only once.
func (s *Services) SeedDemo(ctx context.Context) (SeedResult, error) {
	now := s.Now()
	result := SeedResult{}

	teamNames := []string{"Development", "Interns", "Operations"}
	teamIDs := make(map[string]int64, len(teamNames))
	for _, name := range teamNames {
		team, err := s.Q.GetTeamByName(ctx, name)
		if err != nil {
			if !errors.Is(err, sql.ErrNoRows) {
				return SeedResult{}, Internal(err)
			}
			team, err = s.Q.CreateTeam(ctx, store.CreateTeamParams{Name: name, CreatedAt: now, UpdatedAt: now})
			if err != nil {
				return SeedResult{}, Internal(err)
			}
		}
		teamIDs[name] = team.ID
		result.Teams = append(result.Teams, team.Name)
	}

	demos := []struct {
		username    string
		displayName string
		role        policy.Role
		team        string
	}{
		{"admin", "Demo Admin", policy.RoleAdmin, ""},
		{"lead", "Demo Lead", policy.RoleLead, "Development"},
		{"member", "Demo Member", policy.RoleMember, "Development"},
		{"intern", "Demo Intern", policy.RoleMember, "Interns"},
		{"ops", "Demo Ops", policy.RoleMember, "Operations"},
		{"viewer", "Demo Viewer", policy.RoleViewer, ""},
	}

	for _, demo := range demos {
		su := SeedUser{Username: demo.username, DisplayName: demo.displayName, Role: demo.role, Team: demo.team}
		_, err := s.Q.GetUserByUsername(ctx, demo.username)
		if err != nil {
			if !errors.Is(err, sql.ErrNoRows) {
				return SeedResult{}, Internal(err)
			}
			password, err := generateDemoPassword()
			if err != nil {
				return SeedResult{}, Internal(err)
			}
			hash, err := auth.HashPassword(password)
			if err != nil {
				return SeedResult{}, Internal(err)
			}
			var teamID *int64
			if demo.team != "" {
				id := teamIDs[demo.team]
				teamID = &id
			}
			_, err = s.Q.CreateUser(ctx, store.CreateUserParams{
				Username:           demo.username,
				DisplayName:        demo.displayName,
				PasswordHash:       hash,
				Role:               string(demo.role),
				TeamID:             teamID,
				MustChangePassword: 0,
				CreatedAt:          now,
				UpdatedAt:          now,
			})
			if err != nil {
				return SeedResult{}, Internal(err)
			}
			su.Created = true
			su.Password = password
		}
		result.Users = append(result.Users, su)
	}

	if err := s.Q.UpsertSetting(ctx, store.UpsertSettingParams{
		Key:       "demo_seeded_at",
		Value:     now.Format(time.RFC3339),
		UpdatedAt: now,
	}); err != nil {
		return SeedResult{}, Internal(err)
	}

	createdTasks, err := s.seedDemoTasks(ctx, now, teamIDs)
	if err != nil {
		return SeedResult{}, err
	}
	result.Tasks = createdTasks
	return result, nil
}

// demoTasks is the fixed demo workload. DueOffset is days relative to today;
// nil means no due date. Statuses cover every board column, with blocked and
// overdue examples.
var demoTasks = []struct {
	Title         string
	Team          string
	Assignee      string
	Status        string
	Priority      string
	DueOffset     *int
	BlockedReason string
}{
	{"Set up the staging environment", "Development", "member", "todo", "high", intPtr(3), ""},
	{"Design the login page", "Development", "member", "doing", "normal", intPtr(1), ""},
	{"Fix session cookie bug", "Development", "member", "blocked", "high", intPtr(-2), "Waiting for reverse-proxy access"},
	{"Write API docs for tasks", "Development", "lead", "review", "normal", intPtr(0), ""},
	{"Migrate CI to the new runner", "Development", "lead", "done", "normal", intPtr(-6), ""},
	{"Review the backup script", "Development", "member", "todo", "normal", nil, ""},
	{"Add pagination to task list", "Development", "member", "doing", "low", intPtr(5), ""},
	{"Update dependency lockfile", "Development", "member", "done", "low", intPtr(-1), ""},
	{"Investigate slow dashboard query", "Development", "member", "blocked", "high", intPtr(-4), "Needs database profiling"},
	{"Prepare release notes 0.2", "Development", "lead", "review", "normal", intPtr(2), ""},
	{"Refactor policy tests", "Development", "member", "todo", "normal", nil, ""},
	{"Upgrade Go toolchain", "Development", "lead", "done", "high", intPtr(-8), ""},
	{"Learn the codebase tour", "Interns", "intern", "doing", "normal", intPtr(1), ""},
	{"Write first unit test", "Interns", "intern", "review", "low", intPtr(0), ""},
	{"Fix typo in README", "Interns", "intern", "done", "low", intPtr(-3), ""},
	{"Shadow a support call", "Interns", "intern", "todo", "normal", intPtr(4), ""},
	{"Build a sample board screen", "Interns", "intern", "blocked", "normal", intPtr(-1), "Waiting for design assets"},
	{"Read the auth package", "Interns", "intern", "todo", "low", nil, ""},
	{"Add Bengali strings draft", "Interns", "intern", "doing", "normal", intPtr(6), ""},
	{"Pair on migration debugging", "Interns", "intern", "review", "high", intPtr(0), ""},
	{"Draft the onboarding checklist", "Operations", "ops", "todo", "normal", intPtr(2), ""},
	{"Inventory office laptops", "Operations", "ops", "doing", "low", intPtr(1), ""},
	{"Renew the domain name", "Operations", "ops", "done", "high", intPtr(-5), ""},
	{"Update the backup rotation", "Operations", "ops", "blocked", "high", intPtr(-3), "Need server access"},
	{"Schedule the team offsite", "Operations", "ops", "review", "normal", intPtr(3), ""},
	{"Audit user accounts", "Operations", "ops", "todo", "normal", nil, ""},
	{"Write the incident template", "Operations", "ops", "done", "normal", intPtr(-2), ""},
	{"Clean up demo data", "Operations", "ops", "doing", "low", intPtr(0), ""},
	{"Document the deploy steps", "Operations", "ops", "todo", "normal", intPtr(7), ""},
	{"Test the restore script", "Operations", "ops", "done", "high", intPtr(-7), ""},
}

func intPtr(v int) *int { return &v }

// seedDemoTasks inserts the demo workload only when the tasks table is empty,
// so it never touches real data.
func (s *Services) seedDemoTasks(ctx context.Context, now time.Time, teamIDs map[string]int64) (int, error) {
	count, err := s.Q.CountTasks(ctx)
	if err != nil {
		return 0, Internal(err)
	}
	if count > 0 {
		return 0, nil
	}

	userRows, err := s.Q.ListUsers(ctx)
	if err != nil {
		return 0, Internal(err)
	}
	byUsername := make(map[string]store.User, len(userRows))
	for _, u := range userRows {
		byUsername[u.Username] = u
	}
	today, err := s.Week.ParseDate(s.Week.Today(now))
	if err != nil {
		return 0, Internal(err)
	}

	created := 0
	for i, demo := range demoTasks {
		teamID, ok := teamIDs[demo.Team]
		if !ok {
			continue
		}
		assignee, ok := byUsername[demo.Assignee]
		if !ok {
			continue
		}
		var due *string
		weekStart := s.Week.Key(now)
		if demo.DueOffset != nil {
			d := today.AddDate(0, 0, *demo.DueOffset).Format(week.DateLayout)
			due = &d
			if weekStart, err = s.Week.KeyForDate(d); err != nil {
				return 0, Internal(err)
			}
		}
		createdAt := now.Add(-time.Duration(i) * time.Hour)
		var doneAt *time.Time
		if demo.Status == "done" {
			t := createdAt.Add(2 * time.Hour)
			doneAt = &t
		}
		task, err := s.Q.CreateTask(ctx, store.CreateTaskParams{
			TeamID:        teamID,
			AssigneeID:    assignee.ID,
			CreatedBy:     assignee.ID,
			Title:         demo.Title,
			Description:   "Demo task for the Teamboard seed data.",
			Priority:      demo.Priority,
			Status:        demo.Status,
			BlockedReason: demo.BlockedReason,
			DueDate:       due,
			WeekStart:     weekStart,
			CreatedAt:     createdAt,
			UpdatedAt:     createdAt,
		})
		if err != nil {
			return 0, Internal(err)
		}
		_ = s.Q.CreateActivity(ctx, store.CreateActivityParams{
			TaskID: task.ID, ActorID: assignee.ID, Action: "created", CreatedAt: createdAt,
		})
		if doneAt != nil {
			_ = s.Q.CreateActivity(ctx, store.CreateActivityParams{
				TaskID: task.ID, ActorID: assignee.ID, Action: "status", Field: "status",
				OldValue: "todo", NewValue: "done", CreatedAt: *doneAt,
			})
		}
		created++
	}
	return created, nil
}
