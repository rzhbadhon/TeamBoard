package service

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestAttachmentLifecycle(t *testing.T) {
	f := newTaskFixture(t)
	ctx := context.Background()
	f.s.Cfg.UploadDir = filepath.Join(t.TempDir(), "uploads")

	task := f.create(t, f.lead, f.devTeam, f.member.ID, "With attachment", nil)
	pdf := []byte("%PDF-1.4\nTeamboard demo attachment")

	// Only people who can comment on the task may upload.
	if _, err := f.s.UploadAttachment(ctx, f.viewer, task.ID, "viewer.pdf", pdf); err != nil {
		t.Fatalf("viewer upload: %v", err)
	}
	_, err := f.s.UploadAttachment(ctx, f.member, task.ID, "member.pdf", pdf)
	if err != nil {
		t.Fatalf("assignee upload: %v", err)
	}
	if _, err := f.s.UploadAttachment(ctx, f.leadOps, task.ID, "other.pdf", pdf); err == nil {
		t.Error("other team lead must not upload")
	}

	// Reject disallowed, mismatched and oversized files.
	for name, data := range map[string][]byte{
		"script.html": []byte("<html>hello</html>"),
		"fake.pdf":    []byte("\x89PNG\r\n\x1a\nnot a pdf"),
	} {
		if _, err := f.s.UploadAttachment(ctx, f.member, task.ID, name, data); err == nil {
			t.Errorf("%s should be rejected", name)
		}
	}
	if _, err := f.s.UploadAttachment(ctx, f.member, task.ID, "big.pdf", make([]byte, 11*1024*1024)); err == nil {
		t.Error("oversized file should be rejected")
	}
	if _, err := f.s.UploadAttachment(ctx, f.member, task.ID, "empty.pdf", nil); err == nil {
		t.Error("empty file should be rejected")
	}
	if _, err := f.s.UploadAttachment(ctx, f.member, 9999, "x.pdf", pdf); err == nil {
		t.Error("unknown task should fail")
	}

	attachments, err := f.s.ListAttachments(ctx, f.member, task.ID)
	if err != nil || len(attachments) != 2 {
		t.Fatalf("list attachments: %v %d", err, len(attachments))
	}
	if attachments[0].OriginalName != "viewer.pdf" || attachments[0].UploaderName != "Test viewer" {
		t.Fatalf("unexpected attachment: %+v", attachments[0])
	}
	details, err := f.s.GetTaskDetails(ctx, f.member, task.ID)
	if err != nil || len(details.Attachments) != 2 {
		t.Fatalf("details attachments: %v %d", err, len(details.Attachments))
	}

	// Download checks permission and returns a real path.
	_, path, err := f.s.DownloadAttachment(ctx, f.member, attachments[0].ID)
	if err != nil {
		t.Fatalf("download: %v", err)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("download path missing: %v", err)
	}
	if _, _, err := f.s.DownloadAttachment(ctx, f.leadOps, attachments[0].ID); err == nil {
		t.Error("other team lead must not download")
	}
	if _, _, err := f.s.DownloadAttachment(ctx, f.member, 9999); err == nil {
		t.Error("unknown attachment should fail")
	}

	// Delete: uploader or task editor allowed, others not.
	if err := f.s.DeleteAttachment(ctx, f.leadOps, attachments[0].ID); err == nil {
		t.Error("other team lead must not delete")
	}
	if err := f.s.DeleteAttachment(ctx, f.viewer, attachments[0].ID); err != nil {
		t.Fatalf("uploader should delete: %v", err)
	}
	if _, err := os.Stat(path); err == nil {
		t.Error("stored file still exists after delete")
	}
	remaining, _ := f.s.ListAttachments(ctx, f.member, task.ID)
	if len(remaining) != 1 {
		t.Fatalf("remaining attachments = %d", len(remaining))
	}
	if err := f.s.DeleteAttachment(ctx, f.lead, attachments[1].ID); err != nil {
		t.Fatalf("team lead should delete: %v", err)
	}
	if err := f.s.DeleteAttachment(ctx, f.member, 9999); err == nil {
		t.Error("unknown attachment delete should fail")
	}

	// A path-traversal stored name is refused by the files package.
	entries, err := os.ReadDir(f.s.Cfg.UploadDir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Errorf("upload directory should be empty, got %d files", len(entries))
	}
}

func TestSanitizeFileName(t *testing.T) {
	cases := map[string]string{
		"C:\\Users\\me\\report.pdf": "report.pdf",
		"../../etc/passwd":          "passwd",
		"note\x00name.txt":          "notename.txt",
	}
	for in, want := range cases {
		if got := sanitizeFileName(in); got != want {
			t.Errorf("sanitizeFileName(%q) = %q, want %q", in, got, want)
		}
	}
}
