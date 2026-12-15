package service

import (
	"context"
	"regexp"
	"strings"

	"github.com/rzhbadhon/Teamboard/internal/auth"
	"github.com/rzhbadhon/Teamboard/internal/policy"
)

var usernamePattern = regexp.MustCompile(`^[a-z0-9][a-z0-9._-]{2,31}$`)

// NormalizeUsername trims and lower-cases a username.
func NormalizeUsername(username string) string {
	return strings.ToLower(strings.TrimSpace(username))
}

// ValidateUsername checks the username format.
func ValidateUsername(username string) error {
	if !usernamePattern.MatchString(username) {
		return Validation("username must be 3-32 characters: lowercase letters, digits, dots, underscores or hyphens, starting with a letter or digit")
	}
	return nil
}

// ValidateDisplayName checks a display name.
func ValidateDisplayName(name string) error {
	name = strings.TrimSpace(name)
	if name == "" || len([]rune(name)) > 100 {
		return Validation("display name must be between 1 and 100 characters")
	}
	return nil
}

// ValidatePassword enforces the password rules: at least 10 characters, not
// the username, at most 256 characters.
func ValidatePassword(password, username string) error {
	if len([]rune(password)) < auth.MinPasswordLength {
		return Validation("password must be at least %d characters", auth.MinPasswordLength)
	}
	if len(password) > 256 {
		return Validation("password must be at most 256 characters")
	}
	if username != "" && strings.EqualFold(password, username) {
		return Validation("password must not be the username")
	}
	return nil
}

// validRole checks a role string.
func validRole(role string) error {
	if !policy.ValidRole(role) {
		return Validation("role must be one of admin, lead, member, viewer")
	}
	return nil
}

// resolveTeamAssignment normalizes team assignment for a role: leads and
// members belong to exactly one team; admins and viewers have none.
func (s *Services) resolveTeamAssignment(ctx context.Context, role string, teamID *int64) (*int64, error) {
	switch policy.Role(role) {
	case policy.RoleLead, policy.RoleMember:
		if teamID == nil {
			return nil, Validation("a %s must belong to a team", role)
		}
		if _, err := s.Q.GetTeam(ctx, *teamID); err != nil {
			return nil, Validation("the selected team does not exist")
		}
		return teamID, nil
	default:
		return nil, nil
	}
}
