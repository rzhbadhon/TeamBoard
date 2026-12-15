package httpapi

import (
	"io"
	"net/http"
	"path/filepath"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/rzhbadhon/Teamboard/internal/service"
)

type attachmentResponse struct {
	Attachment service.Attachment `json:"attachment"`
}

type attachmentsResponse struct {
	Attachments []service.Attachment `json:"attachments"`
}

// uploadAttachment accepts a multipart "file" field. The body is capped at
// the configured limit plus multipart overhead before parsing.
func (s *Server) uploadAttachment(c *gin.Context) {
	taskID, ok := pathID(c)
	if !ok {
		return
	}
	maxBytes := s.cfg.MaxUploadMB*1024*1024 + 1_048_576
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxBytes)
	fileHeader, err := c.FormFile("file")
	if err != nil {
		writeError(c, http.StatusBadRequest, service.CodeValidation, "a file field named 'file' is required")
		return
	}
	file, err := fileHeader.Open()
	if err != nil {
		s.respondError(c, service.Internal(err))
		return
	}
	defer func() { _ = file.Close() }()

	limit := s.cfg.MaxUploadMB*1024*1024 + 1
	data, err := io.ReadAll(io.LimitReader(file, limit))
	if err != nil {
		s.respondError(c, service.Internal(err))
		return
	}
	if int64(len(data)) >= limit {
		writeError(c, http.StatusBadRequest, service.CodeValidation, "the file is too large")
		return
	}

	actor, _ := currentUser(c)
	attachment, err := s.svc.UploadAttachment(c.Request.Context(), actor, taskID, fileHeader.Filename, data)
	if err != nil {
		s.respondError(c, err)
		return
	}
	c.JSON(http.StatusCreated, attachmentResponse{Attachment: attachment})
}

func (s *Server) listAttachments(c *gin.Context) {
	taskID, ok := pathID(c)
	if !ok {
		return
	}
	actor, _ := currentUser(c)
	attachments, err := s.svc.ListAttachments(c.Request.Context(), actor, taskID)
	if err != nil {
		s.respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, attachmentsResponse{Attachments: attachments})
}

// downloadAttachment serves files as attachments after a permission check.
func (s *Server) downloadAttachment(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	actor, _ := currentUser(c)
	attachment, path, err := s.svc.DownloadAttachment(c.Request.Context(), actor, id)
	if err != nil {
		s.respondError(c, err)
		return
	}
	c.Header("Content-Type", attachment.ContentType)
	c.Header("Content-Disposition", "attachment; filename="+strconv.Quote(filepath.Base(attachment.OriginalName)))
	c.Header("X-Content-Type-Options", "nosniff")
	c.Header("Cache-Control", "private, no-store")
	c.File(path)
}

func (s *Server) deleteAttachment(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	actor, _ := currentUser(c)
	if err := s.svc.DeleteAttachment(c.Request.Context(), actor, id); err != nil {
		s.respondError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
