package httpapi

import (
	"bytes"
	"fmt"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/rzhbadhon/Teamboard/internal/service"
)

// upload performs a multipart upload against the test engine.
func (e *testEnv) upload(path, fieldName, fileName string, data []byte, cookie *http.Cookie, csrf string) *httptest.ResponseRecorder {
	e.t.Helper()
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	part, err := writer.CreateFormFile(fieldName, fileName)
	if err != nil {
		e.t.Fatal(err)
	}
	if _, err := part.Write(data); err != nil {
		e.t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		e.t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodPost, path, &body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	if cookie != nil {
		req.AddCookie(cookie)
	}
	if csrf != "" {
		req.Header.Set(csrfHeader, csrf)
	}
	rr := httptest.NewRecorder()
	e.engine.ServeHTTP(rr, req)
	return rr
}

func TestAttachmentsHTTP(t *testing.T) {
	env := newTestEnv(t)
	team := env.addTeam("Development")
	env.addUser("lead1", testLeadPass, "lead", &team.ID)
	member := env.addUser("member1", testMemberPass, "member", &team.ID)
	env.addUser("viewer1", testViewerPass, "viewer", nil)

	leadCookie, leadCSRF := env.login("lead1", testLeadPass)
	memberCookie, memberCSRF := env.login("member1", testMemberPass)
	viewerCookie, _ := env.login("viewer1", testViewerPass)

	rr := env.do(http.MethodPost, "/api/v1/tasks", map[string]any{
		"team_id": team.ID, "assignee_id": member.ID, "title": "Task with file",
	}, leadCookie, leadCSRF)
	if rr.Code != http.StatusCreated {
		t.Fatalf("create task: %d %s", rr.Code, rr.Body.String())
	}
	taskID := decodeBody[taskBody](t, rr).Task.ID
	uploadURL := fmt.Sprintf("/api/v1/tasks/%d/attachments", taskID)

	pdf := []byte("%PDF-1.4\nHello from Teamboard")

	// Missing CSRF and bad field name.
	if rr := env.upload(uploadURL, "file", "a.pdf", pdf, memberCookie, ""); rr.Code != http.StatusForbidden {
		t.Errorf("missing csrf: %d", rr.Code)
	}
	if rr := env.upload(uploadURL, "wrong", "a.pdf", pdf, memberCookie, memberCSRF); rr.Code != http.StatusBadRequest {
		t.Errorf("bad field: %d", rr.Code)
	}
	// Disallowed file type.
	if rr := env.upload(uploadURL, "file", "evil.html", []byte("<html>x</html>"), memberCookie, memberCSRF); rr.Code != http.StatusBadRequest {
		t.Errorf("html upload: %d", rr.Code)
	}

	rr = env.upload(uploadURL, "file", "notes.pdf", pdf, memberCookie, memberCSRF)
	if rr.Code != http.StatusCreated {
		t.Fatalf("upload: %d %s", rr.Code, rr.Body.String())
	}
	attachment := decodeBody[attachmentBody](t, rr).Attachment
	if attachment.OriginalName != "notes.pdf" || attachment.SizeBytes != int64(len(pdf)) {
		t.Fatalf("unexpected attachment: %+v", attachment)
	}

	// Listing and task details include the file.
	rr = env.do(http.MethodGet, uploadURL, nil, viewerCookie, "")
	if rr.Code != http.StatusOK {
		t.Fatalf("list: %d", rr.Code)
	}
	list := decodeBody[attachmentsBody](t, rr)
	if len(list.Attachments) != 1 {
		t.Fatalf("list = %+v", list.Attachments)
	}
	rr = env.do(http.MethodGet, fmt.Sprintf("/api/v1/tasks/%d", taskID), nil, leadCookie, "")
	details := decodeBody[struct {
		Attachments []service.Attachment `json:"attachments"`
	}](t, rr)
	if len(details.Attachments) != 1 {
		t.Fatalf("details attachments = %+v", details.Attachments)
	}

	// Download is a real file with attachment disposition.
	downloadURL := fmt.Sprintf("/api/v1/attachments/%d/download", attachment.ID)
	rr = env.do(http.MethodGet, downloadURL, nil, memberCookie, "")
	if rr.Code != http.StatusOK {
		t.Fatalf("download: %d %s", rr.Code, rr.Body.String())
	}
	if !bytes.Equal(rr.Body.Bytes(), pdf) {
		t.Errorf("downloaded content mismatch")
	}
	if got := rr.Header().Get("Content-Disposition"); got == "" {
		t.Errorf("missing Content-Disposition")
	}
	if got := rr.Header().Get("X-Content-Type-Options"); got != "nosniff" {
		t.Errorf("nosniff header = %q", got)
	}

	// Delete requires CSRF and permission; uploader may delete.
	deleteURL := fmt.Sprintf("/api/v1/attachments/%d", attachment.ID)
	rr = env.do(http.MethodDelete, deleteURL, nil, memberCookie, "")
	if rr.Code != http.StatusForbidden {
		t.Errorf("delete without csrf: %d", rr.Code)
	}
	rr = env.do(http.MethodDelete, deleteURL, nil, memberCookie, memberCSRF)
	if rr.Code != http.StatusNoContent {
		t.Fatalf("delete: %d %s", rr.Code, rr.Body.String())
	}
	rr = env.do(http.MethodGet, downloadURL, nil, memberCookie, "")
	if rr.Code != http.StatusNotFound {
		t.Errorf("download after delete: %d", rr.Code)
	}
	if rr := env.do(http.MethodDelete, "/api/v1/attachments/9999", nil, memberCookie, memberCSRF); rr.Code != http.StatusNotFound {
		t.Errorf("unknown attachment delete: %d", rr.Code)
	}
}

type attachmentBody struct {
	Attachment service.Attachment `json:"attachment"`
}

type attachmentsBody struct {
	Attachments []service.Attachment `json:"attachments"`
}
