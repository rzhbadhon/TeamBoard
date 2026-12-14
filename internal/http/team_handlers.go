package httpapi

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/rzhbadhon/teamboard/internal/service"
)

type teamRequest struct {
	Name string `json:"name" binding:"required"`
}

type teamDTO struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type teamsResponse struct {
	Teams []teamDTO `json:"teams"`
}

type teamResponse struct {
	Team teamDTO `json:"team"`
}

func toTeamDTO(id int64, name string) teamDTO { return teamDTO{ID: id, Name: name} }

func (s *Server) listTeams(c *gin.Context) {
	actor, _ := currentUser(c)
	teams, err := s.svc.ListTeams(c.Request.Context(), actor)
	if err != nil {
		s.respondError(c, err)
		return
	}
	out := make([]teamDTO, 0, len(teams))
	for _, team := range teams {
		out = append(out, toTeamDTO(team.ID, team.Name))
	}
	c.JSON(http.StatusOK, teamsResponse{Teams: out})
}

func (s *Server) createTeam(c *gin.Context) {
	var req teamRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeError(c, http.StatusBadRequest, service.CodeValidation, "name is required")
		return
	}
	actor, _ := currentUser(c)
	team, err := s.svc.CreateTeam(c.Request.Context(), actor, req.Name)
	if err != nil {
		s.respondError(c, err)
		return
	}
	c.JSON(http.StatusCreated, teamResponse{Team: toTeamDTO(team.ID, team.Name)})
}

func (s *Server) renameTeam(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	var req teamRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeError(c, http.StatusBadRequest, service.CodeValidation, "name is required")
		return
	}
	actor, _ := currentUser(c)
	team, err := s.svc.RenameTeam(c.Request.Context(), actor, id, req.Name)
	if err != nil {
		s.respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, teamResponse{Team: toTeamDTO(team.ID, team.Name)})
}
