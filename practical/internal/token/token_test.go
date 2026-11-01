package token

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestIssueAndVerify(t *testing.T) {
	key := []byte(strings.Repeat("k", 32))
	raw, err := Issue(key, "student", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	subject, err := Verify(raw, key)
	if err != nil || subject != "student" {
		t.Fatalf("verification failed: %q %v", subject, err)
	}
	if _, err := Issue(key, "", time.Minute); err == nil {
		t.Fatal("empty subject accepted")
	}
	if _, err := Issue(key, "student", 0); err == nil {
		t.Fatal("zero lifetime accepted")
	}
}

func TestReadKeyRejectsMissingAndShortFiles(t *testing.T) {
	path := filepath.Join(t.TempDir(), "key")
	if _, err := ReadKey(path); err == nil {
		t.Fatal("missing key accepted")
	}
	if err := os.WriteFile(path, []byte("short"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := ReadKey(path); err == nil {
		t.Fatal("short key accepted")
	}
}
