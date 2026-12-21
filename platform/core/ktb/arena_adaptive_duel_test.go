package ktb

import (
	"testing"
)

func TestArenaAdaptiveDuel(t *testing.T) {
	cmd := exec.Command("go", "test", "-count=1", "../../../research/game/arena/adaptive_duel.go", "../../../research/game/arena/adaptive_duel_test.go")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("go test failed: %v\nOutput: %s", err, string(out))
	}
}
