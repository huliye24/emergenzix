package ktb

import (
	"testing"
)

// TestArenaFrozenControl runs the arena frozen control tests as an external
// command from the repository root to avoid importing the arena package.
func TestArenaFrozenControl(t *testing.T) {
	cmd := exec.Command("go", "test", "-count=1", "../../../research/game/arena/frozen_control.go", "../../../research/game/arena/frozen_control_test.go")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("go test failed: %v\n%s", err, string(out))
	}
	if len(out) == 0 {
		t.Fatalf("go test produced no output")
	}
}
