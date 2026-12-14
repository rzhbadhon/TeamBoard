# Key code (verbatim)

Audit snapshot of the code paths a reviewer needs to judge the architecture and the permission model. Every file below is reproduced byte-for-byte from the working tree at commit `79402fbe0e56c8136602ca9607eb4447d13e7e6a` (plus the uncommitted frontend redesign; see AUDIT.md). SHA-256 is given so the contents can be verified against the repository.

| File | Lines | Bytes | SHA-256 |
|---|---:|---:|---|
| `internal/http/server.go` | 110 | 3623 | `2d176f4407c7debe5cb73bf8659dd600bbda30df0d8b4e35309ebbfe7283fae5` |
| `internal/http/middleware.go` | 180 | 4825 | `de4d244ff91f268af1aed39aafd857b8d2835bc5945563a46f1113962557534f` |
| `internal/policy/policy.go` | 217 | 5623 | `1069d14864945e49fa55f4ef414189b2923059afaa1ee80a64dbd9183d11063b` |
| `internal/service/tasks.go` | 676 | 20770 | `f7e4d3c73e74ec0f0fc343fbaa3605cf8260ed90ad4c9a75477896afc54cfe02` |
| `internal/http/task_handlers.go` | 229 | 5802 | `9f932328ecc3639ad1df833284205fdc93f35766a161f6ffc5b50af677d7af2e` |
| `migrations/00001_init.sql` | 45 | 1388 | `a5a4dda661ff4e1e462245fb83925caeb2959b0a71552674c65977dbcc4a61a4` |
| `web/src/pages/TeamBoardPage.tsx` | 274 | 9700 | `f8d2a73e59539dfaec54aad778895862ebaab76cd9dd079b140cb7a2f8693c26` |
| `web/src/api/client.ts` | 45 | 1417 | `4d08d3946e8dc9cda6d150c636e89d0bcff02a90c9ff871420d114b06a42ead7` |
| `web/src/styles/tokens.css` | 85 | 2601 | `82df802d0f9a9f12ade11a323530e93bdd5765c8e7150bed5ebbe62c053fb321` |
| `web/src/styles/app.css` | 2221 | 40060 | `3a9dfe31d0dab78601b431d603e7434b513ceda7aa93b49da1a7a584f7c5fa59` |

## HTTP router and middleware wiring

`internal/http/server.go`

````go
// Package httpapi wires Teamboard's HTTP API with Gin: router, middleware,
// handlers and DTOs.
package httpapi

import (
	"io/fs"
	"log/slog"

	"github.com/gin-gonic/gin"

	"github.com/rzhbadhon/teamboard/internal/config"
	"github.com/rzhbadhon/teamboard/internal/service"
)

// Server holds the dependencies shared by all handlers.
type Server struct {
	cfg   config.Config
	svc   *service.Services
	log   *slog.Logger
	webFS fs.FS
}

// New builds the Gin engine with the API and the embedded frontend.
func New(cfg config.Config, svc *service.Services, webFS fs.FS, logger *slog.Logger) *gin.Engine {
	if cfg.IsProduction() {
		gin.SetMode(gin.ReleaseMode)
	}
	s := &Server{cfg: cfg, svc: svc, log: logger, webFS: webFS}

	r := gin.New()
	_ = r.SetTrustedProxies(nil) // rate limiting keys on the real remote address
	r.Use(gin.Recovery(), s.requestLogger(), s.securityHeaders())

	r.GET("/healthz", s.health)

	api := r.Group("/api/v1")
	api.Use(s.sessionMiddleware())
	{
		api.GET("/meta", s.meta)

		auth := api.Group("/auth")
		{
			auth.POST("/login", s.login)
			auth.GET("/me", s.requireAuth(), s.me)
			auth.POST("/logout", s.requireAuth(), s.requireCSRF(), s.logout)
			auth.POST("/change-password", s.requireAuth(), s.requireCSRF(), s.changePassword)
		}

		users := api.Group("/users", s.requireAuth(), s.requirePasswordChanged(), s.requireAdmin())
		{
			users.GET("", s.listUsers)
			users.POST("", s.requireCSRF(), s.createUser)
			users.PATCH("/:id", s.requireCSRF(), s.updateUser)
			users.POST("/:id/reset-password", s.requireCSRF(), s.resetPassword)
			users.POST("/:id/disable", s.requireCSRF(), s.disableUser)
			users.POST("/:id/enable", s.requireCSRF(), s.enableUser)
		}

		teams := api.Group("/teams", s.requireAuth(), s.requirePasswordChanged())
		{
			teams.GET("", s.listTeams)
			teams.POST("", s.requireAdmin(), s.requireCSRF(), s.createTeam)
			teams.PATCH("/:id", s.requireAdmin(), s.requireCSRF(), s.renameTeam)
		}

		people := api.Group("/people", s.requireAuth(), s.requirePasswordChanged())
		{
			people.GET("", s.listPeople)
		}

		tasks := api.Group("/tasks", s.requireAuth(), s.requirePasswordChanged())
		{
			tasks.GET("", s.listTasks)
			tasks.POST("", s.requireCSRF(), s.createTask)
			tasks.GET("/:id", s.getTask)
			tasks.PATCH("/:id", s.requireCSRF(), s.updateTask)
			tasks.DELETE("/:id", s.requireCSRF(), s.deleteTask)
			tasks.POST("/:id/status", s.requireCSRF(), s.changeTaskStatus)
			tasks.POST("/:id/approve", s.requireCSRF(), s.approveTask)
			tasks.POST("/:id/comments", s.requireCSRF(), s.addComment)
			tasks.POST("/:id/attachments", s.requireCSRF(), s.uploadAttachment)
			tasks.GET("/:id/attachments", s.listAttachments)
		}

		attachments := api.Group("/attachments", s.requireAuth(), s.requirePasswordChanged())
		{
			attachments.GET("/:id/download", s.downloadAttachment)
			attachments.DELETE("/:id", s.requireCSRF(), s.deleteAttachment)
		}

		api.GET("/dashboard", s.requireAuth(), s.requirePasswordChanged(), s.dashboard)

		announcements := api.Group("/announcements", s.requireAuth(), s.requirePasswordChanged())
		{
			announcements.GET("", s.listAnnouncements)
			announcements.POST("", s.requireCSRF(), s.createAnnouncement)
			announcements.POST("/:id/read", s.requireCSRF(), s.markAnnouncementRead)
		}

		notifications := api.Group("/notifications", s.requireAuth(), s.requirePasswordChanged())
		{
			notifications.GET("", s.listNotifications)
			notifications.POST("/read-all", s.requireCSRF(), s.markAllNotificationsRead)
			notifications.POST("/:id/read", s.requireCSRF(), s.markNotificationRead)
		}
	}

	s.serveFrontend(r)
	return r
}
````

## Authentication / role / CSRF middleware

`internal/http/middleware.go`

````go
package httpapi

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/rzhbadhon/teamboard/internal/auth"
	"github.com/rzhbadhon/teamboard/internal/service"
)

const (
	ctxSessionKey = "teamboard.session"
	csrfHeader    = "X-CSRF-Token"
)

// currentSession returns the authenticated session from the Gin context.
func currentSession(c *gin.Context) (service.Session, bool) {
	v, ok := c.Get(ctxSessionKey)
	if !ok {
		return service.Session{}, false
	}
	session, ok := v.(service.Session)
	return session, ok
}

func currentUser(c *gin.Context) (service.User, bool) {
	session, ok := currentSession(c)
	if !ok {
		return service.User{}, false
	}
	return session.User, true
}

// requestLogger logs one line per request with slog.
func (s *Server) requestLogger() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()
		s.log.Info("http request",
			"method", c.Request.Method,
			"path", c.Request.URL.Path,
			"status", c.Writer.Status(),
			"duration_ms", time.Since(start).Milliseconds(),
			"ip", c.ClientIP(),
		)
	}
}

// securityHeaders sets strict, self-hosted-friendly headers on every response.
func (s *Server) securityHeaders() gin.HandlerFunc {
	csp := "default-src 'self'; " +
		"script-src 'self'; " +
		"style-src 'self' 'unsafe-inline'; " +
		"img-src 'self' data:; " +
		"font-src 'self'; " +
		"connect-src 'self'; " +
		"object-src 'none'; " +
		"base-uri 'self'; " +
		"form-action 'self'; " +
		"frame-ancestors 'none'"
	return func(c *gin.Context) {
		h := c.Writer.Header()
		h.Set("Content-Security-Policy", csp)
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Referrer-Policy", "strict-origin-when-cross-origin")
		h.Set("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
		h.Set("Cross-Origin-Opener-Policy", "same-origin")
		if s.cfg.IsProduction() && s.cfg.SecureCookies {
			h.Set("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
		}
		c.Next()
	}
}

// sessionMiddleware resolves the session cookie, if any, into the context.
// Invalid sessions are cleared but do not fail the request.
func (s *Server) sessionMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		token, err := c.Cookie(auth.SessionCookieName)
		if err == nil && token != "" {
			session, authErr := s.svc.Authenticate(c.Request.Context(), token)
			if authErr == nil {
				c.Set(ctxSessionKey, session)
			} else {
				s.clearSessionCookie(c)
			}
		}
		c.Next()
	}
}

// requireAuth rejects anonymous requests.
func (s *Server) requireAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		if _, ok := currentSession(c); !ok {
			writeError(c, http.StatusUnauthorized, service.CodeUnauthorized, "authentication required")
			c.Abort()
			return
		}
		c.Next()
	}
}

// requirePasswordChanged blocks everything except the password-change flow
// for accounts still using a temporary password.
func (s *Server) requirePasswordChanged() gin.HandlerFunc {
	return func(c *gin.Context) {
		user, ok := currentUser(c)
		if ok && user.MustChangePassword {
			writeError(c, http.StatusForbidden, "password_change_required", "you must change your password first")
			c.Abort()
			return
		}
		c.Next()
	}
}

// requireAdmin checks the admin-only policy.
func (s *Server) requireAdmin() gin.HandlerFunc {
	return func(c *gin.Context) {
		user, ok := currentUser(c)
		if !ok {
			writeError(c, http.StatusUnauthorized, service.CodeUnauthorized, "authentication required")
			c.Abort()
			return
		}
		if !user.PolicyActor().CanManageUsers() {
			writeError(c, http.StatusForbidden, service.CodeForbidden, "admin only")
			c.Abort()
			return
		}
		c.Next()
	}
}

// requireCSRF enforces the double of a session-bound CSRF token on writes.
func (s *Server) requireCSRF() gin.HandlerFunc {
	return func(c *gin.Context) {
		session, ok := currentSession(c)
		if !ok {
			writeError(c, http.StatusUnauthorized, service.CodeUnauthorized, "authentication required")
			c.Abort()
			return
		}
		token := c.GetHeader(csrfHeader)
		if token == "" || !auth.SecureCompare(token, session.CSRFToken) {
			writeError(c, http.StatusForbidden, "invalid_csrf_token", "missing or invalid CSRF token")
			c.Abort()
			return
		}
		c.Next()
	}
}

func (s *Server) setSessionCookie(c *gin.Context, token string, maxAge int) {
	http.SetCookie(c.Writer, &http.Cookie{
		Name:     auth.SessionCookieName,
		Value:    token,
		Path:     "/",
		MaxAge:   maxAge,
		HttpOnly: true,
		Secure:   s.cfg.SecureCookies,
		SameSite: http.SameSiteLaxMode,
	})
}

func (s *Server) clearSessionCookie(c *gin.Context) {
	http.SetCookie(c.Writer, &http.Cookie{
		Name:     auth.SessionCookieName,
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   s.cfg.SecureCookies,
		SameSite: http.SameSiteLaxMode,
	})
}
````

## Central permission policy

`internal/policy/policy.go`

````go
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
````

## Task service (business rules)

`internal/service/tasks.go`

````go
package service

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"github.com/rzhbadhon/teamboard/internal/policy"
	"github.com/rzhbadhon/teamboard/internal/store"
)

// Task is the public view of a task, with display names and computed flags.
type Task struct {
	ID            int64      `json:"id"`
	TeamID        int64      `json:"team_id"`
	TeamName      string     `json:"team_name"`
	AssigneeID    int64      `json:"assignee_id"`
	AssigneeName  string     `json:"assignee_name"`
	CreatedBy     int64      `json:"created_by"`
	Title         string     `json:"title"`
	Description   string     `json:"description"`
	Priority      string     `json:"priority"`
	Status        string     `json:"status"`
	BlockedReason string     `json:"blocked_reason"`
	DueDate       *string    `json:"due_date"`
	WeekStart     string     `json:"week_start"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
	DoneAt        *time.Time `json:"done_at"`
	Overdue       bool       `json:"overdue"`
}

// Comment is a task comment with its author's display name.
type Comment struct {
	ID         int64     `json:"id"`
	TaskID     int64     `json:"task_id"`
	AuthorID   int64     `json:"author_id"`
	AuthorName string    `json:"author_name"`
	Body       string    `json:"body"`
	CreatedAt  time.Time `json:"created_at"`
}

// Activity is one entry of a task's history.
type Activity struct {
	ID        int64     `json:"id"`
	TaskID    int64     `json:"task_id"`
	ActorID   int64     `json:"actor_id"`
	ActorName string    `json:"actor_name"`
	Action    string    `json:"action"`
	Field     string    `json:"field"`
	OldValue  string    `json:"old_value"`
	NewValue  string    `json:"new_value"`
	CreatedAt time.Time `json:"created_at"`
}

// TaskDetails bundles a task with its comments, attachments and history.
type TaskDetails struct {
	Task        Task         `json:"task"`
	Comments    []Comment    `json:"comments"`
	Attachments []Attachment `json:"attachments"`
	Activity    []Activity   `json:"activity"`
}

// CreateTaskInput is what a lead/admin submits for a new task.
type CreateTaskInput struct {
	TeamID      int64
	AssigneeID  int64
	Title       string
	Description string
	Priority    string
	DueDate     *string
}

// UpdateTaskInput replaces the editable fields of a task.
type UpdateTaskInput struct {
	Title       string
	Description string
	Priority    string
	AssigneeID  int64
	DueDate     *string
}

// TaskFilter narrows a task list. WeekDate is any date inside the wanted
// week; the service snaps it to the week start. Bucket uses the same
// definitions as the overview dashboard.
type TaskFilter struct {
	TeamID     *int64
	AssigneeID *int64
	Status     string
	WeekDate   string
	Bucket     string
}

const (
	maxTitleLength = 200
	maxDescLength  = 10000
	maxReasonLen   = 1000
	maxCommentLen  = 5000
)

var priorities = map[string]bool{"low": true, "normal": true, "high": true}

// ListPeople returns the users an actor may pick from (assignee, filters):
// everyone for admins and viewers, only the actor's team for leads/members.
// Disabled accounts are excluded.
func (s *Services) ListPeople(ctx context.Context, actor User) ([]User, error) {
	rows, err := s.Q.ListUsersWithTeam(ctx)
	if err != nil {
		return nil, Internal(err)
	}
	p := actor.PolicyActor()
	people := make([]User, 0, len(rows))
	for _, row := range rows {
		if row.DisabledAt != nil {
			continue
		}
		if !p.IsAdmin() && p.Role != policy.RoleViewer {
			if p.TeamID == nil || row.TeamID == nil || *row.TeamID != *p.TeamID {
				continue
			}
		}
		people = append(people, userFromListRow(row))
	}
	return people, nil
}

func userFromListRow(row store.ListUsersWithTeamRow) User {
	teamName := ""
	if row.TeamName != nil {
		teamName = *row.TeamName
	}
	return toUser(store.User{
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
	}, teamName)
}

// ListTasks returns the tasks the actor may see, scoped by role, with the
// optional filters and carry-over of unfinished older weeks.
func (s *Services) ListTasks(ctx context.Context, actor User, filter TaskFilter) ([]Task, error) {
	p := actor.PolicyActor()

	var teamID, assigneeID any
	switch p.Role {
	case policy.RoleAdmin, policy.RoleViewer:
		if filter.TeamID != nil {
			teamID = *filter.TeamID
		}
		if filter.AssigneeID != nil {
			assigneeID = *filter.AssigneeID
		}
	case policy.RoleLead:
		if p.TeamID == nil {
			return nil, ErrForbidden
		}
		teamID = *p.TeamID
		if filter.AssigneeID != nil {
			assigneeID = *filter.AssigneeID
		}
	case policy.RoleMember:
		assigneeID = actor.ID
	default:
		return nil, ErrForbidden
	}

	var status any
	if filter.Status != "" {
		if !policy.ValidStatus(policy.Status(filter.Status)) {
			return nil, Validation("unknown status %q", filter.Status)
		}
		status = filter.Status
	}
	if filter.Bucket != "" && !ValidBucket(filter.Bucket) {
		return nil, Validation("unknown bucket %q", filter.Bucket)
	}

	weekKey := s.Week.Key(s.Now())
	if filter.WeekDate != "" {
		key, err := s.Week.KeyForDate(filter.WeekDate)
		if err != nil {
			return nil, Validation("%s", err.Error())
		}
		weekKey = key
	}

	rows, err := s.Q.ListTasks(ctx, store.ListTasksParams{
		TeamID:     teamID,
		AssigneeID: assigneeID,
		Status:     status,
		WeekStart:  weekKey,
	})
	if err != nil {
		return nil, Internal(err)
	}

	tasks := make([]Task, 0, len(rows))
	for _, row := range rows {
		stored := store.Task{
			ID: row.ID, TeamID: row.TeamID, AssigneeID: row.AssigneeID, CreatedBy: row.CreatedBy,
			Title: row.Title, Description: row.Description, Priority: row.Priority, Status: row.Status,
			BlockedReason: row.BlockedReason, DueDate: row.DueDate, WeekStart: row.WeekStart,
			CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt, DoneAt: row.DoneAt,
		}
		// Defense in depth: the SQL scope already limits rows.
		if !p.CanViewTask(policy.Task{TeamID: row.TeamID, AssigneeID: row.AssigneeID}) {
			continue
		}
		view := s.taskView(stored, row.AssigneeName, row.TeamName)
		if filter.Bucket != "" && !TaskInBucket(view, filter.Bucket) {
			continue
		}
		tasks = append(tasks, view)
	}
	return tasks, nil
}

// CreateTask adds a task to a team (admin or the team's lead).
func (s *Services) CreateTask(ctx context.Context, actor User, in CreateTaskInput) (Task, error) {
	p := actor.PolicyActor()
	if !p.CanCreateTask(in.TeamID) {
		return Task{}, ErrForbidden
	}
	team, err := s.Q.GetTeam(ctx, in.TeamID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Task{}, NotFound("team")
		}
		return Task{}, Internal(err)
	}
	assignee, err := s.assigneeForTeam(ctx, in.AssigneeID, in.TeamID)
	if err != nil {
		return Task{}, err
	}
	title, err := validateTitle(in.Title)
	if err != nil {
		return Task{}, err
	}
	description, err := validateDescription(in.Description)
	if err != nil {
		return Task{}, err
	}
	priority, err := validatePriority(in.Priority)
	if err != nil {
		return Task{}, err
	}
	dueDate, err := s.validateDueDate(in.DueDate)
	if err != nil {
		return Task{}, err
	}

	now := s.Now()
	weekStart := s.Week.Key(now)
	if dueDate != nil {
		if weekStart, err = s.Week.KeyForDate(*dueDate); err != nil {
			return Task{}, Validation("%s", err.Error())
		}
	}

	task, err := s.Q.CreateTask(ctx, store.CreateTaskParams{
		TeamID:        in.TeamID,
		AssigneeID:    assignee.ID,
		CreatedBy:     actor.ID,
		Title:         title,
		Description:   description,
		Priority:      priority,
		Status:        string(policy.StatusTodo),
		BlockedReason: "",
		DueDate:       dueDate,
		WeekStart:     weekStart,
		CreatedAt:     now,
		UpdatedAt:     now,
	})
	if err != nil {
		return Task{}, Internal(err)
	}
	s.logActivity(ctx, task.ID, actor.ID, "created", "", "", title)
	view := s.taskView(task, assignee.DisplayName, team.Name)
	s.notifyTaskAssigned(ctx, actor.ID, view)
	return view, nil
}

// UpdateTask edits a task's fields and records the changes in its history.
func (s *Services) UpdateTask(ctx context.Context, actor User, taskID int64, in UpdateTaskInput) (Task, error) {
	existing, err := s.Q.GetTaskWithNames(ctx, taskID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Task{}, NotFound("task")
		}
		return Task{}, Internal(err)
	}
	p := actor.PolicyActor()
	if !p.CanEditTask(policy.Task{TeamID: existing.TeamID, AssigneeID: existing.AssigneeID}) {
		return Task{}, ErrForbidden
	}
	assignee, err := s.assigneeForTeam(ctx, in.AssigneeID, existing.TeamID)
	if err != nil {
		return Task{}, err
	}
	title, err := validateTitle(in.Title)
	if err != nil {
		return Task{}, err
	}
	description, err := validateDescription(in.Description)
	if err != nil {
		return Task{}, err
	}
	priority, err := validatePriority(in.Priority)
	if err != nil {
		return Task{}, err
	}
	dueDate, err := s.validateDueDate(in.DueDate)
	if err != nil {
		return Task{}, err
	}

	weekStart := existing.WeekStart
	if dueDate != nil {
		if weekStart, err = s.Week.KeyForDate(*dueDate); err != nil {
			return Task{}, Validation("%s", err.Error())
		}
	}

	now := s.Now()
	err = s.Q.UpdateTask(ctx, store.UpdateTaskParams{
		Title:       title,
		Description: description,
		Priority:    priority,
		AssigneeID:  assignee.ID,
		DueDate:     dueDate,
		WeekStart:   weekStart,
		UpdatedAt:   now,
		ID:          taskID,
	})
	if err != nil {
		return Task{}, Internal(err)
	}

	if existing.Title != title {
		s.logActivity(ctx, taskID, actor.ID, "updated", "title", existing.Title, title)
	}
	if existing.Description != description {
		s.logActivity(ctx, taskID, actor.ID, "updated", "description", existing.Description, description)
	}
	if existing.Priority != priority {
		s.logActivity(ctx, taskID, actor.ID, "updated", "priority", existing.Priority, priority)
	}
	if existing.AssigneeID != assignee.ID {
		s.logActivity(ctx, taskID, actor.ID, "assigned", "assignee", existing.AssigneeName, assignee.DisplayName)
	}
	if deref(existing.DueDate) != deref(dueDate) {
		s.logActivity(ctx, taskID, actor.ID, "updated", "due_date", deref(existing.DueDate), deref(dueDate))
	}
	return s.reloadTask(ctx, taskID)
}

// ChangeTaskStatus moves a task between statuses (except Done, which needs
// approval). A reason is mandatory when moving to Blocked.
func (s *Services) ChangeTaskStatus(ctx context.Context, actor User, taskID int64, to, blockedReason string) (Task, error) {
	task, err := s.Q.GetTaskWithNames(ctx, taskID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Task{}, NotFound("task")
		}
		return Task{}, Internal(err)
	}
	p := actor.PolicyActor()
	policyTask := policy.Task{TeamID: task.TeamID, AssigneeID: task.AssigneeID}
	status := policy.Status(to)
	if !policy.ValidStatus(status) {
		return Task{}, Validation("unknown status %q", to)
	}
	if !p.CanChangeTaskStatus(policyTask, status) {
		return Task{}, ErrForbidden
	}
	if status == policy.StatusDone {
		return Task{}, Validation("use the approve action to mark a task done")
	}
	// Reopening something already done is reserved for leads/admins.
	if task.Status == string(policy.StatusDone) && !p.CanApproveTask(task.TeamID) {
		return Task{}, ErrForbidden
	}

	reason := strings.TrimSpace(blockedReason)
	if status == policy.StatusBlocked {
		if reason == "" {
			return Task{}, Validation("a reason is required when a task is blocked")
		}
		if len([]rune(reason)) > maxReasonLen {
			return Task{}, Validation("the blocked reason is too long (max %d characters)", maxReasonLen)
		}
	} else {
		reason = ""
	}

	now := s.Now()
	err = s.Q.UpdateTaskStatus(ctx, store.UpdateTaskStatusParams{
		Status:        to,
		BlockedReason: reason,
		DoneAt:        nil,
		UpdatedAt:     now,
		ID:            taskID,
	})
	if err != nil {
		return Task{}, Internal(err)
	}

	if task.Status != to {
		s.logActivity(ctx, taskID, actor.ID, "status", "status", task.Status, to)
	}
	if task.BlockedReason != reason {
		s.logActivity(ctx, taskID, actor.ID, "status", "blocked_reason", task.BlockedReason, reason)
	}
	if task.Status == string(policy.StatusReview) && to != string(policy.StatusDone) && to != string(policy.StatusReview) {
		s.notifyReviewReturned(ctx, actor, Task{ID: task.ID, TeamID: task.TeamID, AssigneeID: task.AssigneeID, Title: task.Title})
	}
	return s.reloadTask(ctx, taskID)
}

// ApproveTask completes a task that is in Review (lead of the team or admin).
func (s *Services) ApproveTask(ctx context.Context, actor User, taskID int64) (Task, error) {
	task, err := s.Q.GetTaskWithNames(ctx, taskID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Task{}, NotFound("task")
		}
		return Task{}, Internal(err)
	}
	if task.Status != string(policy.StatusReview) {
		return Task{}, Validation("only tasks in review can be approved")
	}
	if !actor.PolicyActor().CanApproveTask(task.TeamID) {
		return Task{}, ErrForbidden
	}

	now := s.Now()
	err = s.Q.UpdateTaskStatus(ctx, store.UpdateTaskStatusParams{
		Status:        string(policy.StatusDone),
		BlockedReason: "",
		DoneAt:        &now,
		UpdatedAt:     now,
		ID:            taskID,
	})
	if err != nil {
		return Task{}, Internal(err)
	}
	s.logActivity(ctx, taskID, actor.ID, "status", "status", task.Status, string(policy.StatusDone))
	return s.reloadTask(ctx, taskID)
}

// DeleteTask removes a task and its comments/history.
func (s *Services) DeleteTask(ctx context.Context, actor User, taskID int64) error {
	task, err := s.Q.GetTask(ctx, taskID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return NotFound("task")
		}
		return Internal(err)
	}
	if !actor.PolicyActor().CanDeleteTask(policy.Task{TeamID: task.TeamID, AssigneeID: task.AssigneeID}) {
		return ErrForbidden
	}
	if err := s.Q.DeleteTask(ctx, taskID); err != nil {
		return Internal(err)
	}
	return nil
}

// GetTaskDetails returns a task with its comments and activity, if the actor
// is allowed to see it.
func (s *Services) GetTaskDetails(ctx context.Context, actor User, taskID int64) (TaskDetails, error) {
	task, err := s.Q.GetTaskWithNames(ctx, taskID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return TaskDetails{}, NotFound("task")
		}
		return TaskDetails{}, Internal(err)
	}
	if !actor.PolicyActor().CanViewTask(policy.Task{TeamID: task.TeamID, AssigneeID: task.AssigneeID}) {
		return TaskDetails{}, ErrForbidden
	}

	commentRows, err := s.Q.ListCommentsByTask(ctx, taskID)
	if err != nil {
		return TaskDetails{}, Internal(err)
	}
	activityRows, err := s.Q.ListActivityByTask(ctx, taskID)
	if err != nil {
		return TaskDetails{}, Internal(err)
	}

	details := TaskDetails{
		Task:        s.namedTaskView(task),
		Comments:    make([]Comment, 0, len(commentRows)),
		Attachments: make([]Attachment, 0),
		Activity:    make([]Activity, 0, len(activityRows)),
	}
	if attachmentRows, err := s.Q.ListAttachmentsByTask(ctx, taskID); err == nil {
		for _, row := range attachmentRows {
			details.Attachments = append(details.Attachments, Attachment{
				ID: row.ID, TaskID: row.TaskID, UploaderID: row.UploaderID, UploaderName: row.UploaderName,
				OriginalName: row.OriginalName, ContentType: row.ContentType,
				SizeBytes: row.SizeBytes, CreatedAt: row.CreatedAt,
			})
		}
	}
	for _, row := range commentRows {
		details.Comments = append(details.Comments, Comment{
			ID: row.ID, TaskID: row.TaskID, AuthorID: row.AuthorID,
			AuthorName: row.AuthorName, Body: row.Body, CreatedAt: row.CreatedAt,
		})
	}
	for _, row := range activityRows {
		details.Activity = append(details.Activity, Activity{
			ID: row.ID, TaskID: row.TaskID, ActorID: row.ActorID, ActorName: row.ActorName,
			Action: row.Action, Field: row.Field, OldValue: row.OldValue, NewValue: row.NewValue,
			CreatedAt: row.CreatedAt,
		})
	}
	return details, nil
}

// AddComment appends a comment to a task the actor is allowed to comment on.
func (s *Services) AddComment(ctx context.Context, actor User, taskID int64, body string) (Comment, error) {
	task, err := s.Q.GetTask(ctx, taskID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Comment{}, NotFound("task")
		}
		return Comment{}, Internal(err)
	}
	if !actor.PolicyActor().CanCommentOnTask(policy.Task{TeamID: task.TeamID, AssigneeID: task.AssigneeID}) {
		return Comment{}, ErrForbidden
	}
	body = strings.TrimSpace(body)
	if body == "" {
		return Comment{}, Validation("the comment must not be empty")
	}
	if len([]rune(body)) > maxCommentLen {
		return Comment{}, Validation("the comment is too long (max %d characters)", maxCommentLen)
	}
	row, err := s.Q.CreateComment(ctx, store.CreateCommentParams{
		TaskID:    taskID,
		AuthorID:  actor.ID,
		Body:      body,
		CreatedAt: s.Now(),
	})
	if err != nil {
		return Comment{}, Internal(err)
	}
	s.notifyComment(ctx, actor, Task{ID: task.ID, TeamID: task.TeamID, AssigneeID: task.AssigneeID, Title: task.Title}, body)
	return Comment{
		ID: row.ID, TaskID: row.TaskID, AuthorID: row.AuthorID,
		AuthorName: actor.DisplayName, Body: row.Body, CreatedAt: row.CreatedAt,
	}, nil
}

// assigneeForTeam loads an assignee and checks they belong to the task team.
func (s *Services) assigneeForTeam(ctx context.Context, userID, teamID int64) (store.User, error) {
	user, err := s.Q.GetUserByID(ctx, userID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return store.User{}, Validation("the selected assignee does not exist")
		}
		return store.User{}, Internal(err)
	}
	if user.DisabledAt != nil {
		return store.User{}, Validation("the selected assignee is disabled")
	}
	if user.TeamID == nil || *user.TeamID != teamID {
		return store.User{}, Validation("the assignee must belong to the task's team")
	}
	return user, nil
}

func (s *Services) validateDueDate(due *string) (*string, error) {
	if due == nil {
		return nil, nil
	}
	trimmed := strings.TrimSpace(*due)
	if trimmed == "" {
		return nil, nil
	}
	if !s.Week.ValidDate(trimmed) {
		return nil, Validation("due date must be a valid date (YYYY-MM-DD)")
	}
	return &trimmed, nil
}

func (s *Services) reloadTask(ctx context.Context, taskID int64) (Task, error) {
	task, err := s.Q.GetTaskWithNames(ctx, taskID)
	if err != nil {
		return Task{}, Internal(err)
	}
	return s.namedTaskView(task), nil
}

func (s *Services) namedTaskView(row store.GetTaskWithNamesRow) Task {
	stored := store.Task{
		ID: row.ID, TeamID: row.TeamID, AssigneeID: row.AssigneeID, CreatedBy: row.CreatedBy,
		Title: row.Title, Description: row.Description, Priority: row.Priority, Status: row.Status,
		BlockedReason: row.BlockedReason, DueDate: row.DueDate, WeekStart: row.WeekStart,
		CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt, DoneAt: row.DoneAt,
	}
	return s.taskView(stored, row.AssigneeName, row.TeamName)
}

func (s *Services) taskView(task store.Task, assigneeName, teamName string) Task {
	return Task{
		ID: task.ID, TeamID: task.TeamID, TeamName: teamName,
		AssigneeID: task.AssigneeID, AssigneeName: assigneeName,
		CreatedBy: task.CreatedBy, Title: task.Title, Description: task.Description,
		Priority: task.Priority, Status: task.Status, BlockedReason: task.BlockedReason,
		DueDate: task.DueDate, WeekStart: task.WeekStart,
		CreatedAt: task.CreatedAt, UpdatedAt: task.UpdatedAt, DoneAt: task.DoneAt,
		Overdue: s.Week.Overdue(task.DueDate, task.Status == string(policy.StatusDone), s.Now()),
	}
}

func (s *Services) logActivity(ctx context.Context, taskID, actorID int64, action, field, oldValue, newValue string) {
	_ = s.Q.CreateActivity(ctx, store.CreateActivityParams{
		TaskID:    taskID,
		ActorID:   actorID,
		Action:    action,
		Field:     field,
		OldValue:  oldValue,
		NewValue:  newValue,
		CreatedAt: s.Now(),
	})
}

func validateTitle(title string) (string, error) {
	title = strings.TrimSpace(title)
	if title == "" {
		return "", Validation("the title is required")
	}
	if len([]rune(title)) > maxTitleLength {
		return "", Validation("the title is too long (max %d characters)", maxTitleLength)
	}
	return title, nil
}

func validateDescription(description string) (string, error) {
	description = strings.TrimSpace(description)
	if len([]rune(description)) > maxDescLength {
		return "", Validation("the description is too long (max %d characters)", maxDescLength)
	}
	return description, nil
}

func validatePriority(priority string) (string, error) {
	priority = strings.ToLower(strings.TrimSpace(priority))
	if priority == "" {
		return "normal", nil
	}
	if !priorities[priority] {
		return "", Validation("priority must be low, normal or high")
	}
	return priority, nil
}

func deref(v *string) string {
	if v == nil {
		return ""
	}
	return *v
}
````

## Task HTTP handlers

`internal/http/task_handlers.go`

````go
package httpapi

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/rzhbadhon/teamboard/internal/service"
)

type createTaskRequest struct {
	TeamID      int64   `json:"team_id" binding:"required"`
	AssigneeID  int64   `json:"assignee_id" binding:"required"`
	Title       string  `json:"title" binding:"required"`
	Description string  `json:"description"`
	Priority    string  `json:"priority"`
	DueDate     *string `json:"due_date"`
}

type updateTaskRequest struct {
	Title       string  `json:"title" binding:"required"`
	Description string  `json:"description"`
	Priority    string  `json:"priority"`
	AssigneeID  int64   `json:"assignee_id" binding:"required"`
	DueDate     *string `json:"due_date"`
}

type taskStatusRequest struct {
	Status        string `json:"status" binding:"required"`
	BlockedReason string `json:"blocked_reason"`
}

type commentRequest struct {
	Body string `json:"body" binding:"required"`
}

type taskResponse struct {
	Task service.Task `json:"task"`
}

type tasksResponse struct {
	Tasks []service.Task `json:"tasks"`
}

type taskDetailsResponse struct {
	Task        service.Task         `json:"task"`
	Comments    []service.Comment    `json:"comments"`
	Attachments []service.Attachment `json:"attachments"`
	Activity    []service.Activity   `json:"activity"`
}

type commentResponse struct {
	Comment service.Comment `json:"comment"`
}

type peopleResponse struct {
	People []service.User `json:"people"`
}

func (s *Server) listTasks(c *gin.Context) {
	filter := service.TaskFilter{
		Status:   c.Query("status"),
		WeekDate: c.Query("week"),
		Bucket:   c.Query("bucket"),
	}
	if raw := c.Query("team_id"); raw != "" {
		id, err := strconv.ParseInt(raw, 10, 64)
		if err != nil || id <= 0 {
			writeError(c, http.StatusBadRequest, service.CodeValidation, "invalid team_id")
			return
		}
		filter.TeamID = &id
	}
	if raw := c.Query("assignee_id"); raw != "" {
		id, err := strconv.ParseInt(raw, 10, 64)
		if err != nil || id <= 0 {
			writeError(c, http.StatusBadRequest, service.CodeValidation, "invalid assignee_id")
			return
		}
		filter.AssigneeID = &id
	}
	actor, _ := currentUser(c)
	tasks, err := s.svc.ListTasks(c.Request.Context(), actor, filter)
	if err != nil {
		s.respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, tasksResponse{Tasks: tasks})
}

func (s *Server) createTask(c *gin.Context) {
	var req createTaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeError(c, http.StatusBadRequest, service.CodeValidation, "team_id, assignee_id and title are required")
		return
	}
	actor, _ := currentUser(c)
	task, err := s.svc.CreateTask(c.Request.Context(), actor, service.CreateTaskInput{
		TeamID:      req.TeamID,
		AssigneeID:  req.AssigneeID,
		Title:       req.Title,
		Description: req.Description,
		Priority:    req.Priority,
		DueDate:     req.DueDate,
	})
	if err != nil {
		s.respondError(c, err)
		return
	}
	c.JSON(http.StatusCreated, taskResponse{Task: task})
}

func (s *Server) getTask(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	actor, _ := currentUser(c)
	details, err := s.svc.GetTaskDetails(c.Request.Context(), actor, id)
	if err != nil {
		s.respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, taskDetailsResponse{
		Task: details.Task, Comments: details.Comments,
		Attachments: details.Attachments, Activity: details.Activity,
	})
}

func (s *Server) updateTask(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	var req updateTaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeError(c, http.StatusBadRequest, service.CodeValidation, "title and assignee_id are required")
		return
	}
	actor, _ := currentUser(c)
	task, err := s.svc.UpdateTask(c.Request.Context(), actor, id, service.UpdateTaskInput{
		Title:       req.Title,
		Description: req.Description,
		Priority:    req.Priority,
		AssigneeID:  req.AssigneeID,
		DueDate:     req.DueDate,
	})
	if err != nil {
		s.respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, taskResponse{Task: task})
}

func (s *Server) deleteTask(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	actor, _ := currentUser(c)
	if err := s.svc.DeleteTask(c.Request.Context(), actor, id); err != nil {
		s.respondError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (s *Server) changeTaskStatus(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	var req taskStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeError(c, http.StatusBadRequest, service.CodeValidation, "status is required")
		return
	}
	actor, _ := currentUser(c)
	task, err := s.svc.ChangeTaskStatus(c.Request.Context(), actor, id, req.Status, req.BlockedReason)
	if err != nil {
		s.respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, taskResponse{Task: task})
}

func (s *Server) approveTask(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	actor, _ := currentUser(c)
	task, err := s.svc.ApproveTask(c.Request.Context(), actor, id)
	if err != nil {
		s.respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, taskResponse{Task: task})
}

func (s *Server) addComment(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	var req commentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeError(c, http.StatusBadRequest, service.CodeValidation, "body is required")
		return
	}
	actor, _ := currentUser(c)
	comment, err := s.svc.AddComment(c.Request.Context(), actor, id, req.Body)
	if err != nil {
		s.respondError(c, err)
		return
	}
	c.JSON(http.StatusCreated, commentResponse{Comment: comment})
}

func (s *Server) listPeople(c *gin.Context) {
	actor, _ := currentUser(c)
	people, err := s.svc.ListPeople(c.Request.Context(), actor)
	if err != nil {
		s.respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, peopleResponse{People: people})
}
````

## Initial database migration

`migrations/00001_init.sql`

````sql
-- +goose Up
CREATE TABLE teams (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL UNIQUE,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE users (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    username TEXT NOT NULL UNIQUE,
    display_name TEXT NOT NULL,
    password_hash TEXT NOT NULL,
    role TEXT NOT NULL CHECK (role IN ('admin', 'lead', 'member', 'viewer')),
    team_id INTEGER REFERENCES teams(id) ON DELETE SET NULL,
    must_change_password INTEGER NOT NULL DEFAULT 0,
    disabled_at TIMESTAMP,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_users_team_id ON users(team_id);

CREATE TABLE sessions (
    id TEXT PRIMARY KEY,
    user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    csrf_token TEXT NOT NULL,
    expires_at TIMESTAMP NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_sessions_user_id ON sessions(user_id);
CREATE INDEX idx_sessions_expires_at ON sessions(expires_at);

CREATE TABLE settings (
    key TEXT PRIMARY KEY,
    value TEXT NOT NULL,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- +goose Down
DROP TABLE settings;
DROP TABLE sessions;
DROP TABLE users;
DROP TABLE teams;
````

## Team board page (frontend)

`web/src/pages/TeamBoardPage.tsx`

````tsx
import { DndContext, MouseSensor, useSensor, useSensors } from '@dnd-kit/core'
import type { DragEndEvent } from '@dnd-kit/core'
import { useCallback, useEffect, useState } from 'react'
import { useSearchParams } from 'react-router-dom'

import { apiRequest } from '../api/client'
import type { PeopleResponse, Task, TaskResponse, TaskStatus, Team, TeamsResponse, User } from '../api/types'
import { useAuth } from '../auth/context'
import { AnnouncementsPanel } from '../components/AnnouncementsPanel'
import { BoardColumn } from '../components/BoardColumn'
import { Icon } from '../components/Icon'
import { Modal } from '../components/Modal'
import { NewTaskForm } from '../components/NewTaskForm'
import { PageHeader } from '../components/Page'
import { TaskDetailsPanel } from '../components/TaskDetailsPanel'
import { strings } from '../i18n/strings'
import { canCreateTask, canChangeStatus, groupByStatus, startOfWeek, taskStatuses, todayString } from '../lib/tasks'

function message(err: unknown): string {
  return err instanceof Error ? err.message : strings.common.genericError
}

const bucketLabels: Record<string, string> = {
  done: strings.buckets.done,
  in_progress: strings.buckets.in_progress,
  blocked: strings.buckets.blocked,
  overdue: strings.buckets.overdue,
}

export function TeamBoardPage() {
  const { user, meta } = useAuth()
  const [searchParams] = useSearchParams()
  const [teams, setTeams] = useState<Team[]>([])
  const [people, setPeople] = useState<User[]>([])
  const [tasks, setTasks] = useState<Task[]>([])
  const [teamId, setTeamId] = useState<number | null>(null)
  const [personId, setPersonId] = useState('')
  const [weekDate, setWeekDate] = useState(searchParams.get('week') ?? todayString())
  const [bucket, setBucket] = useState(searchParams.get('bucket') ?? '')
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<string | null>(null)
  const [openTask, setOpenTask] = useState<number | null>(() => {
    const raw = searchParams.get('task')
    return raw ? Number(raw) : null
  })
  const [creating, setCreating] = useState(false)
  const [blockTarget, setBlockTarget] = useState<Task | null>(null)
  const [blockReason, setBlockReason] = useState('')

  // Leads only ever see their own team; everyone else can pick.
  useEffect(() => {
    if (user?.role === 'lead' && user.team_id !== null) setTeamId(user.team_id)
  }, [user])

  useEffect(() => {
    const bootstrap = async () => {
      try {
        const [teamsRes, peopleRes] = await Promise.all([
          apiRequest<TeamsResponse>('/teams'),
          apiRequest<PeopleResponse>('/people'),
        ])
        setTeams(teamsRes.teams)
        setPeople(peopleRes.people)
      } catch (err) {
        setError(message(err))
      }
    }
    void bootstrap()
  }, [])

  const loadTasks = useCallback(async () => {
    setLoading(true)
    setError(null)
    try {
      const params = new URLSearchParams()
      if (teamId !== null) params.set('team_id', String(teamId))
      if (personId) params.set('assignee_id', personId)
      if (weekDate) params.set('week', weekDate)
      if (bucket) params.set('bucket', bucket)
      const res = await apiRequest<{ tasks: Task[] }>(`/tasks?${params.toString()}`)
      setTasks(res.tasks)
    } catch (err) {
      setError(message(err))
    } finally {
      setLoading(false)
    }
  }, [teamId, personId, weekDate, bucket])

  useEffect(() => {
    void loadTasks()
  }, [loadTasks])

  const sensors = useSensors(useSensor(MouseSensor, { activationConstraint: { distance: 8 } }))

  if (!user) return null

  const moveTask = async (task: Task, to: TaskStatus, reason = '') => {
    setError(null)
    try {
      const res = await apiRequest<TaskResponse>(`/tasks/${task.id}/status`, {
        method: 'POST',
        body: JSON.stringify({ status: to, blocked_reason: reason }),
      })
      setTasks((current) => current.map((t) => (t.id === res.task.id ? res.task : t)))
      setBlockTarget(null)
      setBlockReason('')
    } catch (err) {
      setError(message(err))
    }
  }

  const requestStatus = (task: Task, to: TaskStatus) => {
    if (to === 'blocked') {
      setBlockTarget(task)
      setBlockReason('')
      return
    }
    void moveTask(task, to)
  }

  const onDragEnd = (event: DragEndEvent) => {
    const taskId = Number(event.active.id)
    const to = event.over?.id as TaskStatus | undefined
    const task = tasks.find((t) => t.id === taskId)
    if (!task || !to || task.status === to) return
    if (!canChangeStatus(user, task, to)) return
    requestStatus(task, to)
  }

  const groups = groupByStatus(tasks)
  const weekStart = startOfWeek(weekDate, meta?.week_start ?? 'sunday')
  const canCreate = canCreateTask(user, teamId)
  const isReadOnly = user.role === 'viewer'

  return (
    <div className="page">
      <PageHeader
        title={strings.pages.board.title}
        subtitle={strings.pages.board.subtitle}
        actions={
          canCreate ? (
            <button type="button" className="button button-primary" onClick={() => setCreating(true)}>
              <Icon name="plus" size={15} />
              {strings.board.newTask}
            </button>
          ) : undefined
        }
      />

      {error ? (
        <p className="form-error" role="alert">
          {error}
        </p>
      ) : null}

      <div className="filter-bar card">
        {user.role === 'admin' || user.role === 'viewer' ? (
          <label className="filter-field">
            <span>{strings.board.filterTeam}</span>
            <select value={teamId ?? ''} onChange={(e) => setTeamId(e.target.value ? Number(e.target.value) : null)}>
              <option value="">{strings.board.allTeams}</option>
              {teams.map((team) => (
                <option key={team.id} value={team.id}>
                  {team.name}
                </option>
              ))}
            </select>
          </label>
        ) : null}
        <label className="filter-field">
          <span>{strings.board.filterPerson}</span>
          <select value={personId} onChange={(e) => setPersonId(e.target.value)}>
            <option value="">{strings.board.allPeople}</option>
            {people.map((person) => (
              <option key={person.id} value={person.id}>
                {person.display_name}
              </option>
            ))}
          </select>
        </label>
        <label className="filter-field">
          <span>{strings.board.filterWeek}</span>
          <input type="date" value={weekDate} onChange={(e) => setWeekDate(e.target.value)} />
        </label>
        <div className="filter-spacer" />
        {bucket && bucketLabels[bucket] ? (
          <span className="badge badge-info filter-chip">
            {bucketLabels[bucket]}
            <button type="button" className="filter-chip-clear" aria-label={strings.common.close} onClick={() => setBucket('')}>
              ×
            </button>
          </span>
        ) : null}
        {isReadOnly ? <span className="badge badge-neutral">{strings.board.readOnly}</span> : null}
      </div>

      {loading ? (
        <p className="muted">{strings.common.loading}</p>
      ) : (
        <DndContext sensors={sensors} onDragEnd={onDragEnd}>
          <div className="board">
            {taskStatuses.map((status) => (
              <BoardColumn
                key={status}
                status={status}
                tasks={groups[status]}
                user={user}
                weekStart={weekStart}
                onOpen={(task) => setOpenTask(task.id)}
                onStatus={requestStatus}
              />
            ))}
          </div>
        </DndContext>
      )}

      {creating && teamId !== null ? (
        <Modal title={strings.newTask.title} onClose={() => setCreating(false)}>
          <NewTaskForm
            teamId={teamId}
            people={people.filter((person) => person.team_id === teamId)}
            onCreated={() => {
              setCreating(false)
              void loadTasks()
            }}
            onCancel={() => setCreating(false)}
          />
        </Modal>
      ) : null}

      {blockTarget ? (
        <Modal title={strings.board.dropBlockedTitle} onClose={() => setBlockTarget(null)}>
          <form
            className="block-form"
            onSubmit={(event) => {
              event.preventDefault()
              void moveTask(blockTarget, 'blocked', blockReason)
            }}
          >
            <p className="muted">{strings.board.dropBlockedHint}</p>
            <div className="field">
              <label htmlFor="board-block-reason">{strings.board.blockedReason}</label>
              <input
                id="board-block-reason"
                value={blockReason}
                placeholder={strings.board.reasonPlaceholder}
                onChange={(e) => setBlockReason(e.target.value)}
                autoFocus
              />
            </div>
            <div className="form-actions">
              <button type="submit" className="button button-primary" disabled={!blockReason.trim()}>
                {strings.board.confirmBlock}
              </button>
              <button type="button" className="button" onClick={() => setBlockTarget(null)}>
                {strings.common.cancel}
              </button>
            </div>
          </form>
        </Modal>
      ) : null}

      {user.role === 'lead' ? <AnnouncementsPanel /> : null}

      {openTask !== null ? (
        <TaskDetailsPanel
          taskId={openTask}
          onClose={() => setOpenTask(null)}
          onChanged={() => void loadTasks()}
        />
      ) : null}
    </div>
  )
}
````

## API client (frontend)

`web/src/api/client.ts`

````ts
import { parseErrorBody } from '../lib/errors'

let csrfToken: string | null = null

/** Keeps the CSRF token used for all state-changing requests. */
export function setCsrfToken(token: string | null): void {
  csrfToken = token
}

/** Returns the current CSRF token for non-JSON requests (uploads). */
export function getCsrfToken(): string | null {
  return csrfToken
}

export class ApiError extends Error {
  readonly status: number
  readonly code: string

  constructor(status: number, code: string, message: string) {
    super(message)
    this.name = 'ApiError'
    this.status = status
    this.code = code
  }
}

/** Thin JSON fetch wrapper for the versioned API under /api/v1. */
export async function apiRequest<T>(path: string, init: RequestInit = {}): Promise<T> {
  const headers = new Headers(init.headers)
  const method = (init.method ?? 'GET').toUpperCase()
  if (init.body !== undefined) headers.set('Content-Type', 'application/json')
  if (csrfToken && method !== 'GET' && method !== 'HEAD') {
    headers.set('X-CSRF-Token', csrfToken)
  }

  const response = await fetch(`/api/v1${path}`, { ...init, headers })
  if (response.status === 204) return undefined as T

  const text = await response.text()
  if (!response.ok) {
    const parsed = parseErrorBody(text)
    throw new ApiError(response.status, parsed.code, parsed.message)
  }
  return (text ? JSON.parse(text) : undefined) as T
}
````

## Design tokens

`web/src/styles/tokens.css`

````css
/* Teamboard design system — "Evergreen"
   Warm paper surfaces, deep pine navigation, teal accent. */
:root {
  /* ---------- Brand ---------- */
  --color-brand: 15 118 110;        /* teal-700 */
  --color-brand-hover: 13 100 93;   /* teal-800 */
  --color-brand-soft: 240 250 247;  /* mint-50 */
  --color-brand-text: 17 75 70;     /* deep teal */
  --color-brand-bright: 45 212 191; /* teal-400, dark surfaces */

  /* ---------- Neutrals ---------- */
  --color-surface: 255 255 255;
  --color-page: 247 246 242;        /* warm paper */
  --color-panel: 241 240 235;       /* soft stone */
  --color-panel-strong: 234 232 225;

  --color-border: 230 228 221;
  --color-border-hover: 200 196 187;

  --color-text-primary: 27 32 29;
  --color-text-secondary: 82 88 83;
  --color-text-muted: 137 143 136;

  /* ---------- Sidebar ---------- */
  --color-sidebar: 23 35 31;          /* deep pine */
  --color-sidebar-raised: 31 47 42;
  --color-sidebar-border: 48 63 57;
  --color-sidebar-text: 175 188 181;
  --color-sidebar-muted: 116 133 125;

  /* ---------- Semantic ---------- */
  --color-success: 22 128 90;
  --color-success-soft: 236 250 243;
  --color-success-text: 17 84 60;

  --color-warning: 180 113 15;
  --color-warning-soft: 253 246 231;
  --color-warning-text: 118 73 8;

  --color-danger: 190 54 54;
  --color-danger-soft: 253 240 240;
  --color-danger-text: 122 36 36;

  --color-info: 45 111 175;
  --color-info-soft: 238 246 253;
  --color-info-text: 28 74 120;

  /* ---------- Typography ---------- */
  --font-body: 'Inter', 'Noto Sans Bengali', system-ui, -apple-system, sans-serif;
  --font-heading: 'Inter', 'Noto Sans Bengali', system-ui, -apple-system, sans-serif;

  /* ---------- Spacing (4px base) ---------- */
  --space-0: 0px;
  --space-1: 4px;
  --space-2: 8px;
  --space-3: 12px;
  --space-4: 16px;
  --space-5: 20px;
  --space-6: 24px;
  --space-7: 32px;
  --space-8: 40px;
  --space-9: 48px;
  --space-10: 64px;

  /* ---------- Shape ---------- */
  --radius-sm: 6px;
  --radius-md: 8px;
  --radius-lg: 12px;
  --radius-xl: 16px;
  --radius-full: 9999px;

  /* ---------- Depth ---------- */
  --shadow-sm: 0 1px 2px rgb(23 35 31 / 0.05);
  --shadow-md: 0 4px 12px -2px rgb(23 35 31 / 0.09), 0 2px 4px -2px rgb(23 35 31 / 0.04);
  --shadow-lg: 0 24px 48px -16px rgb(23 35 31 / 0.28);

  /* ---------- Layout ---------- */
  --sidebar-width: 248px;
  --topbar-height: 64px;
  --touch-target: 44px;

  /* ---------- Transitions ---------- */
  --transition-fast: 140ms cubic-bezier(0.4, 0, 0.2, 1);
  --transition-base: 200ms cubic-bezier(0.4, 0, 0.2, 1);
}
````

## Application stylesheet

`web/src/styles/app.css`

````css
/* Teamboard — Evergreen UI
   Warm paper, deep pine navigation, teal accent. */

/* ---------- Base ---------- */
*,
*::before,
*::after {
  box-sizing: border-box;
}

html,
body,
#root {
  height: 100%;
}

body {
  margin: 0;
  background: rgb(var(--color-page));
  color: rgb(var(--color-text-primary));
  font-family: var(--font-body);
  font-size: 14px;
  line-height: 1.5;
  -webkit-font-smoothing: antialiased;
  text-rendering: optimizeLegibility;
}

h1,
h2,
h3,
h4 {
  font-family: var(--font-heading);
  font-weight: 600;
  margin: 0;
  color: rgb(var(--color-text-primary));
  letter-spacing: -0.02em;
}

h1 {
  font-size: 26px;
  line-height: 1.2;
}

h2 {
  font-size: 18px;
  line-height: 1.3;
}

h3 {
  font-size: 15px;
  line-height: 1.4;
}

p {
  margin: 0;
}

a {
  color: rgb(var(--color-brand));
  text-decoration: none;
}

button,
input,
select,
textarea {
  font: inherit;
  color: inherit;
}

button {
  font-family: var(--font-body);
}

::selection {
  background: rgb(var(--color-brand) / 0.18);
}

:focus-visible {
  outline: 2px solid rgb(var(--color-brand));
  outline-offset: 2px;
}

.muted {
  color: rgb(var(--color-text-muted));
}

.mono {
  font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
  font-size: 12px;
}

.small {
  font-size: 12px;
}

.visually-hidden {
  position: absolute;
  width: 1px;
  height: 1px;
  padding: 0;
  margin: -1px;
  overflow: hidden;
  clip: rect(0 0 0 0);
  white-space: nowrap;
  border: 0;
}

.skip-link {
  position: absolute;
  left: -9999px;
  top: 16px;
  z-index: 200;
  background: rgb(var(--color-surface));
  color: rgb(var(--color-text-primary));
  padding: 8px 14px;
  border-radius: var(--radius-md);
  border: 1px solid rgb(var(--color-border));
  font-size: 13px;
  font-weight: 500;
  box-shadow: var(--shadow-md);
}

.skip-link:focus {
  left: 16px;
}

/* ---------- App shell ---------- */
.app-shell {
  display: flex;
  min-height: 100vh;
}

.mobile-bar {
  display: none;
  align-items: center;
  gap: 10px;
  height: 58px;
  padding: 0 16px;
  background: rgb(var(--color-sidebar));
  border-bottom: 1px solid rgb(var(--color-sidebar-border));
  position: sticky;
  top: 0;
  z-index: 30;
}

.menu-toggle {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 34px;
  height: 34px;
  border: 1px solid rgb(255 255 255 / 0.14);
  border-radius: var(--radius-md);
  background: rgb(255 255 255 / 0.04);
  color: rgb(var(--color-sidebar-text));
  cursor: pointer;
  transition: background var(--transition-fast), color var(--transition-fast);
}

.menu-toggle:hover {
  background: rgb(255 255 255 / 0.09);
  color: #fff;
}

.brand {
  display: flex;
  align-items: center;
  gap: 10px;
}

.brand-mark {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 34px;
  height: 34px;
  border-radius: 9px;
  background: rgb(var(--color-brand));
  color: #fff;
  flex: none;
}

.brand-mark-large {
  width: 56px;
  height: 56px;
  border-radius: var(--radius-lg);
}

.brand-name {
  font-family: var(--font-heading);
  font-weight: 600;
  font-size: 16px;
  letter-spacing: -0.02em;
}

/* ---------- Sidebar ---------- */
.sidebar {
  width: var(--sidebar-width);
  flex: 0 0 var(--sidebar-width);
  background: rgb(var(--color-sidebar));
  color: rgb(var(--color-sidebar-text));
  display: flex;
  flex-direction: column;
  position: sticky;
  top: 0;
  height: 100vh;
  z-index: 30;
}

.sidebar-inner {
  display: flex;
  flex-direction: column;
  height: 100%;
  padding: 20px 14px 16px;
  min-height: 0;
}

.brand-row {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 2px 8px 0;
  margin-bottom: 28px;
}

.sidebar .brand-mark,
.mobile-bar .brand-mark,
.auth-aside .brand-mark {
  background: #fff;
  color: rgb(var(--color-sidebar));
}

.sidebar .brand-name,
.mobile-bar .brand-name,
.auth-aside .brand-name {
  color: #fff;
}

.nav-section-label {
  font-size: 10.5px;
  font-weight: 600;
  letter-spacing: 0.08em;
  text-transform: uppercase;
  color: rgb(var(--color-sidebar-muted));
  padding: 0 10px;
  margin-bottom: 8px;
}

.nav {
  display: flex;
  flex-direction: column;
  gap: 2px;
}

.nav-link {
  position: relative;
  display: flex;
  align-items: center;
  gap: 10px;
  min-height: 38px;
  padding: 0 10px;
  border-radius: var(--radius-md);
  color: rgb(var(--color-sidebar-text));
  font-size: 13px;
  font-weight: 500;
  text-decoration: none;
  transition: background var(--transition-fast), color var(--transition-fast);
}

.nav-link:hover {
  background: rgb(255 255 255 / 0.06);
  color: #fff;
}

.nav-link-active,
.nav-link-active:hover {
  background: rgb(var(--color-sidebar-raised));
  color: #fff;
}

.nav-link-active::before {
  content: '';
  position: absolute;
  left: -14px;
  top: 10px;
  bottom: 10px;
  width: 3px;
  border-radius: 0 3px 3px 0;
  background: rgb(var(--color-brand-bright));
}

.nav-link svg {
  flex: 0 0 18px;
  opacity: 0.85;
}

.nav-link-active svg {
  opacity: 1;
}

.sidebar-footer {
  margin-top: auto;
  padding-top: 14px;
  border-top: 1px solid rgb(var(--color-sidebar-border));
  display: flex;
  flex-direction: column;
  gap: 2px;
}

.signed-in {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 8px 8px 14px;
  min-width: 0;
}

.sidebar-avatar {
  width: 34px;
  height: 34px;
  border-radius: 50%;
  background: rgb(255 255 255 / 0.09);
  border: 1px solid rgb(255 255 255 / 0.12);
  color: #fff;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  font-size: 11px;
  font-weight: 600;
  letter-spacing: 0.02em;
  flex: none;
}

.signed-in-text {
  display: flex;
  flex-direction: column;
  gap: 1px;
  min-width: 0;
}

.signed-in-name {
  color: #fff;
  font-weight: 500;
  font-size: 13px;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.signed-in-meta {
  font-size: 11px;
  color: rgb(var(--color-sidebar-muted));
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.sidebar-action {
  display: flex;
  align-items: center;
  gap: 10px;
  width: 100%;
  padding: 8px 10px;
  border: 0;
  border-radius: var(--radius-md);
  background: none;
  color: rgb(var(--color-sidebar-text));
  text-align: left;
  font-size: 12.5px;
  font-weight: 500;
  text-decoration: none;
  cursor: pointer;
  transition: background var(--transition-fast), color var(--transition-fast);
}

.sidebar-action:hover {
  background: rgb(255 255 255 / 0.06);
  color: #fff;
}

.sidebar-action svg {
  flex: 0 0 16px;
  opacity: 0.85;
}

.sidebar :focus-visible {
  outline-color: rgb(var(--color-brand-bright));
}

.sidebar-scrim {
  display: none;
}

/* ---------- Notifications ---------- */
.notifications {
  position: relative;
  display: flex;
  flex-direction: column;
}

.notifications-button {
  position: relative;
}

.notifications-button span:not(.notifications-badge) {
  flex: 1;
  text-align: left;
}

.notifications-badge {
  min-width: 18px;
  height: 18px;
  padding: 0 5px;
  border-radius: 9px;
  background: rgb(var(--color-danger));
  color: #fff;
  font-size: 10px;
  font-weight: 600;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  flex: none;
}

.notifications-panel {
  position: absolute;
  left: 0;
  bottom: calc(100% + 8px);
  width: min(340px, calc(100vw - 32px));
  max-height: 60vh;
  overflow-y: auto;
  padding: 16px;
  z-index: 70;
  background: rgb(var(--color-surface));
  border: 1px solid rgb(var(--color-border));
  border-radius: 14px;
  box-shadow: var(--shadow-lg);
}

.panel-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  padding-bottom: 10px;
  margin-bottom: 8px;
  border-bottom: 1px solid rgb(var(--color-border));
}

.panel-header h2 {
  font-size: 14px;
  font-weight: 600;
}

.notification-list {
  list-style: none;
  margin: 0;
  padding: 0;
  display: flex;
  flex-direction: column;
  gap: 2px;
}

.notification-item {
  display: flex;
  flex-direction: column;
  gap: 3px;
  width: 100%;
  padding: 10px 12px;
  border: 0;
  border-radius: var(--radius-md);
  background: transparent;
  text-align: left;
  cursor: pointer;
  transition: background var(--transition-fast);
}

.notification-item:hover {
  background: rgb(var(--color-panel));
}

.notification-title {
  font-weight: 500;
  font-size: 12.5px;
  color: rgb(var(--color-text-primary));
}

.notification-body {
  font-size: 12px;
  color: rgb(var(--color-text-secondary));
}

.notification-time {
  font-size: 11px;
  color: rgb(var(--color-text-muted));
}

.notification-unread {
  background: rgb(var(--color-brand-soft));
  box-shadow: inset 2px 0 0 rgb(var(--color-brand));
}

.notification-unread:hover {
  background: rgb(var(--color-brand-soft));
}

/* ---------- Content ---------- */
.content {
  flex: 1;
  min-width: 0;
  padding: 28px 32px 48px;
}

.page {
  max-width: 1360px;
  margin: 0 auto;
  display: flex;
  flex-direction: column;
  gap: 22px;
}

.page-narrow {
  max-width: 600px;
}

.page-narrow-wide {
  max-width: 920px;
}

/* ---------- Page header ---------- */
.page-header {
  display: flex;
  align-items: flex-end;
  justify-content: space-between;
  gap: 16px;
  flex-wrap: wrap;
}

.page-header h1 {
  font-size: 25px;
  letter-spacing: -0.028em;
  margin: 0 0 3px;
}

.page-subtitle {
  color: rgb(var(--color-text-secondary));
  font-size: 13px;
  margin: 0;
}

.page-actions {
  display: flex;
  align-items: flex-end;
  gap: 10px;
  flex-wrap: wrap;
}

/* ---------- Buttons ---------- */
.button {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 7px;
  min-height: 36px;
  padding: 0 14px;
  border-radius: var(--radius-md);
  border: 1px solid rgb(var(--color-border));
  background: rgb(var(--color-surface));
  color: rgb(var(--color-text-primary));
  font-size: 13px;
  font-weight: 500;
  line-height: 1;
  text-decoration: none;
  cursor: pointer;
  transition: background var(--transition-fast), border-color var(--transition-fast),
    box-shadow var(--transition-fast), transform var(--transition-fast);
}

.button:hover:not(:disabled) {
  border-color: rgb(var(--color-border-hover));
  background: rgb(251 250 247);
}

.button:active:not(:disabled) {
  transform: translateY(1px);
}

.button:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}

.button-primary {
  background: rgb(var(--color-brand));
  border-color: rgb(var(--color-brand));
  color: #fff;
  box-shadow: 0 1px 2px rgb(var(--color-brand) / 0.28), inset 0 1px 0 rgb(255 255 255 / 0.08);
}

.button-primary:hover:not(:disabled) {
  background: rgb(var(--color-brand-hover));
  border-color: rgb(var(--color-brand-hover));
}

.button-ghost {
  background: transparent;
  border-color: transparent;
  color: rgb(var(--color-text-secondary));
}

.button-ghost:hover:not(:disabled) {
  background: rgb(var(--color-panel));
  color: rgb(var(--color-text-primary));
}

.button-danger-ghost {
  background: rgb(var(--color-danger-soft));
  border-color: rgb(var(--color-danger) / 0.2);
  color: rgb(var(--color-danger-text));
}

.button-danger-ghost:hover:not(:disabled) {
  background: rgb(var(--color-danger-soft));
  border-color: rgb(var(--color-danger) / 0.35);
}

.button-small {
  min-height: 30px;
  padding: 0 10px;
  font-size: 12px;
  border-radius: var(--radius-sm);
}

.button-block {
  width: 100%;
}

.icon-button {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 32px;
  height: 32px;
  padding: 0;
  border: 0;
  border-radius: var(--radius-md);
  background: none;
  color: rgb(var(--color-text-muted));
  cursor: pointer;
  transition: background var(--transition-fast), color var(--transition-fast);
}

.icon-button:hover {
  background: rgb(var(--color-panel));
  color: rgb(var(--color-text-primary));
}

/* ---------- Cards ---------- */
.card {
  background: rgb(var(--color-surface));
  border: 1px solid rgb(var(--color-border));
  border-radius: var(--radius-lg);
  box-shadow: var(--shadow-sm);
}

.card.interactive {
  transition: border-color var(--transition-base), box-shadow var(--transition-base);
}

.card.interactive:hover {
  border-color: rgb(var(--color-border-hover));
  box-shadow: var(--shadow-md);
}

.card.padded {
  padding: var(--space-6);
}

.card.padded-sm {
  padding: var(--space-4);
}

/* ---------- Forms ---------- */
.field {
  display: flex;
  flex-direction: column;
  gap: 6px;
  min-width: 0;
}

.field label {
  font-weight: 500;
  font-size: 12px;
  color: rgb(var(--color-text-secondary));
}

.field input,
.field select,
.field textarea {
  width: 100%;
  min-height: 38px;
  padding: 0 11px;
  border: 1px solid rgb(var(--color-border));
  border-radius: var(--radius-md);
  background: rgb(var(--color-surface));
  color: rgb(var(--color-text-primary));
  font-size: 13px;
  transition: border-color var(--transition-fast), box-shadow var(--transition-fast);
}

.field textarea {
  min-height: 96px;
  padding: 9px 11px;
  resize: vertical;
  line-height: 1.5;
}

.field input::placeholder,
.field textarea::placeholder {
  color: rgb(var(--color-text-muted));
}

.field input:focus,
.field select:focus,
.field textarea:focus {
  border-color: rgb(var(--color-brand));
  box-shadow: 0 0 0 3px rgb(var(--color-brand) / 0.12);
  outline: none;
}

.field select:disabled,
.field input:disabled,
.field textarea:disabled {
  background: rgb(var(--color-panel));
  color: rgb(var(--color-text-muted));
  cursor: not-allowed;
}

.field-hint {
  font-size: 11.5px;
  color: rgb(var(--color-text-muted));
}

.field-row {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 14px;
}

.form-card {
  padding: 20px;
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.form-inline {
  display: flex;
  flex-direction: row;
  flex-wrap: wrap;
  align-items: flex-end;
  gap: 12px;
}

.form-inline h2 {
  align-self: center;
  font-size: 15px;
  font-weight: 600;
  margin-right: 4px;
}

.form-inline .field {
  flex: 1 1 200px;
}

.form-actions {
  display: flex;
  gap: 8px;
  flex-wrap: wrap;
}

.form-error {
  color: rgb(var(--color-danger-text));
  background: rgb(var(--color-danger-soft));
  border: 1px solid rgb(var(--color-danger) / 0.2);
  border-radius: var(--radius-md);
  padding: 9px 12px;
  font-size: 12.5px;
}

/* ---------- Badges ---------- */
.badge {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  padding: 2px 7px;
  border-radius: var(--radius-sm);
  font-size: 11px;
  font-weight: 500;
  white-space: nowrap;
}

.badge-neutral {
  background: rgb(var(--color-panel));
  border: 1px solid rgb(var(--color-border));
  color: rgb(var(--color-text-secondary));
}

.badge-brand {
  background: rgb(var(--color-brand-soft));
  color: rgb(var(--color-brand-text));
}

.badge-success {
  background: rgb(var(--color-success-soft));
  color: rgb(var(--color-success-text));
}

.badge-warning {
  background: rgb(var(--color-warning-soft));
  color: rgb(var(--color-warning-text));
}

.badge-danger {
  background: rgb(var(--color-danger-soft));
  color: rgb(var(--color-danger-text));
}

.badge-info {
  background: rgb(var(--color-info-soft));
  color: rgb(var(--color-info-text));
}

.badge-status-todo {
  background: rgb(var(--color-panel));
  color: rgb(var(--color-text-secondary));
}

.badge-status-doing,
.badge-status-review {
  background: rgb(var(--color-info-soft));
  color: rgb(var(--color-info-text));
}

.badge-status-blocked {
  background: rgb(var(--color-warning-soft));
  color: rgb(var(--color-warning-text));
}

.badge-status-done {
  background: rgb(var(--color-success-soft));
  color: rgb(var(--color-success-text));
}

.badge-priority-low {
  background: rgb(var(--color-panel));
  color: rgb(var(--color-text-secondary));
}

.badge-priority-normal {
  background: rgb(var(--color-info-soft));
  color: rgb(var(--color-info-text));
}

.badge-priority-high {
  background: rgb(var(--color-danger-soft));
  color: rgb(var(--color-danger-text));
}

/* ---------- Tables ---------- */
.table-card {
  padding: 8px 20px 12px;
}

.table-wrap {
  overflow-x: auto;
}

.table {
  width: 100%;
  border-collapse: collapse;
}

.table th {
  text-align: left;
  font-size: 11.5px;
  color: rgb(var(--color-text-muted));
  font-weight: 500;
  padding: 10px 8px;
  border-bottom: 1px solid rgb(var(--color-border));
  white-space: nowrap;
}

.table td {
  padding: 12px 8px;
  border-bottom: 1px solid rgb(var(--color-border));
  vertical-align: middle;
  font-size: 13px;
}

.table tr:last-child td {
  border-bottom: 0;
}

.table tbody tr {
  transition: background var(--transition-fast);
}

.table tbody tr:hover {
  background: rgb(var(--color-page));
}

.row-disabled td {
  opacity: 0.55;
}

.row-actions {
  display: flex;
  gap: 6px;
  flex-wrap: wrap;
  justify-content: flex-end;
}

.cell-right {
  text-align: right;
}

/* ---------- Notices ---------- */
.notice {
  padding: 10px 13px;
  border-radius: var(--radius-md);
  border: 1px solid transparent;
  font-size: 13px;
}

.notice-info {
  background: rgb(var(--color-info-soft));
  border-color: rgb(var(--color-info) / 0.2);
  color: rgb(var(--color-info-text));
}

.notice-success {
  background: rgb(var(--color-success-soft));
  border-color: rgb(var(--color-success) / 0.2);
  color: rgb(var(--color-success-text));
}

.notice-warning {
  background: rgb(var(--color-warning-soft));
  border-color: rgb(var(--color-warning) / 0.2);
  color: rgb(var(--color-warning-text));
}

/* ---------- Loaders ---------- */
.full-page-loader {
  min-height: 60vh;
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 10px;
  color: rgb(var(--color-text-muted));
}

.spinner {
  width: 18px;
  height: 18px;
  border-radius: 50%;
  border: 2px solid rgb(var(--color-border));
  border-top-color: rgb(var(--color-brand));
  animation: spin 0.8s linear infinite;
}

@keyframes spin {
  to {
    transform: rotate(360deg);
  }
}

/* ---------- Task board ---------- */
.filter-bar {
  display: flex;
  align-items: flex-end;
  gap: 14px;
  flex-wrap: wrap;
  padding: 12px 16px;
  background: rgb(var(--color-surface));
  border: 1px solid rgb(var(--color-border));
  border-radius: var(--radius-lg);
  box-shadow: var(--shadow-sm);
}

.filter-field {
  display: flex;
  flex-direction: column;
  gap: 5px;
  min-width: 140px;
  font-size: 11.5px;
  font-weight: 500;
  color: rgb(var(--color-text-secondary));
}

.filter-field select,
.filter-field input {
  min-height: 34px;
  padding: 0 9px;
  border: 1px solid rgb(var(--color-border));
  border-radius: var(--radius-sm);
  background: rgb(var(--color-surface));
  color: rgb(var(--color-text-primary));
  font-size: 12.5px;
  font-weight: 400;
  transition: border-color var(--transition-fast), box-shadow var(--transition-fast);
}

.filter-field select:focus,
.filter-field input:focus {
  border-color: rgb(var(--color-brand));
  box-shadow: 0 0 0 3px rgb(var(--color-brand) / 0.12);
  outline: none;
}

.filter-spacer {
  flex: 1;
}

.filter-chip {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  align-self: center;
}

.filter-chip-clear {
  border: 0;
  background: none;
  color: inherit;
  cursor: pointer;
  padding: 0;
  font-size: 15px;
  line-height: 1;
}

.board {
  display: grid;
  grid-template-columns: repeat(5, minmax(0, 1fr));
  gap: 12px;
  align-items: stretch;
}

.board-column {
  background: rgb(var(--color-panel));
  border: 1px solid rgb(var(--color-border));
  border-radius: var(--radius-lg);
  padding: 10px;
  min-height: clamp(300px, calc(100vh - 350px), 640px);
  display: flex;
  flex-direction: column;
  gap: 8px;
  transition: border-color var(--transition-fast), background var(--transition-fast),
    box-shadow var(--transition-fast);
}

.board-column-over {
  border-color: rgb(var(--color-brand));
  background: rgb(var(--color-brand-soft));
  box-shadow: 0 0 0 3px rgb(var(--color-brand) / 0.1);
}

.board-column-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  padding: 3px 4px 5px;
}

.board-column-title {
  display: flex;
  align-items: center;
  gap: 7px;
  font-family: var(--font-body);
  font-size: 12.5px;
  font-weight: 600;
  letter-spacing: 0;
  color: rgb(var(--color-text-secondary));
}

.status-dot {
  width: 7px;
  height: 7px;
  border-radius: 50%;
  background: currentColor;
  flex: none;
}

.board-column[data-status='todo'] .status-dot {
  color: rgb(var(--color-text-muted));
}

.board-column[data-status='doing'] .status-dot {
  color: rgb(var(--color-info));
}

.board-column[data-status='blocked'] .status-dot {
  color: rgb(var(--color-warning));
}

.board-column[data-status='review'] .status-dot {
  color: rgb(var(--color-brand));
}

.board-column[data-status='done'] .status-dot {
  color: rgb(var(--color-success));
}

.board-count {
  min-width: 20px;
  height: 20px;
  padding: 0 6px;
  border-radius: var(--radius-sm);
  background: rgb(var(--color-surface));
  border: 1px solid rgb(var(--color-border));
  color: rgb(var(--color-text-muted));
  font-size: 11px;
  font-weight: 500;
  display: inline-flex;
  align-items: center;
  justify-content: center;
}

.board-column-body {
  display: flex;
  flex-direction: column;
  gap: 8px;
  min-height: 60px;
  flex: 1;
}

.board-empty {
  padding: 18px 8px;
  text-align: center;
  color: rgb(var(--color-text-muted));
  font-size: 12px;
  border: 1px dashed rgb(var(--color-border-hover));
  border-radius: var(--radius-md);
  background: rgb(255 255 255 / 0.35);
}

/* Task card */
.task-card {
  background: rgb(var(--color-surface));
  border: 1px solid rgb(var(--color-border));
  border-radius: 9px;
  padding: 11px 12px 10px;
  display: flex;
  flex-direction: column;
  gap: 7px;
  cursor: pointer;
  box-shadow: 0 1px 2px rgb(23 35 31 / 0.05);
  transition: border-color var(--transition-fast), box-shadow var(--transition-fast),
    transform var(--transition-fast);
}

.task-card:hover {
  border-color: rgb(var(--color-border-hover));
  box-shadow: var(--shadow-md);
  transform: translateY(-1px);
}

.task-card-dragging {
  opacity: 0.9;
  box-shadow: var(--shadow-lg);
  cursor: grabbing;
  transform: rotate(1.5deg);
}

.task-card-top {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 6px;
  min-height: 15px;
}

.task-priority {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  font-size: 10.5px;
  font-weight: 600;
  letter-spacing: 0.01em;
  color: rgb(var(--color-text-muted));
}

.task-priority-dot {
  width: 6px;
  height: 6px;
  border-radius: 50%;
  background: currentColor;
  flex: none;
}

.task-priority-normal {
  color: rgb(var(--color-info));
}

.task-priority-high {
  color: rgb(var(--color-danger));
}

.task-flag {
  font-size: 10px;
  font-weight: 600;
  color: rgb(var(--color-warning-text));
  background: rgb(var(--color-warning-soft));
  border-radius: 4px;
  padding: 1px 5px;
  white-space: nowrap;
}

.task-title {
  font-family: var(--font-body);
  font-weight: 500;
  font-size: 13px;
  line-height: 1.4;
  letter-spacing: 0;
  color: rgb(var(--color-text-primary));
  overflow-wrap: anywhere;
  display: -webkit-box;
  -webkit-line-clamp: 3;
  -webkit-box-orient: vertical;
  overflow: hidden;
}

.task-block-reason {
  font-size: 11px;
  line-height: 1.35;
  color: rgb(var(--color-warning-text));
  background: rgb(var(--color-warning-soft));
  border-radius: var(--radius-sm);
  padding: 5px 7px;
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
}

.task-footer {
  display: flex;
  align-items: center;
  gap: 6px;
  margin-top: 1px;
  font-size: 11px;
  color: rgb(var(--color-text-muted));
  min-width: 0;
}

.task-meta {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 4px 8px;
  font-size: 11.5px;
  color: rgb(var(--color-text-muted));
}

.avatar {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  border-radius: 50%;
  background: rgb(var(--color-brand-soft));
  color: rgb(var(--color-brand-text));
  font-size: 9px;
  font-weight: 600;
  flex: none;
}

.avatar-sm {
  width: 20px;
  height: 20px;
}

.task-assignee {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  min-width: 0;
}

.task-due {
  margin-left: auto;
  display: inline-flex;
  align-items: center;
  gap: 3px;
  white-space: nowrap;
  color: rgb(var(--color-text-muted));
}

.task-due-overdue,
.text-overdue {
  color: rgb(var(--color-danger-text));
  font-weight: 500;
}

.card-move {
  display: none;
  min-height: 32px;
  border: 1px solid rgb(var(--color-border));
  border-radius: var(--radius-sm);
  background: rgb(var(--color-surface));
  font-size: 12px;
}

/* ---------- Modals ---------- */
.modal-backdrop {
  position: fixed;
  inset: 0;
  background: rgb(19 28 24 / 0.45);
  z-index: 80;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 16px;
  backdrop-filter: blur(3px);
}

.modal {
  width: 100%;
  max-width: 540px;
  max-height: 90vh;
  overflow-y: auto;
  padding: 24px;
  background: rgb(var(--color-surface));
  border-radius: var(--radius-xl);
  border: 1px solid rgb(var(--color-border));
  box-shadow: var(--shadow-lg);
}

.modal-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  margin-bottom: 20px;
}

.modal-header h2 {
  font-size: 17px;
}

.new-task-form,
.block-form,
.edit-form {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

/* Task details drawer */
.drawer-backdrop {
  position: fixed;
  inset: 0;
  background: rgb(19 28 24 / 0.45);
  z-index: 80;
  display: flex;
  justify-content: flex-end;
  backdrop-filter: blur(3px);
}

.drawer {
  width: min(600px, 100%);
  height: 100%;
  background: rgb(var(--color-surface));
  overflow-y: auto;
  padding: 24px 26px 40px;
  display: flex;
  flex-direction: column;
  gap: 20px;
  box-shadow: var(--shadow-lg);
  border-left: 1px solid rgb(var(--color-border));
}

.drawer-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  margin-bottom: 0;
}

.drawer-header h2 {
  font-size: 15px;
  color: rgb(var(--color-text-secondary));
  font-weight: 500;
}

.drawer-title-row {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 12px;
}

.drawer-task-title {
  font-size: 22px;
  line-height: 1.25;
  letter-spacing: -0.02em;
  overflow-wrap: anywhere;
}

.task-description {
  color: rgb(var(--color-text-secondary));
  white-space: pre-wrap;
  font-size: 13px;
  line-height: 1.55;
}

.meta-grid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 12px 16px;
  margin: 0;
  padding: 14px;
  background: rgb(var(--color-page));
  border-radius: var(--radius-lg);
  border: 1px solid rgb(var(--color-border));
}

.meta-grid dt {
  font-size: 11px;
  font-weight: 500;
  color: rgb(var(--color-text-muted));
  margin-bottom: 2px;
}

.meta-grid dd {
  margin: 0;
  font-weight: 500;
  color: rgb(var(--color-text-primary));
  font-size: 13px;
}

.drawer-actions {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}

.status-actions {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 8px;
}

.status-actions .button {
  border-color: rgb(var(--color-border));
  background: rgb(var(--color-surface));
  color: rgb(var(--color-text-primary));
}

.status-actions .button:hover:not(:disabled) {
  border-color: rgb(var(--color-border-hover));
  background: rgb(var(--color-page));
}

.status-actions-label {
  font-size: 12px;
  color: rgb(var(--color-text-muted));
  font-weight: 500;
}

.drawer-section {
  border-top: 1px solid rgb(var(--color-border));
  padding-top: 18px;
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.drawer-section h3 {
  font-size: 14px;
  color: rgb(var(--color-text-primary));
}

/* ---------- Lists ---------- */
.comment-list,
.activity-list,
.week-list,
.attention-list,
.team-progress-list,
.announcement-list,
.notification-list,
.attachment-list {
  list-style: none;
  margin: 0;
  padding: 0;
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.comment,
.activity-list li,
.announcement,
.attachment-item {
  background: rgb(var(--color-page));
  border: 1px solid rgb(var(--color-border));
  border-radius: var(--radius-md);
  padding: 11px 12px;
  transition: border-color var(--transition-fast), background var(--transition-fast);
}

.comment:hover,
.activity-list li:hover,
.announcement:hover,
.attachment-item:hover {
  border-color: rgb(var(--color-border-hover));
}

.comment-header {
  display: flex;
  justify-content: space-between;
  gap: 8px;
  font-size: 12px;
  margin-bottom: 4px;
}

.comment p {
  white-space: pre-wrap;
  font-size: 13px;
  line-height: 1.5;
}

.comment-form {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.comment-form textarea {
  width: 100%;
  padding: 9px 11px;
  border: 1px solid rgb(var(--color-border));
  border-radius: var(--radius-md);
  resize: vertical;
  font-size: 13px;
  font-family: inherit;
  line-height: 1.5;
}

.comment-form textarea:focus {
  border-color: rgb(var(--color-brand));
  box-shadow: 0 0 0 3px rgb(var(--color-brand) / 0.12);
  outline: none;
}

.activity-list li {
  display: flex;
  align-items: flex-start;
  gap: 9px;
}

.activity-dot {
  width: 6px;
  height: 6px;
  margin-top: 7px;
  border-radius: 50%;
  background: rgb(var(--color-brand));
  flex: 0 0 6px;
}

.activity-list p {
  font-size: 12.5px;
}

.link-button {
  border: 0;
  background: none;
  padding: 0;
  text-align: left;
  font-weight: 500;
  font-size: 13px;
  color: rgb(var(--color-text-primary));
  cursor: pointer;
  transition: color var(--transition-fast);
}

.link-button:hover {
  color: rgb(var(--color-brand));
  text-decoration: underline;
  text-underline-offset: 2px;
}

.link-button.small {
  font-size: 12px;
  color: rgb(var(--color-brand));
  font-weight: 500;
}

/* ---------- My week ---------- */
.week-card {
  padding: 20px;
  display: flex;
  flex-direction: column;
  gap: 14px;
}

.week-card h2 {
  font-size: 15px;
  font-weight: 600;
}

.week-row {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 12px;
  padding: 11px 0;
  border-bottom: 1px solid rgb(var(--color-border));
  flex-wrap: wrap;
}

.week-row:last-child {
  border-bottom: 0;
}

.week-row-main {
  display: flex;
  flex-direction: column;
  gap: 5px;
  min-width: 0;
}

.week-row-actions {
  display: flex;
  gap: 6px;
  flex-wrap: wrap;
}

/* ---------- Overview ---------- */
.stat-grid {
  display: grid;
  grid-template-columns: repeat(4, 1fr);
  gap: 12px;
}

.stat-card {
  padding: 18px 20px;
  display: flex;
  flex-direction: column;
  gap: 10px;
  text-decoration: none;
  color: inherit;
  border: 1px solid rgb(var(--color-border));
  border-radius: var(--radius-lg);
  background: rgb(var(--color-surface));
  box-shadow: var(--shadow-sm);
  transition: border-color var(--transition-base), box-shadow var(--transition-base),
    transform var(--transition-base);
}

.stat-card:hover {
  border-color: rgb(var(--color-border-hover));
  box-shadow: var(--shadow-md);
  transform: translateY(-2px);
}

.stat-label {
  display: inline-flex;
  align-items: center;
  gap: 7px;
  font-size: 12px;
  color: rgb(var(--color-text-secondary));
  font-weight: 500;
}

.stat-label::before {
  content: '';
  width: 7px;
  height: 7px;
  border-radius: 50%;
  background: currentColor;
  flex: none;
}

.stat-done .stat-label {
  color: rgb(var(--color-success));
}

.stat-in_progress .stat-label {
  color: rgb(var(--color-info));
}

.stat-blocked .stat-label {
  color: rgb(var(--color-warning));
}

.stat-overdue .stat-label {
  color: rgb(var(--color-danger));
}

.stat-value {
  font-family: var(--font-heading);
  font-size: 32px;
  font-weight: 600;
  line-height: 1;
  letter-spacing: -0.035em;
  color: rgb(var(--color-text-primary));
  font-variant-numeric: tabular-nums;
}

.overview-grid {
  display: grid;
  grid-template-columns: 1.55fr 1fr;
  gap: 16px;
  align-items: start;
}

.overview-left {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.panel {
  padding: 20px;
  display: flex;
  flex-direction: column;
  gap: 16px;
  background: rgb(var(--color-surface));
  border: 1px solid rgb(var(--color-border));
  border-radius: var(--radius-lg);
  box-shadow: var(--shadow-sm);
}

.panel h2 {
  font-size: 14.5px;
  font-weight: 600;
  letter-spacing: -0.01em;
}

.team-progress {
  display: flex;
  flex-direction: column;
  gap: 7px;
}

.team-progress-list {
  gap: 14px;
}

.team-progress-header {
  display: flex;
  justify-content: space-between;
  gap: 8px;
  font-size: 12.5px;
}

.attention-item {
  padding: 11px 0;
  border-bottom: 1px solid rgb(var(--color-border));
  display: flex;
  flex-direction: column;
  gap: 5px;
}

.attention-item:last-child {
  border-bottom: 0;
  padding-bottom: 0;
}

.progress-track {
  height: 6px;
  background: rgb(var(--color-panel));
  border-radius: 3px;
  overflow: hidden;
}

.progress-fill {
  height: 100%;
  background: rgb(var(--color-success));
  border-radius: 3px;
  transition: width var(--transition-base);
}

/* ---------- Announcements ---------- */
.announcements-card {
  padding: 20px;
  display: flex;
  flex-direction: column;
  gap: 16px;
  background: rgb(var(--color-surface));
  border: 1px solid rgb(var(--color-border));
  border-radius: var(--radius-lg);
  box-shadow: var(--shadow-sm);
}

.announcement-form {
  display: flex;
  flex-direction: column;
  gap: 12px;
  padding: 14px;
  background: rgb(var(--color-page));
  border: 1px solid rgb(var(--color-border));
  border-radius: var(--radius-md);
}

.announcement-header {
  display: flex;
  justify-content: space-between;
  gap: 8px;
  flex-wrap: wrap;
}

.announcement-body {
  color: rgb(var(--color-text-secondary));
  white-space: pre-wrap;
  font-size: 13px;
  line-height: 1.5;
}

.announcement-meta {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
}

/* ---------- Empty states ---------- */
.empty-state,
.coming-soon {
  padding: 40px;
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: 12px;
}

.empty-state p,
.coming-soon p {
  color: rgb(var(--color-text-secondary));
  max-width: 65ch;
  font-size: 13px;
}

/* ---------- Auth ---------- */
.auth-page {
  min-height: 100vh;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 32px;
  background: rgb(var(--color-page));
}

.auth-shell {
  width: 100%;
  max-width: 1080px;
  min-height: 640px;
  display: grid;
  grid-template-columns: minmax(0, 1.05fr) minmax(0, 0.95fr);
  background: rgb(var(--color-surface));
  border: 1px solid rgb(var(--color-border));
  border-radius: 20px;
  overflow: hidden;
  box-shadow: var(--shadow-lg);
}

.auth-aside {
  position: relative;
  overflow: hidden;
  background: rgb(var(--color-sidebar));
  color: rgb(var(--color-sidebar-text));
  padding: 40px 44px;
  display: flex;
  flex-direction: column;
  gap: 32px;
}

.auth-aside-top {
  position: relative;
  z-index: 1;
}

.auth-aside-copy {
  position: relative;
  z-index: 1;
  margin-top: auto;
  max-width: 430px;
}

.auth-headline {
  color: #fff;
  font-family: var(--font-heading);
  font-size: 38px;
  font-weight: 600;
  line-height: 1.12;
  letter-spacing: -0.032em;
  max-width: 17ch;
  margin-bottom: 14px;
}

.auth-aside-copy p:not(.auth-headline) {
  color: rgb(var(--color-sidebar-text));
  font-size: 14px;
  line-height: 1.6;
  max-width: 40ch;
}

.auth-highlights {
  position: relative;
  z-index: 1;
  list-style: none;
  margin: 0;
  padding: 0;
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.auth-highlights li {
  display: flex;
  gap: 10px;
}

.auth-highlight-icon {
  color: rgb(var(--color-brand-bright));
  flex: none;
  margin-top: 1px;
}

.auth-highlights span {
  display: block;
  color: #fff;
  font-size: 13px;
  font-weight: 500;
  margin-bottom: 2px;
}

.auth-highlights p {
  color: rgb(var(--color-sidebar-muted));
  font-size: 12.5px;
  line-height: 1.45;
}

.auth-watermark {
  display: none;
}

.auth-main {
  display: flex;
  flex-direction: column;
  justify-content: center;
  padding: 48px 44px;
  background: rgb(var(--color-surface));
}

.auth-mobile-brand {
  display: none;
}

.auth-card {
  width: 100%;
  max-width: 340px;
  margin: 0 auto;
  display: flex;
  flex-direction: column;
  gap: 24px;
  padding: 0;
  background: transparent;
  border: 0;
  box-shadow: none;
}

.auth-card-header h1 {
  font-size: 24px;
  letter-spacing: -0.025em;
  margin-bottom: 6px;
}

.auth-card-header p {
  font-size: 13px;
  color: rgb(var(--color-text-secondary));
}

.auth-card form {
  display: flex;
  flex-direction: column;
  gap: 14px;
}

.auth-card .button-block {
  min-height: 40px;
  margin-top: 4px;
}

.auth-footer {
  font-size: 12px;
  color: rgb(var(--color-text-muted));
  text-align: center;
}

/* ---------- Attachments ---------- */
.attachment-item {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  padding: 10px 12px;
  flex-wrap: wrap;
}

.attachment-form {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: 6px;
}

.attachment-form input[type='file'] {
  max-width: 100%;
  font-size: 12px;
}

/* ---------- Responsive ---------- */
@media (max-width: 1160px) {
  .stat-grid {
    grid-template-columns: repeat(2, 1fr);
  }

  .overview-grid {
    grid-template-columns: 1fr;
  }

  .board {
    grid-template-columns: repeat(5, 236px);
    overflow-x: auto;
    padding: 0 2px 10px;
    scrollbar-width: thin;
    scrollbar-color: rgb(var(--color-border-hover)) transparent;
  }

  .board::-webkit-scrollbar {
    height: 8px;
  }

  .board::-webkit-scrollbar-thumb {
    background: rgb(var(--color-border-hover));
    border-radius: 4px;
  }

  .board::-webkit-scrollbar-track {
    background: transparent;
  }
}

@media (max-width: 900px) {
  .app-shell {
    flex-direction: column;
  }

  .mobile-bar {
    display: flex;
  }

  .sidebar {
    position: fixed;
    left: 0;
    top: 0;
    height: 100vh;
    width: 268px;
    z-index: 100;
    transform: translateX(-100%);
    transition: transform var(--transition-base);
    box-shadow: var(--shadow-lg);
  }

  .sidebar-open {
    transform: translateX(0);
  }

  .sidebar-scrim {
    display: block;
    position: fixed;
    inset: 0;
    z-index: 90;
    border: 0;
    padding: 0;
    background: rgb(19 28 24 / 0.45);
    cursor: pointer;
  }

  .content {
    padding: 20px 18px 40px;
  }

  .page {
    gap: 18px;
  }

  .board {
    grid-template-columns: repeat(5, 252px);
  }

  .form-inline {
    flex-direction: column;
    align-items: stretch;
  }

  .form-inline h2 {
    align-self: flex-start;
  }

  .field-row {
    grid-template-columns: 1fr;
  }

  .drawer {
    width: 100%;
  }

  .meta-grid {
    grid-template-columns: 1fr;
  }

  .auth-page {
    padding: 16px;
  }

  .auth-shell {
    grid-template-columns: 1fr;
    min-height: 0;
    border-radius: var(--radius-xl);
  }

  .auth-aside {
    display: none;
  }

  .auth-main {
    padding: 40px 24px;
  }

  .auth-mobile-brand {
    display: flex;
    align-items: center;
    gap: 9px;
    margin-bottom: 36px;
  }

  .auth-mobile-brand .brand-name {
    color: rgb(var(--color-text-primary));
  }
}

@media (max-width: 640px) {
  .page-header {
    align-items: flex-start;
  }

  .page-header h1 {
    font-size: 23px;
  }

  .page-actions {
    width: 100%;
  }

  .page-actions .filter-field {
    flex: 1;
  }

  .page-actions .button {
    width: 100%;
    justify-content: center;
  }

  .stat-grid {
    grid-template-columns: 1fr;
  }

  .filter-field {
    flex: 1 1 100%;
    min-width: 0;
  }

  .filter-spacer {
    display: none;
  }

  .button {
    min-height: 40px;
  }

  .card-move {
    display: block;
    width: 100%;
  }

  .week-row-actions {
    width: 100%;
  }

  .week-row-actions .button {
    flex: 1;
  }

  .auth-page {
    padding: 0;
  }

  .auth-shell {
    border: 0;
    border-radius: 0;
    min-height: 100vh;
    box-shadow: none;
  }
}
````
