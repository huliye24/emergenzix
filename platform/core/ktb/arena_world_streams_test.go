package ktb

import (
	"testing"
)

func TestArenaWorldStream(t *testing.T) {
	cmd := exec.Command("go", "test", "-count=1", "../../../research/game/arena/world_streams.go", "../../../research/game/arena/world_streams_test.go")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("go test failed: %v\n%s", err, out)
	}
}
