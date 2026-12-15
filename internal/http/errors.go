package httpapi

import (
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/rzhbadhon/Teamboard/internal/service"
)

// errorBody is the single error shape of the API:
// {"error":{"code":"...","message":"..."}}.
type errorBody struct {
	Error errorDetail `json:"error"`
}

type errorDetail struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func writeError(c *gin.Context, status int, code, message string) {
	c.AbortWithStatusJSON(status, errorBody{Error: errorDetail{Code: code, Message: message}})
}

// respondError maps a service error to the matching HTTP status.
func (s *Server) respondError(c *gin.Context, err error) {
	domainErr := service.AsError(err)
	status := http.StatusInternalServerError
	switch domainErr.Code {
	case service.CodeInvalidCredentials, service.CodeUnauthorized:
		status = http.StatusUnauthorized
	case service.CodeForbidden:
		status = http.StatusForbidden
	case service.CodeNotFound:
		status = http.StatusNotFound
	case service.CodeConflict:
		status = http.StatusConflict
	case service.CodeValidation:
		status = http.StatusBadRequest
	case service.CodeRateLimited:
		status = http.StatusTooManyRequests
	}
	if domainErr.Code == service.CodeRateLimited && domainErr.RetryAfter > 0 {
		seconds := int(domainErr.RetryAfter / time.Second)
		if seconds < 1 {
			seconds = 1
		}
		c.Header("Retry-After", strconv.Itoa(seconds))
	}
	if domainErr.Code == service.CodeInternal {
		if cause := errors.Unwrap(domainErr); cause != nil {
			s.log.Error("internal error", "error", cause)
		}
	}
	writeError(c, status, domainErr.Code, domainErr.Message)
}
