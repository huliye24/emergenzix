package ktb

import "testing"

func TestArenaLagimitatorBridge(t *testing.T) {
	cmd := exec.Command("go", "test", "-count=1", "../../../research/game/arena/lag_imitator.go", "../../../research/game/arena/lag_imitator_test.go")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("go test failed: %v\nOutput: %s", err, string(out))
	}
}
