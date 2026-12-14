package service

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	"github.com/rzhbadhon/teamboard/internal/store"
)

// ListTeams returns the teams the actor may see: everyone for admins and
// viewers, only their own team for leads and members.
func (s *Services) ListTeams(ctx context.Context, actor User) ([]store.Team, error) {
	all, err := s.Q.ListTeams(ctx)
	if err != nil {
		return nil, Internal(err)
	}
	p := actor.PolicyActor()
	visible := make([]store.Team, 0, len(all))
	for _, team := range all {
		if p.CanViewTeam(team.ID) {
			visible = append(visible, team)
		}
	}
	return visible, nil
}

// CreateTeam adds a team (admin only).
func (s *Services) CreateTeam(ctx context.Context, actor User, name string) (store.Team, error) {
	if !actor.PolicyActor().CanManageTeams() {
		return store.Team{}, ErrForbidden
	}
	name, err := validateTeamName(name)
	if err != nil {
		return store.Team{}, err
	}
	if _, err := s.Q.GetTeamByName(ctx, name); err == nil {
		return store.Team{}, Conflict("a team named %q already exists", name)
	} else if !errors.Is(err, sql.ErrNoRows) {
		return store.Team{}, Internal(err)
	}
	now := s.Now()
	team, err := s.Q.CreateTeam(ctx, store.CreateTeamParams{Name: name, CreatedAt: now, UpdatedAt: now})
	if err != nil {
		return store.Team{}, Internal(err)
	}
	return team, nil
}

// RenameTeam changes a team's name (admin only).
func (s *Services) RenameTeam(ctx context.Context, actor User, teamID int64, name string) (store.Team, error) {
	if !actor.PolicyActor().CanManageTeams() {
		return store.Team{}, ErrForbidden
	}
	name, err := validateTeamName(name)
	if err != nil {
		return store.Team{}, err
	}
	if _, err := s.Q.GetTeam(ctx, teamID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return store.Team{}, NotFound("team")
		}
		return store.Team{}, Internal(err)
	}
	if existing, err := s.Q.GetTeamByName(ctx, name); err == nil && existing.ID != teamID {
		return store.Team{}, Conflict("a team named %q already exists", name)
	} else if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return store.Team{}, Internal(err)
	}
	err = s.Q.RenameTeam(ctx, store.RenameTeamParams{Name: name, UpdatedAt: s.Now(), ID: teamID})
	if err != nil {
		return store.Team{}, Internal(err)
	}
	team, err := s.Q.GetTeam(ctx, teamID)
	if err != nil {
		return store.Team{}, Internal(err)
	}
	return team, nil
}

func validateTeamName(name string) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" || len([]rune(name)) > 100 {
		return "", Validation("team name must be between 1 and 100 characters")
	}
	return name, nil
}
