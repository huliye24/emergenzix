package strategy

import (
	"testing"
	"time"
)

func TestProcessTicks_AccumulateAndBreakout(t *testing.T) {
	breakoutThreshold := 0.1
	minVolume := int64(15)

	// Create ticks: 5 accumulation representative then breakout
	ticks := []Tick{
		{Price: 100, Volume: 10, Timestamp: time.Now()},
		{Price: 101, Volume: 10, Timestamp: time.Now()},
		{Price: 102, Volume: 10, Timestamp: time.Now()},
		{Price: 103, Volume: 10, Timestamp: time.Now()},
		{Price: 104, Volume: 10, Timestamp: time.Now()},
		{Price: 110, Volume: 20, Timestamp: time.Now()},
	}

	states := ProcessTicks(ticks, breakoutThreshold, minVolume)

	expected := []State{StateAccumulation, StateAccumulation, StateAccumulation, StateAccumulation, StateAccumulation, StateBreakout}

	for i, exp := range expected {
		if states[i] != exp {
			t.Errorf("tick %d: expected %v, got %v", i, exp, states[i])
		}
	}
}

func TestProcessTicks_DistributionAfterReversal(t *testing.T) {
	breakoutThreshold := 0.05
	minVolume := int64(10)

	// Ascend to breakout, then reverse
	ticks := []Tick{
		{Price: 100, Volume: 10, Timestamp: time.Now()},
		{Price: 102, Volume: 10, Timestamp: time.Now()},
		{Price: 104, Volume: 10, Timestamp: time.Now()},
		{Price: 105, Volume: 10, Timestamp: time.Now()},
		{Price: 110, Volume: 15, Timestamp: time.Now()},
		{Price: 106, Volume: 12, Timestamp: time.Now()},
	}

	states := ProcessTicks(ticks, breakoutThreshold, minVolume)

	if states[4] != StateBreakout {
		t.Fatalf("expected breakout at tick 4, got %v", states[4])
	}
	if states[5] != StateDistribution {
		t.Fatalf("expected distribution after reversal, got %v", states[5])
	}
}
