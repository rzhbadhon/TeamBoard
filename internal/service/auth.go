package service

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	"github.com/rzhbadhon/Teamboard/internal/auth"
	"github.com/rzhbadhon/Teamboard/internal/store"
)

// Login verifies credentials, applies the rate limit and creates a session.
// clientIP identifies the caller for the per-IP + per-username limiter.
func (s *Services) Login(ctx context.Context, username, password, clientIP string) (LoginResult, error) {
	username = strings.ToLower(strings.TrimSpace(username))
	limitKey := clientIP + "|" + username

	if allowed, retryAfter := s.Limiter.Allowed(limitKey); !allowed {
		return LoginResult{}, &Error{
			Code:       CodeRateLimited,
			Message:    "too many login attempts, please try again later",
			RetryAfter: retryAfter,
		}
	}

	u, err := s.Q.GetUserByUsername(ctx, username)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			s.Limiter.RecordFailure(limitKey)
			return LoginResult{}, ErrInvalidCredentials
		}
		return LoginResult{}, Internal(err)
	}

	ok, err := auth.VerifyPassword(password, u.PasswordHash)
	if err != nil || !ok || u.DisabledAt != nil {
		s.Limiter.RecordFailure(limitKey)
		return LoginResult{}, ErrInvalidCredentials
	}

	token, err := auth.NewToken()
	if err != nil {
		return LoginResult{}, Internal(err)
	}
	csrf, err := auth.NewToken()
	if err != nil {
		return LoginResult{}, Internal(err)
	}

	now := s.Now()
	expires := now.Add(s.Cfg.SessionTTL)
	err = s.Q.CreateSession(ctx, store.CreateSessionParams{
		ID:        auth.HashToken(token),
		UserID:    u.ID,
		CsrfToken: csrf,
		ExpiresAt: expires,
		CreatedAt: now,
	})
	if err != nil {
		return LoginResult{}, Internal(err)
	}
	// Opportunistic cleanup; a failure here is not worth failing the login.
	_ = s.Q.DeleteExpiredSessions(ctx, now)

	s.Limiter.Reset(limitKey)

	return LoginResult{
		User:         toUser(u, s.teamName(ctx, u.TeamID)),
		SessionToken: token,
		CSRFToken:    csrf,
		ExpiresAt:    expires,
	}, nil
}

// Authenticate resolves a session token from the cookie to a session and its
// user. Expired sessions and disabled users are rejected (and cleaned up).
func (s *Services) Authenticate(ctx context.Context, token string) (Session, error) {
	if token == "" {
		return Session{}, ErrUnauthorized
	}
	row, err := s.Q.GetSessionUser(ctx, auth.HashToken(token))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Session{}, ErrUnauthorized
		}
		return Session{}, Internal(err)
	}
	if row.DisabledAt != nil || !row.SessionExpiresAt.After(s.Now()) {
		_ = s.Q.DeleteSession(ctx, auth.HashToken(token))
		return Session{}, ErrUnauthorized
	}

	u := store.User{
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
	}
	return Session{
		Token:     token,
		CSRFToken: row.SessionCsrfToken,
		User:      toUser(u, s.teamName(ctx, u.TeamID)),
		ExpiresAt: row.SessionExpiresAt,
	}, nil
}

// Logout deletes the session behind token. It is idempotent.
func (s *Services) Logout(ctx context.Context, token string) error {
	if token == "" {
		return nil
	}
	if err := s.Q.DeleteSession(ctx, auth.HashToken(token)); err != nil {
		return Internal(err)
	}
	return nil
}

// ChangePassword verifies the current password, stores the new one and
// invalidates every other session of the user.
func (s *Services) ChangePassword(ctx context.Context, session Session, currentPassword, newPassword string) error {
	u, err := s.Q.GetUserByID(ctx, session.User.ID)
	if err != nil {
		return Internal(err)
	}
	ok, err := auth.VerifyPassword(currentPassword, u.PasswordHash)
	if err != nil || !ok {
		return Validation("current password is incorrect")
	}
	if err := ValidatePassword(newPassword, u.Username); err != nil {
		return err
	}
	if currentPassword == newPassword {
		return Validation("the new password must be different from the current one")
	}
	hash, err := auth.HashPassword(newPassword)
	if err != nil {
		return Internal(err)
	}
	err = s.Q.UpdateUserPassword(ctx, store.UpdateUserPasswordParams{
		PasswordHash:       hash,
		MustChangePassword: 0,
		UpdatedAt:          s.Now(),
		ID:                 u.ID,
	})
	if err != nil {
		return Internal(err)
	}
	err = s.Q.DeleteOtherUserSessions(ctx, store.DeleteOtherUserSessionsParams{
		UserID: u.ID,
		ID:     auth.HashToken(session.Token),
	})
	if err != nil {
		return Internal(err)
	}
	return nil
}

// me refreshes a user view from the database.
func (s *Services) me(ctx context.Context, id int64) (User, error) {
	row, err := s.Q.GetUserWithTeam(ctx, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return User{}, ErrUnauthorized
		}
		return User{}, Internal(err)
	}
	u := store.User{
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
	}
	teamName := ""
	if row.TeamName != nil {
		teamName = *row.TeamName
	}
	return toUser(u, teamName), nil
}

func (s *Services) teamName(ctx context.Context, teamID *int64) string {
	if teamID == nil {
		return ""
	}
	team, err := s.Q.GetTeam(ctx, *teamID)
	if err != nil {
		return ""
	}
	return team.Name
}
