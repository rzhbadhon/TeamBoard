package httpapi

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/rzhbadhon/Teamboard/internal/service"
)

type createAnnouncementRequest struct {
	Title    string `json:"title" binding:"required"`
	Body     string `json:"body" binding:"required"`
	Audience string `json:"audience" binding:"required"`
	TeamID   *int64 `json:"team_id"`
}

type announcementResponse struct {
	Announcement service.Announcement `json:"announcement"`
}

type announcementsResponse struct {
	Announcements []service.Announcement `json:"announcements"`
}

// dashboard serves the overview numbers.
func (s *Server) dashboard(c *gin.Context) {
	actor, _ := currentUser(c)
	data, err := s.svc.Dashboard(c.Request.Context(), actor, c.Query("week"))
	if err != nil {
		s.respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, data)
}

func (s *Server) listAnnouncements(c *gin.Context) {
	actor, _ := currentUser(c)
	announcements, err := s.svc.ListAnnouncements(c.Request.Context(), actor)
	if err != nil {
		s.respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, announcementsResponse{Announcements: announcements})
}

func (s *Server) createAnnouncement(c *gin.Context) {
	var req createAnnouncementRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeError(c, http.StatusBadRequest, service.CodeValidation, "title, body and audience are required")
		return
	}
	actor, _ := currentUser(c)
	announcement, err := s.svc.CreateAnnouncement(c.Request.Context(), actor, service.CreateAnnouncementInput{
		Title:    req.Title,
		Body:     req.Body,
		Audience: req.Audience,
		TeamID:   req.TeamID,
	})
	if err != nil {
		s.respondError(c, err)
		return
	}
	c.JSON(http.StatusCreated, announcementResponse{Announcement: announcement})
}

func (s *Server) markAnnouncementRead(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	actor, _ := currentUser(c)
	if err := s.svc.MarkAnnouncementRead(c.Request.Context(), actor, id); err != nil {
		s.respondError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (s *Server) listNotifications(c *gin.Context) {
	actor, _ := currentUser(c)
	view, err := s.svc.ListNotifications(c.Request.Context(), actor)
	if err != nil {
		s.respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, view)
}

func (s *Server) markNotificationRead(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	actor, _ := currentUser(c)
	if err := s.svc.MarkNotificationRead(c.Request.Context(), actor, id); err != nil {
		s.respondError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (s *Server) markAllNotificationsRead(c *gin.Context) {
	actor, _ := currentUser(c)
	if err := s.svc.MarkAllNotificationsRead(c.Request.Context(), actor); err != nil {
		s.respondError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
