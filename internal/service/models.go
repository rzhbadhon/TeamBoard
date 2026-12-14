package service

import (
	"time"

	"github.com/rzhbadhon/teamboard/internal/policy"
	"github.com/rzhbadhon/teamboard/internal/store"
)

// User is the safe, public view of a user account. It never carries the
// password hash.
type User struct {
	ID                 int64       `json:"id"`
	Username           string      `json:"username"`
	DisplayName        string      `json:"display_name"`
	Role               policy.Role `json:"role"`
	TeamID             *int64      `json:"team_id"`
	TeamName           string      `json:"team_name"`
	MustChangePassword bool        `json:"must_change_password"`
	Disabled           bool        `json:"disabled"`
	CreatedAt          time.Time   `json:"created_at"`
}

// PolicyActor converts a user to the actor the policy package understands.
func (u User) PolicyActor() policy.Actor {
	return policy.Actor{UserID: u.ID, Role: u.Role, TeamID: u.TeamID}
}

// Session is an authenticated browser session.
type Session struct {
	Token     string
	CSRFToken string
	User      User
	ExpiresAt time.Time
}

// LoginResult is what a successful login hands back to the HTTP layer.
type LoginResult struct {
	User         User
	SessionToken string
	CSRFToken    string
	ExpiresAt    time.Time
}

func toUser(u store.User, teamName string) User {
	return User{
		ID:                 u.ID,
		Username:           u.Username,
		DisplayName:        u.DisplayName,
		Role:               policy.Role(u.Role),
		TeamID:             u.TeamID,
		TeamName:           teamName,
		MustChangePassword: u.MustChangePassword != 0,
		Disabled:           u.DisabledAt != nil,
		CreatedAt:          u.CreatedAt,
	}
}
