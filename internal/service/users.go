package service

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"github.com/rzhbadhon/Teamboard/internal/auth"
	"github.com/rzhbadhon/Teamboard/internal/policy"
	"github.com/rzhbadhon/Teamboard/internal/store"
)

// CreateUserInput is the data an admin supplies when adding a person.
type CreateUserInput struct {
	Username    string
	DisplayName string
	Password    string
	Role        string
	TeamID      *int64
}

// UpdateUserInput replaces a user's editable profile fields.
type UpdateUserInput struct {
	DisplayName string
	Role        string
	TeamID      *int64
}

// ListUsers returns every user with their team name (admin only).
func (s *Services) ListUsers(ctx context.Context, actor User) ([]User, error) {
	if !actor.PolicyActor().CanManageUsers() {
		return nil, ErrForbidden
	}
	rows, err := s.Q.ListUsersWithTeam(ctx)
	if err != nil {
		return nil, Internal(err)
	}
	users := make([]User, 0, len(rows))
	for _, row := range rows {
		teamName := ""
		if row.TeamName != nil {
			teamName = *row.TeamName
		}
		users = append(users, toUser(store.User{
			ID:                 row.ID,
			Username:           row.Username,
			DisplayName:        row.DisplayName,
			PasswordHash:       row.PasswordHash,
			Role:               row.Role,
			TeamID:             row.TeamID,
			MustChangePassword: row.MustChangePassword,
			DisabledAt:         row.DisabledAt,
			CreatedAt:          row.CreatedAt,
			UpdatedAt:          row.UpdatedAt,
		}, teamName))
	}
	return users, nil
}

// CreateUser adds a person account. The password is temporary: the person
// must change it on first login.
func (s *Services) CreateUser(ctx context.Context, actor User, in CreateUserInput) (User, error) {
	if !actor.PolicyActor().CanManageUsers() {
		return User{}, ErrForbidden
	}

	username := NormalizeUsername(in.Username)
	if err := ValidateUsername(username); err != nil {
		return User{}, err
	}
	displayName := strings.TrimSpace(in.DisplayName)
	if err := ValidateDisplayName(displayName); err != nil {
		return User{}, err
	}
	if err := validRole(in.Role); err != nil {
		return User{}, err
	}
	if err := ValidatePassword(in.Password, username); err != nil {
		return User{}, err
	}
	teamID, err := s.resolveTeamAssignment(ctx, in.Role, in.TeamID)
	if err != nil {
		return User{}, err
	}

	if _, err := s.Q.GetUserByUsername(ctx, username); err == nil {
		return User{}, Conflict("username %q is already taken", username)
	} else if !errors.Is(err, sql.ErrNoRows) {
		return User{}, Internal(err)
	}

	hash, err := auth.HashPassword(in.Password)
	if err != nil {
		return User{}, Internal(err)
	}
	now := s.Now()
	created, err := s.Q.CreateUser(ctx, store.CreateUserParams{
		Username:           username,
		DisplayName:        displayName,
		PasswordHash:       hash,
		Role:               in.Role,
		TeamID:             teamID,
		MustChangePassword: 1,
		CreatedAt:          now,
		UpdatedAt:          now,
	})
	if err != nil {
		return User{}, Internal(err)
	}
	return toUser(created, s.teamName(ctx, created.TeamID)), nil
}

// UpdateUser changes a person's display name, role and team.
func (s *Services) UpdateUser(ctx context.Context, actor User, userID int64, in UpdateUserInput) (User, error) {
	if !actor.PolicyActor().CanManageUsers() {
		return User{}, ErrForbidden
	}
	target, err := s.Q.GetUserByID(ctx, userID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return User{}, NotFound("user")
		}
		return User{}, Internal(err)
	}
	displayName := strings.TrimSpace(in.DisplayName)
	if err := ValidateDisplayName(displayName); err != nil {
		return User{}, err
	}
	if err := validRole(in.Role); err != nil {
		return User{}, err
	}
	teamID, err := s.resolveTeamAssignment(ctx, in.Role, in.TeamID)
	if err != nil {
		return User{}, err
	}

	// Never allow the last enabled admin to lose the admin role.
	if target.Role == string(policy.RoleAdmin) && target.DisabledAt == nil && in.Role != string(policy.RoleAdmin) {
		admins, err := s.Q.CountEnabledAdmins(ctx)
		if err != nil {
			return User{}, Internal(err)
		}
		if admins <= 1 {
			return User{}, Conflict("cannot change the role of the last admin")
		}
	}

	err = s.Q.UpdateUser(ctx, store.UpdateUserParams{
		DisplayName: displayName,
		Role:        in.Role,
		TeamID:      teamID,
		UpdatedAt:   s.Now(),
		ID:          userID,
	})
	if err != nil {
		return User{}, Internal(err)
	}
	return s.me(ctx, userID)
}

// ResetPassword sets a temporary password chosen by an admin, forces a change
// on next login and drops all of the person's sessions.
func (s *Services) ResetPassword(ctx context.Context, actor User, userID int64, newPassword string) error {
	if !actor.PolicyActor().CanManageUsers() {
		return ErrForbidden
	}
	target, err := s.Q.GetUserByID(ctx, userID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return NotFound("user")
		}
		return Internal(err)
	}
	if err := ValidatePassword(newPassword, target.Username); err != nil {
		return err
	}
	hash, err := auth.HashPassword(newPassword)
	if err != nil {
		return Internal(err)
	}
	err = s.Q.UpdateUserPassword(ctx, store.UpdateUserPasswordParams{
		PasswordHash:       hash,
		MustChangePassword: 1,
		UpdatedAt:          s.Now(),
		ID:                 userID,
	})
	if err != nil {
		return Internal(err)
	}
	if err := s.Q.DeleteUserSessions(ctx, userID); err != nil {
		return Internal(err)
	}
	return nil
}

// SetUserDisabled disables or re-enables an account. Disabled accounts keep
// their history and cannot log in.
func (s *Services) SetUserDisabled(ctx context.Context, actor User, userID int64, disabled bool) (User, error) {
	if !actor.PolicyActor().CanManageUsers() {
		return User{}, ErrForbidden
	}
	if userID == actor.ID {
		return User{}, Validation("you cannot disable your own account")
	}
	target, err := s.Q.GetUserByID(ctx, userID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return User{}, NotFound("user")
		}
		return User{}, Internal(err)
	}
	if disabled && target.Role == string(policy.RoleAdmin) && target.DisabledAt == nil {
		admins, err := s.Q.CountEnabledAdmins(ctx)
		if err != nil {
			return User{}, Internal(err)
		}
		if admins <= 1 {
			return User{}, Conflict("cannot disable the last admin")
		}
	}

	var disabledAt *time.Time
	if disabled {
		now := s.Now()
		disabledAt = &now
	}
	err = s.Q.SetUserDisabled(ctx, store.SetUserDisabledParams{
		DisabledAt: disabledAt,
		UpdatedAt:  s.Now(),
		ID:         userID,
	})
	if err != nil {
		return User{}, Internal(err)
	}
	if disabled {
		if err := s.Q.DeleteUserSessions(ctx, userID); err != nil {
			return User{}, Internal(err)
		}
	}
	return s.me(ctx, userID)
}

// EnsureFirstAdmin creates the very first administrator. It refuses if an
// enabled admin already exists.
func (s *Services) EnsureFirstAdmin(ctx context.Context, username, displayName, password string) (User, error) {
	admins, err := s.Q.CountEnabledAdmins(ctx)
	if err != nil {
		return User{}, Internal(err)
	}
	if admins > 0 {
		return User{}, Conflict("an admin already exists; create more people from the People page")
	}

	username = NormalizeUsername(username)
	if err := ValidateUsername(username); err != nil {
		return User{}, err
	}
	displayName = strings.TrimSpace(displayName)
	if err := ValidateDisplayName(displayName); err != nil {
		return User{}, err
	}
	if err := ValidatePassword(password, username); err != nil {
		return User{}, err
	}
	hash, err := auth.HashPassword(password)
	if err != nil {
		return User{}, Internal(err)
	}
	now := s.Now()
	created, err := s.Q.CreateUser(ctx, store.CreateUserParams{
		Username:           username,
		DisplayName:        displayName,
		PasswordHash:       hash,
		Role:               string(policy.RoleAdmin),
		TeamID:             nil,
		MustChangePassword: 0,
		CreatedAt:          now,
		UpdatedAt:          now,
	})
	if err != nil {
		return User{}, Internal(err)
	}
	return toUser(created, ""), nil
}
