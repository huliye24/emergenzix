package ktb

import (
	"testing"
)

func TestArenaAdverseSelection(t *testing.T) {
	// Run the Go tests for the arena simulation directly.
	cmd := exec.Command("go", "test", "-count=1", "../../../research/game/arena/adverse_selection.go", "../../../research/game/arena/adverse_selection_test.go")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("arena simulation test failed: %v\nOutput:\n%s", err, string(out))
	}
}
