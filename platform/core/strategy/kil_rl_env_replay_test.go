package strategy

import (
	"fmt"
	"testing"
)

// helper to create a simple valid episode with specified number of steps
func KILRL12createValidEpisode(episodeID string, numSteps int, terminalReward float64) []KILRL12Step {
	steps := make([]KILRL12Step, numSteps)
	for i := 0; i < numSteps; i++ {
		steps[i] = KILRL12Step{
			ID:         i,
			StateHash:  fmt.Sprintf("state-%d", i),
			Action:     fmt.Sprintf("act-%d", i),
			Mask:       1,
			Transition: fmt.Sprintf("trans-%d", i),
			Reward:     0,
			Receipt:    "",
			Terminal:   false,
		}
	}
	// terminal step
	steps[numSteps-1].Terminal = true
	steps[numSteps-1].Reward = terminalReward
	steps[numSteps-1].Receipt = "receipt-existent"
	return steps
}

func TestKILRL12ReplayValidEpisode(t *testing.T) {
	steps := KILRL12createValidEpisode("ep-1", 5, 10.0)
	env := KILRL12NewReplayEnv("ep-1", steps)
	replayed, err := env.Replay()
	if err != nil {
		t.Fatalf("replay failed: %v", err)
	}
	if len(replayed) != len(steps) {
		t.Fatalf("expected %d steps, got %d", len(steps), len(replayed))
	}
	if env.TotalReward() != 10.0 {
		t.Fatalf("total reward mismatch: expected 10, got %v", env.TotalReward())
	}
}

func TestKILRL12ReplayDuplicateID(t *testing.T) {
	steps := KILRL12createValidEpisode("ep-2", 3, 5.0)
	// duplicate step 1
	steps[1].ID = 1
	steps[2].ID = 1
	env := KILRL12NewReplayEnv("ep-2", steps)
	if _, err := env.Replay(); err == nil {
		t.Fatalf("expected error for duplicate IDs")
	}
}

func TestKILRL12ReplayShuffledOrder(t *testing.T) {
	steps := KILRL12createValidEpisode("ep-3", 4, 7.0)
	// shuffle ids
	steps[2], steps[3] = steps[3], steps[2]
	env := KILRL12NewReplayEnv("ep-3", steps)
	if _, err := env.Replay(); err == nil {
		t.Fatalf("expected error for shuffled order")
	}
}

func TestKILRL12ReplayDuplicateReplay(t *testing.T) {
	steps := KILRL12createValidEpisode("ep-4", 2, 3.0)
	env := KILRL12NewReplayEnv("ep-4", steps)
	if _, err := env.Replay(); err != nil {
		t.Fatalf("first replay failed: %v", err)
	}
	if _, err := env.Replay(); err == nil {
		t.Fatalf("expected error on second replay")
	}
}

func TestKILRL12ReplayInterruptedResume(t *testing.T) {
	steps := KILRL12createValidEpisode("ep-5", 6, 12.0)
	env := KILRL12NewReplayEnv("ep-5", steps)
	// replay first 3 steps via ReplayFrom(0)
	partial, err := env.ReplayFrom(0)
	if err != nil {
		t.Fatalf("partial replay failed: %v", err)
	}
	if len(partial) != 6 {
		t.Fatalf("expected full replay first call, got %d", len(partial))
	}
	// now resume from step 3 should error because already replayed
	if _, err := env.ReplayFrom(3); err == nil {
		t.Fatalf("expected error when resuming on already replayed episode")
	}
}
