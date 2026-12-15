package httpapi

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/rzhbadhon/Teamboard/internal/service"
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
