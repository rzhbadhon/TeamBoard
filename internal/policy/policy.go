// Package policy is the single place where Teamboard's permission rules
// live. Handlers and services ask it questions; they never check roles
// themselves.
package policy

// Role is a user's role in the organisation.
type Role string

// The four roles. One user has exactly one role.
const (
	RoleAdmin  Role = "admin"
	RoleLead   Role = "lead"
	RoleMember Role = "member"
	RoleViewer Role = "viewer"
)

// Roles lists every valid role, in the order shown in the UI.
var Roles = []Role{RoleAdmin, RoleLead, RoleMember, RoleViewer}

// ValidRole reports whether r is a known role.
func ValidRole(r string) bool {
	for _, role := range Roles {
		if string(role) == r {
			return true
		}
	}
	return false
}

// Actor is the user a permission question is asked for.
type Actor struct {
	UserID int64
	Role   Role
	// TeamID is set for leads and members only.
	TeamID *int64
}

// IsAdmin reports whether the actor is an administrator.
func (a Actor) IsAdmin() bool { return a.Role == RoleAdmin }

// InTeam reports whether the actor belongs to teamID.
func (a Actor) InTeam(teamID int64) bool {
	return a.TeamID != nil && *a.TeamID == teamID
}

// CanManageUsers matches the "Manage users and teams" row: admin only.
func (a Actor) CanManageUsers() bool { return a.IsAdmin() }

// CanManageTeams matches the "Manage users and teams" row: admin only.
func (a Actor) CanManageTeams() bool { return a.IsAdmin() }

// CanViewTeam reports whether the actor may see teamID (its name, its people).
func (a Actor) CanViewTeam(teamID int64) bool {
	switch a.Role {
	case RoleAdmin, RoleViewer:
		return true
	case RoleLead, RoleMember:
		return a.InTeam(teamID)
	default:
		return false
	}
}

// CanViewDashboard reports whether the actor may see the overview dashboard:
// the admin and the read-only viewer (CEO).
func (a Actor) CanViewDashboard() bool {
	return a.Role == RoleAdmin || a.Role == RoleViewer
}

// Task is the slice of a task the policy needs to decide.
type Task struct {
	TeamID     int64
	AssigneeID int64
}

// Status is a task status.
type Status string

// Task statuses, matching the five board columns.
const (
	StatusTodo    Status = "todo"
	StatusDoing   Status = "doing"
	StatusBlocked Status = "blocked"
	StatusReview  Status = "review"
	StatusDone    Status = "done"
)

// ValidStatus reports whether s is a known task status.
func ValidStatus(s Status) bool {
	switch s {
	case StatusTodo, StatusDoing, StatusBlocked, StatusReview, StatusDone:
		return true
	}
	return false
}

// CanCreateTask matches "Create / edit / assign / delete tasks".
func (a Actor) CanCreateTask(teamID int64) bool {
	switch a.Role {
	case RoleAdmin:
		return true
	case RoleLead:
		return a.InTeam(teamID)
	default:
		return false
	}
}

// CanEditTask matches "Create / edit / assign / delete tasks".
func (a Actor) CanEditTask(t Task) bool { return a.CanCreateTask(t.TeamID) }

// CanDeleteTask matches "Create / edit / assign / delete tasks".
func (a Actor) CanDeleteTask(t Task) bool { return a.CanCreateTask(t.TeamID) }

// CanViewTask matches "See tasks".
func (a Actor) CanViewTask(t Task) bool {
	switch a.Role {
	case RoleAdmin, RoleViewer:
		return true
	case RoleLead:
		return a.InTeam(t.TeamID)
	case RoleMember:
		return t.AssigneeID == a.UserID
	default:
		return false
	}
}

// CanChangeTaskStatus matches "Change task status": members may move their
// own tasks anywhere except Done; Done is reached through approval.
func (a Actor) CanChangeTaskStatus(t Task, to Status) bool {
	switch a.Role {
	case RoleAdmin:
		return true
	case RoleLead:
		return a.InTeam(t.TeamID)
	case RoleMember:
		return t.AssigneeID == a.UserID && to != StatusDone
	default:
		return false
	}
}

// CanApproveTask matches "Approve Review → Done".
func (a Actor) CanApproveTask(teamID int64) bool {
	switch a.Role {
	case RoleAdmin:
		return true
	case RoleLead:
		return a.InTeam(teamID)
	default:
		return false
	}
}

// CanCommentOnTask matches "Comment, attach files".
func (a Actor) CanCommentOnTask(t Task) bool {
	switch a.Role {
	case RoleAdmin, RoleViewer:
		return true
	case RoleLead:
		return a.InTeam(t.TeamID)
	case RoleMember:
		return t.AssigneeID == a.UserID
	default:
		return false
	}
}

// AnnouncementAudience is who an announcement is visible to.
type AnnouncementAudience string

// Announcement audiences.
const (
	AudienceTeam     AnnouncementAudience = "team"
	AudienceLeads    AnnouncementAudience = "leads"
	AudienceEveryone AnnouncementAudience = "everyone"
)

// ValidAudience reports whether aud is a known audience.
func ValidAudience(aud string) bool {
	switch AnnouncementAudience(aud) {
	case AudienceTeam, AudienceLeads, AudienceEveryone:
		return true
	}
	return false
}

// CanPostAnnouncement matches "Post announcements": the admin posts anywhere,
// a lead posts to their own team, and the viewer (CEO) may address leads or
// everyone. Members cannot post.
func (a Actor) CanPostAnnouncement(teamID int64, audience AnnouncementAudience) bool {
	switch a.Role {
	case RoleAdmin:
		return true
	case RoleLead:
		return audience == AudienceTeam && a.InTeam(teamID)
	case RoleViewer:
		return audience == AudienceLeads || audience == AudienceEveryone
	default:
		return false
	}
}

// CanSeeAnnouncement reports whether the actor may read an announcement.
func (a Actor) CanSeeAnnouncement(teamID int64, audience AnnouncementAudience) bool {
	switch audience {
	case AudienceEveryone:
		return true
	case AudienceLeads:
		return a.Role == RoleAdmin || a.Role == RoleLead || a.Role == RoleViewer
	case AudienceTeam:
		return a.IsAdmin() || a.InTeam(teamID)
	default:
		return false
	}
}
