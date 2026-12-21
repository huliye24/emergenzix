package ktb

import (
	"fmt"
	"strings"
	"testing"
)

// TestArenaSingleSeat runs the specific Go tests for the SingleSeat arena implementation.
func TestArenaSingleSeat(t *testing.T) {
	arenaGo := "../../../research/game/arena/single_seat.go"
	arenaTestGo := "../../../research/game/arena/single_seat_test.go"
	if err := arenaRunTest(arenaGo, arenaTestGo); err != nil {
		t.Fatalf("arena tests failed: %v", err)
	}
}

// arenaRunTest executes the Go test via exec.Command.
func arenaRunTest(files ...string) error {
	cmdStr := "go test -count=1 " + strings.Join(files, " ")
	out, err := exec.Command("sh", "-c", cmdStr).CombinedOutput()
	if err != nil {
		return fmt.Errorf("test command failed: %w\n%s", err, string(out))
	}
	return nil
}
