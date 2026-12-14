package service

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"strings"
	"time"

	"github.com/rzhbadhon/teamboard/internal/files"
	"github.com/rzhbadhon/teamboard/internal/policy"
	"github.com/rzhbadhon/teamboard/internal/store"
)

// Attachment is the public metadata of an uploaded file.
type Attachment struct {
	ID           int64     `json:"id"`
	TaskID       int64     `json:"task_id"`
	UploaderID   int64     `json:"uploader_id"`
	UploaderName string    `json:"uploader_name"`
	OriginalName string    `json:"original_name"`
	ContentType  string    `json:"content_type"`
	SizeBytes    int64     `json:"size_bytes"`
	CreatedAt    time.Time `json:"created_at"`
}

// UploadAttachment stores data after checking size, extension, sniffed content
// and permission. The uploader must be able to comment on the task.
func (s *Services) UploadAttachment(ctx context.Context, actor User, taskID int64, originalName string, data []byte) (Attachment, error) {
	task, err := s.Q.GetTask(ctx, taskID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Attachment{}, NotFound("task")
		}
		return Attachment{}, Internal(err)
	}
	if !actor.PolicyActor().CanCommentOnTask(policy.Task{TeamID: task.TeamID, AssigneeID: task.AssigneeID}) {
		return Attachment{}, ErrForbidden
	}

	originalName = sanitizeFileName(originalName)
	if originalName == "" {
		return Attachment{}, Validation("a file name is required")
	}
	maxBytes := s.Cfg.MaxUploadMB * 1024 * 1024
	if int64(len(data)) == 0 {
		return Attachment{}, Validation("the file is empty")
	}
	if int64(len(data)) > maxBytes {
		return Attachment{}, Validation("the file is too large (max %d MB)", s.Cfg.MaxUploadMB)
	}

	contentType, err := files.Validate(originalName, files.Sniff(data))
	if err != nil {
		return Attachment{}, Validation("%s", err.Error())
	}
	storedName, _, err := files.Store(s.Cfg.UploadDir, data)
	if err != nil {
		return Attachment{}, Internal(err)
	}

	now := s.Now()
	row, err := s.Q.CreateAttachment(ctx, store.CreateAttachmentParams{
		TaskID:       taskID,
		UploaderID:   actor.ID,
		StoredName:   storedName,
		OriginalName: originalName,
		ContentType:  contentType,
		SizeBytes:    int64(len(data)),
		CreatedAt:    now,
	})
	if err != nil {
		_ = files.Remove(s.Cfg.UploadDir, storedName)
		return Attachment{}, Internal(err)
	}
	return Attachment{
		ID: row.ID, TaskID: row.TaskID, UploaderID: row.UploaderID, UploaderName: actor.DisplayName,
		OriginalName: row.OriginalName, ContentType: row.ContentType,
		SizeBytes: row.SizeBytes, CreatedAt: row.CreatedAt,
	}, nil
}

// ListAttachments returns a task's attachments if the actor may see it.
func (s *Services) ListAttachments(ctx context.Context, actor User, taskID int64) ([]Attachment, error) {
	task, err := s.Q.GetTask(ctx, taskID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, NotFound("task")
		}
		return nil, Internal(err)
	}
	if !actor.PolicyActor().CanViewTask(policy.Task{TeamID: task.TeamID, AssigneeID: task.AssigneeID}) {
		return nil, ErrForbidden
	}
	rows, err := s.Q.ListAttachmentsByTask(ctx, taskID)
	if err != nil {
		return nil, Internal(err)
	}
	out := make([]Attachment, 0, len(rows))
	for _, row := range rows {
		out = append(out, Attachment{
			ID: row.ID, TaskID: row.TaskID, UploaderID: row.UploaderID, UploaderName: row.UploaderName,
			OriginalName: row.OriginalName, ContentType: row.ContentType,
			SizeBytes: row.SizeBytes, CreatedAt: row.CreatedAt,
		})
	}
	return out, nil
}

// DownloadAttachment authorizes the download and returns the file path.
func (s *Services) DownloadAttachment(ctx context.Context, actor User, id int64) (Attachment, string, error) {
	row, err := s.Q.GetAttachment(ctx, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Attachment{}, "", NotFound("attachment")
		}
		return Attachment{}, "", Internal(err)
	}
	task, err := s.Q.GetTask(ctx, row.TaskID)
	if err != nil {
		return Attachment{}, "", Internal(err)
	}
	if !actor.PolicyActor().CanViewTask(policy.Task{TeamID: task.TeamID, AssigneeID: task.AssigneeID}) {
		return Attachment{}, "", ErrForbidden
	}
	path, err := files.Path(s.Cfg.UploadDir, row.StoredName)
	if err != nil {
		return Attachment{}, "", Internal(err)
	}
	if _, err := os.Stat(path); err != nil {
		return Attachment{}, "", NotFound("attachment file")
	}
	attachment := Attachment{
		ID: row.ID, TaskID: row.TaskID, UploaderID: row.UploaderID,
		OriginalName: row.OriginalName, ContentType: row.ContentType,
		SizeBytes: row.SizeBytes, CreatedAt: row.CreatedAt,
	}
	return attachment, path, nil
}

// DeleteAttachment deletes metadata and the stored file. The uploader or a
// task editor (lead/admin) may remove it.
func (s *Services) DeleteAttachment(ctx context.Context, actor User, id int64) error {
	row, err := s.Q.GetAttachment(ctx, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return NotFound("attachment")
		}
		return Internal(err)
	}
	task, err := s.Q.GetTask(ctx, row.TaskID)
	if err != nil {
		return Internal(err)
	}
	allowed := row.UploaderID == actor.ID ||
		actor.PolicyActor().CanEditTask(policy.Task{TeamID: task.TeamID, AssigneeID: task.AssigneeID})
	if !allowed {
		return ErrForbidden
	}
	if err := s.Q.DeleteAttachment(ctx, id); err != nil {
		return Internal(err)
	}
	if err := files.Remove(s.Cfg.UploadDir, row.StoredName); err != nil {
		return Internal(err)
	}
	return nil
}

// sanitizeFileName strips path components and control characters from an
// uploaded file name before storing it as metadata.
func sanitizeFileName(name string) string {
	name = strings.ReplaceAll(name, "\\", "/")
	if i := strings.LastIndex(name, "/"); i >= 0 {
		name = name[i+1:]
	}
	name = strings.Map(func(r rune) rune {
		if r < 32 || r == 127 {
			return -1
		}
		return r
	}, name)
	if len([]rune(name)) > 200 {
		name = string([]rune(name)[:200])
	}
	return strings.TrimSpace(name)
}
