package ktb

import (
	"os"
	"path/filepath"
	"testing"
)

// helper to create a file with given content in a directory.
func writeFixture(t *testing.T, dir, name, content string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("failed to write fixture %s: %v", path, err)
	}
	return path
}

func TestParseKILPackage_Valid(t *testing.T) {
	dir := t.TempDir()
	content := `{
        "role": "instrumentation",
        "format_version": "1.0",
        "payload_digests": ["sha256:abcd1234"],
        "water_level": 42
    }`
	// Create a file and use the resulting path as goodPath.
	goodPath := writeFixture(t, dir, "valid.json", content)
	in, err := ParseKILPackage(goodPath)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if in.Role != "instrumentation" || in.FormatVersion != "1.0" || len(in.PayloadDigests) != 1 || in.PayloadDigests[0] != "sha256:abcd1234" || in.WaterLevel != 42 {
		t.Fatalf("unexpected parsed data: %+v", in)
	}
}

func TestParseKILPackage_Empty(t *testing.T) {
	dir := t.TempDir()
	path := writeFixture(t, dir, "empty.json", "")
	if _, err := ParseKILPackage(path); err == nil {
		t.Fatalf("expected error on empty file")
	}
}
