package ktb

import (
	"os"
	"path/filepath"
	"testing"
)

func TestArenaDirectorSpec(t *testing.T) {
	dir := filepath.Join("../../../research", "game", "arena")
	specPath := filepath.Join(dir, "director_spec.go")
	testPath := filepath.Join(dir, "director_spec_test.go")
	if _, err := os.Stat(specPath); err != nil {
		t.Fatalf("missing spec file %s: %v", specPath, err)
	}
	if _, err := os.Stat(testPath); err != nil {
		t.Fatalf("missing test file %s: %v", testPath, err)
	}
	cmd := exec.Command("go", "test", "-count=1", specPath, testPath)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("go test failed: %v\nOutput:\n%s", err, string(out))
	}
}
