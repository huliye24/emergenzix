package ktb

import (
	"testing"
)

func TestArenaEvolvePool(t *testing.T) {
	cmd := exec.Command("go", "test", "-count=1", "../../../research/game/arena/evolve_pool.go", "../../../research/game/arena/evolve_pool_test.go")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("execution failed: %v\nOutput:\n%s", err, out)
	}
}
