package ktb

import (
	"os"
	"path/filepath"
	"testing"
)

func TestKILScopeCatalog_Validate(t *testing.T) {
	// Setup temp workspace
	root := t.TempDir()
	// Create a safe directory and a file inside
	safeDir := filepath.Join(root, "safe")
	os.MkdirAll(safeDir, 0o755)
	safeFile := filepath.Join(safeDir, "file.txt")
	os.WriteFile(safeFile, []byte("content"), 0o644)

	// Create an outside directory
	outsideDir := filepath.Join(root, "outside")
	os.MkdirAll(outsideDir, 0o755)
	outsideFile := filepath.Join(outsideDir, "bad.txt")
	os.WriteFile(outsideFile, []byte("oops"), 0o644)

	// Set up catalog with wildcard pattern
	catalog := NewKILScopeCatalog(map[string][]string{"id1": {filepath.Join(root, "safe"+"/*")}})

	// Positive case
	if err := catalog.Validate("id1", safeFile); err != nil {
		t.Fatalf("unexpected error for allowed path: %v", err)
	}

	// Negative case: outside path
	if err := catalog.Validate("id1", outsideFile); err == nil {
		t.Fatalf("expected error for disallowed path, got nil")
	}

	// Absolute path pattern test
	catalog2 := NewKILScopeCatalog(map[string][]string{"id2": {"/tmp"}})
	// Convert a path inside /tmp
	tmpFile := filepath.Join(os.TempDir(), "tmp_test.txt")
	os.WriteFile(tmpFile, []byte("x"), 0o644)
	if err := catalog2.Validate("id2", tmpFile); err != nil {
		t.Fatalf("expected allowed path, got error: %v", err)
	}
	// Path outside /tmp
	if err := catalog2.Validate("id2", "/etc/hosts"); err == nil {
		t.Fatalf("expected error for disallowed /tmp path, got nil")
	}

	// Symlink escape test: create symlink to outside directory and validate
	symlinkPath := filepath.Join(safeDir, "link_outside")
	if err := os.Symlink(outsideFile, symlinkPath); err != nil {
		t.Fatalf("failed to create symlink: %v", err)
	}
	if err := catalog.Validate("id1", symlinkPath); err == nil {
		t.Fatalf("expected error for symlink escaping allowed scope, got nil")
	}

	// Unknown ID test
	if err := catalog.Validate("unknown", safeFile); err == nil {
		t.Fatalf("expected error for unknown id, got nil")
	}
}

// helper to create a file outside /tmp for negative test
func unsafeFileWritten(t *testing.T) string {
	tmpO := t.TempDir()
	file := filepath.Join(tmpO, "outside.txt")
	os.WriteFile(file, []byte("x"), 0o644)
	return file
}
