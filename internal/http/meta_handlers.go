package httpapi

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// health is the liveness endpoint used by Docker and load balancers.
func (s *Server) health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

// meta exposes non-secret settings the frontend needs before login.
func (s *Server) meta(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"app_name":   s.cfg.AppName,
		"timezone":   s.cfg.Timezone,
		"week_start": s.cfg.WeekStart,
		"work_days":  s.cfg.WorkDays,
	})
}
