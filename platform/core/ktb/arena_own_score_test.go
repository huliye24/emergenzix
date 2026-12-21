package ktb

import (
	"bytes"
	"context"
	"os"
	"strings"
	"testing"
)

// TestArenaOwnScore verifies that the own_score implementation compiles
// and passes its own unit tests when executed via `go test`.
func TestArenaOwnScore(t *testing.T) {
	ctx := context.Background()
	goFile := "../../../research/game/arena/own_score.go"
	testFile := "../../../research/game/arena/own_score_test.go"

	// Ensure the files exist before running the command.
	if _, err := os.Stat(goFile); err != nil {
		t.Fatalf("missing own_score.go: %v", err)
	}
	if _, err := os.Stat(testFile); err != nil {
		t.Fatalf("missing own_score_test.go: %v", err)
	}

	cmd := exec.CommandContext(ctx, "go", "test", "-count=1", goFile, testFile)
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out
	if err := cmd.Run(); err != nil {
		t.Fatalf("go test failed: %v\nOutput:\n%s", err, out.String())
	}
	// Check that the output indicates a passing test run.
	if !strings.Contains(out.String(), "PASS") && !strings.Contains(out.String(), "ok") {
		t.Fatalf("test output did not contain PASS:\n%s", out.String())
	}
}
