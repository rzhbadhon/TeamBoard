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
