package httpapi

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/rzhbadhon/teamboard/internal/service"
)

type createUserRequest struct {
	Username    string `json:"username" binding:"required"`
	DisplayName string `json:"display_name" binding:"required"`
	Password    string `json:"password" binding:"required"`
	Role        string `json:"role" binding:"required"`
	TeamID      *int64 `json:"team_id"`
}

type updateUserRequest struct {
	DisplayName string `json:"display_name" binding:"required"`
	Role        string `json:"role" binding:"required"`
	TeamID      *int64 `json:"team_id"`
}

type resetPasswordRequest struct {
	NewPassword string `json:"new_password" binding:"required"`
}

type userResponse struct {
	User service.User `json:"user"`
}

type usersResponse struct {
	Users []service.User `json:"users"`
}

func (s *Server) listUsers(c *gin.Context) {
	actor, _ := currentUser(c)
	users, err := s.svc.ListUsers(c.Request.Context(), actor)
	if err != nil {
		s.respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, usersResponse{Users: users})
}

func (s *Server) createUser(c *gin.Context) {
	var req createUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeError(c, http.StatusBadRequest, service.CodeValidation, "username, display name, password and role are required")
		return
	}
	actor, _ := currentUser(c)
	created, err := s.svc.CreateUser(c.Request.Context(), actor, service.CreateUserInput{
		Username:    req.Username,
		DisplayName: req.DisplayName,
		Password:    req.Password,
		Role:        req.Role,
		TeamID:      req.TeamID,
	})
	if err != nil {
		s.respondError(c, err)
		return
	}
	c.JSON(http.StatusCreated, userResponse{User: created})
}

func (s *Server) updateUser(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	var req updateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeError(c, http.StatusBadRequest, service.CodeValidation, "display name and role are required")
		return
	}
	actor, _ := currentUser(c)
	updated, err := s.svc.UpdateUser(c.Request.Context(), actor, id, service.UpdateUserInput{
		DisplayName: req.DisplayName,
		Role:        req.Role,
		TeamID:      req.TeamID,
	})
	if err != nil {
		s.respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, userResponse{User: updated})
}

func (s *Server) resetPassword(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	var req resetPasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeError(c, http.StatusBadRequest, service.CodeValidation, "new_password is required")
		return
	}
	actor, _ := currentUser(c)
	if err := s.svc.ResetPassword(c.Request.Context(), actor, id, req.NewPassword); err != nil {
		s.respondError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (s *Server) disableUser(c *gin.Context) {
	s.setDisabled(c, true)
}

func (s *Server) enableUser(c *gin.Context) {
	s.setDisabled(c, false)
}

func (s *Server) setDisabled(c *gin.Context, disabled bool) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	actor, _ := currentUser(c)
	updated, err := s.svc.SetUserDisabled(c.Request.Context(), actor, id, disabled)
	if err != nil {
		s.respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, userResponse{User: updated})
}

// pathID parses the :id path parameter, responding 400 when invalid.
func pathID(c *gin.Context) (int64, bool) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		writeError(c, http.StatusBadRequest, service.CodeValidation, "invalid id")
		return 0, false
	}
	return id, true
}
