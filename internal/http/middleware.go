package httpapi

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/rzhbadhon/Teamboard/internal/auth"
	"github.com/rzhbadhon/Teamboard/internal/service"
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
	// Readable hint so the login page can skip /auth/me when nobody is signed
	// in. It holds no secret: only "1".
	http.SetCookie(c.Writer, &http.Cookie{
		Name:     auth.SessionHintCookieName,
		Value:    "1",
		Path:     "/",
		MaxAge:   maxAge,
		HttpOnly: false,
		Secure:   s.cfg.SecureCookies,
		SameSite: http.SameSiteLaxMode,
	})
}

func (s *Server) clearSessionCookie(c *gin.Context) {
	for _, cookie := range []struct {
		name     string
		httpOnly bool
	}{
		{auth.SessionCookieName, true},
		{auth.SessionHintCookieName, false},
	} {
		http.SetCookie(c.Writer, &http.Cookie{
			Name:     cookie.name,
			Value:    "",
			Path:     "/",
			MaxAge:   -1,
			HttpOnly: cookie.httpOnly,
			Secure:   s.cfg.SecureCookies,
			SameSite: http.SameSiteLaxMode,
		})
	}
}
