package httpapi

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/rzhbadhon/Teamboard/internal/service"
)

type loginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type changePasswordRequest struct {
	CurrentPassword string `json:"current_password" binding:"required"`
	NewPassword     string `json:"new_password" binding:"required"`
}

type authResponse struct {
	User      service.User `json:"user"`
	CSRFToken string       `json:"csrf_token"`
}

// login authenticates and starts a session.
func (s *Server) login(c *gin.Context) {
	var req loginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeError(c, http.StatusBadRequest, service.CodeValidation, "username and password are required")
		return
	}
	result, err := s.svc.Login(c.Request.Context(), req.Username, req.Password, c.ClientIP())
	if err != nil {
		s.respondError(c, err)
		return
	}
	s.setSessionCookie(c, result.SessionToken, int(s.cfg.SessionTTL.Seconds()))
	c.JSON(http.StatusOK, authResponse{User: result.User, CSRFToken: result.CSRFToken})
}

// me returns the current user and CSRF token (used on app load).
func (s *Server) me(c *gin.Context) {
	session, _ := currentSession(c)
	c.JSON(http.StatusOK, authResponse{User: session.User, CSRFToken: session.CSRFToken})
}

// logout destroys the session and clears the cookie.
func (s *Server) logout(c *gin.Context) {
	session, _ := currentSession(c)
	if err := s.svc.Logout(c.Request.Context(), session.Token); err != nil {
		s.respondError(c, err)
		return
	}
	s.clearSessionCookie(c)
	c.Status(http.StatusNoContent)
}

// changePassword updates the password (also used for the forced first change).
func (s *Server) changePassword(c *gin.Context) {
	var req changePasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeError(c, http.StatusBadRequest, service.CodeValidation, "current password and new password are required")
		return
	}
	session, _ := currentSession(c)
	if err := s.svc.ChangePassword(c.Request.Context(), session, req.CurrentPassword, req.NewPassword); err != nil {
		s.respondError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
