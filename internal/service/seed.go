package service

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/rzhbadhon/teamboard/internal/auth"
	"github.com/rzhbadhon/teamboard/internal/policy"
	"github.com/rzhbadhon/teamboard/internal/store"
)

// DemoPassword is the password of every seeded demo account. The accounts
// are fake and meant for local development only.
const DemoPassword = "DemoPass1234"

// SeedUser is one demo account that was ensured by SeedDemo.
type SeedUser struct {
	Username    string
	DisplayName string
	Role        policy.Role
	Team        string
	Created     bool
}

// SeedResult summarizes what SeedDemo did.
type SeedResult struct {
	Teams    []string
	Users    []SeedUser
	Password string
}

// SeedDemo ensures the demo teams and one fake account per role exist. It is
// idempotent: existing rows are left untouched.
func (s *Services) SeedDemo(ctx context.Context) (SeedResult, error) {
	now := s.Now()
	result := SeedResult{Password: DemoPassword}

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
			hash, err := auth.HashPassword(DemoPassword)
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
	return result, nil
}
