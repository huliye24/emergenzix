package strategy

import "testing"

func TestKraClassicC196_Gates(t *testing.T) {
	s := &KraClassicC196{}
	// High volume & high volatility -> should execute
	ticksHigh := []Tick{{Price: 100, Volume: 1000}, {Price: 101, Volume: 1200}, {Price: 102, Volume: 1100}}
	if !s.ShouldExecute(ticksHigh, 0.003, 2500) {
		t.Fatalf("expected true for high volume and high volatility")
	}

	// Low volume -> false regardless of volatility
	ticksLowVolume := []Tick{{Price: 100, Volume: 10}, {Price: 101, Volume: 12}}
	if s.ShouldExecute(ticksLowVolume, 0.003, 2500) {
		t.Fatalf("expected false for low volume")
	}

	// High volume but low volatility -> false
	ticksLowVol := []Tick{{Price: 100, Volume: 1500}, {Price: 100.1, Volume: 1600}}
	if s.ShouldExecute(ticksLowVol, 0.003, 2000) {
		t.Fatalf("expected false for low volatility")
	}
}
