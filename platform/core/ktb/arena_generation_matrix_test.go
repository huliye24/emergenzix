package ktb

import (
	"testing"
)

func TestArenaGenerationMatrix(t *testing.T) {
	cmd := exec.Command("go", "test", "-count=1", "../../../research/game/arena/generation_matrix.go", "../../../research/game/arena/generation_matrix_test.go")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("go test failed: %v\nOutput: %s", err, string(out))
	}
}
