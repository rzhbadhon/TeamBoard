package service

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"github.com/rzhbadhon/Teamboard/internal/policy"
	"github.com/rzhbadhon/Teamboard/internal/store"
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
	CommentsCount int64      `json:"comments_count"`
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
		view.CommentsCount = row.CommentsCount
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
	view := s.taskView(stored, row.AssigneeName, row.TeamName)
	view.CommentsCount = row.CommentsCount
	return view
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
