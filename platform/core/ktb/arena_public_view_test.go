package ktb

import "testing"

func TestArenaPublicviewBridge(t *testing.T) {
	cmd := exec.Command("go", "test", "-count=1", "../../../research/game/arena/public_view.go", "../../../research/game/arena/public_view_test.go")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("go test failed: %v\nOutput: %s", err, string(out))
	}
}
