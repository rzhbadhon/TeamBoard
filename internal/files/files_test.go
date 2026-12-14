package files

import (
	"bytes"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestSniffAndValidate(t *testing.T) {
	ok := []struct {
		name string
		data []byte
	}{
		{"report.pdf", []byte("%PDF-1.4\nhello")},
		{"photo.png", []byte("\x89PNG\r\n\x1a\nrest")},
		{"notes.txt", []byte("plain text notes")},
	}
	for _, c := range ok {
		if !AllowedExtension(c.name) {
			t.Fatalf("%s extension should be allowed", c.name)
		}
		if _, err := Validate(c.name, Sniff(c.data)); err != nil {
			t.Errorf("%s: %v", c.name, err)
		}
	}

	// A PNG extension with PDF content is rejected (content sniffing).
	if _, err := Validate("fake.png", Sniff([]byte("%PDF-1.4\n"))); err == nil {
		t.Error("sniffed content must match the extension")
	}
	// Active content and unknown extensions are rejected.
	for _, name := range []string{"evil.html", "evil.js", "evil.exe", "noextension", "archive.zip"} {
		if AllowedExtension(name) {
			t.Errorf("%s should not be allowed", name)
		}
	}
	if _, err := Validate("evil.html", Sniff([]byte("<html>hello</html>"))); err == nil {
		t.Error("html should be rejected")
	}
}

func TestStorePathOpenRemove(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "uploads")
	data := []byte("%PDF-1.4\ntest")
	name, path, err := Store(dir, data)
	if err != nil {
		t.Fatal(err)
	}
	if name == "" || path == "" {
		t.Fatal("store returned empty values")
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("stored file missing: %v", err)
	}
	if runtime.GOOS != "windows" {
		info, err := os.Stat(path)
		if err != nil {
			t.Fatal(err)
		}
		if info.Mode().Perm()&0o077 != 0 {
			t.Errorf("upload permissions too wide: %v", info.Mode().Perm())
		}
	}

	f, err := Open(dir, name)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	got := make([]byte, len(data))
	if _, err := f.Read(got); err != nil {
		t.Fatal(err)
	}
	_ = f.Close()
	if !bytes.Equal(got, data) {
		t.Errorf("content mismatch: %q", got)
	}

	for _, bad := range []string{"../../secret", "a.bin", strings.Repeat("a", 64) + ".txt"} {
		if _, err := Path(dir, bad); err == nil {
			t.Errorf("bad stored name %q should be refused", bad)
		}
	}

	if err := Remove(dir, name); err != nil {
		t.Fatalf("remove: %v", err)
	}
	if err := Remove(dir, name); err != nil {
		t.Fatalf("removing a missing file should be a no-op: %v", err)
	}
	if _, err := os.Stat(path); err == nil {
		t.Error("file still exists after remove")
	}
}
