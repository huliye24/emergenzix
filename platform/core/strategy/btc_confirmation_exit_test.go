package strategy

import (
	"github.com/huliye24/emergenzix/platform/core/domain"
	"testing"
)

func TestFlowCondition(t *testing.T) {
	bar := domain.Bar{QuoteVolume: 100, TakerBuyQuote: 30}
	if !FlowCondition(bar) {
		t.Fatalf("expected true for non‑50%% share")
	}
	bar.TakerBuyQuote = 50
	if FlowCondition(bar) {
		t.Fatalf("expected false for exact 50%% share")
	}
}

func TestVolumeCondition(t *testing.T) {
	// Prepare 21 bars. Last bar volume 30, previous 20 volumes 10...20.
	bars := make([]domain.Bar, 0, 21)
	for i := 0; i < 20; i++ {
		bars = append(bars, domain.Bar{Volume: float64(10 + i)})
	}
	bars = append(bars, domain.Bar{Volume: 30}) // current bar
	if !VolumeCondition(bars) {
		t.Fatalf("expected volume > median of previous 20 bars")
	}
	// Set current bar volume 15 < median (15.5?) < median.
	bars[len(bars)-1].Volume = 15
	if VolumeCondition(bars) {
		t.Fatalf("expected false when volume < median")
	}
	// If less than 20 previous bars, should be false.
	shortBars := bars[:10]
	if VolumeCondition(shortBars) {
		t.Fatalf("expected false when fewer than 20 bars")
	}
}

func TestCombinedCondition(t *testing.T) {
	bars := make([]domain.Bar, 0, 21)
	for i := 0; i < 20; i++ {
		bars = append(bars, domain.Bar{Volume: float64(10 + i)})
	}
	// Flow true, volume true
	bars = append(bars, domain.Bar{Volume: 30, QuoteVolume: 100, TakerBuyQuote: 20})
	if !CombinedCondition(bars) {
		t.Fatalf("expected combined true when both conditions true")
	}
	// Flow false
	bars[len(bars)-1].TakerBuyQuote = 50
	if CombinedCondition(bars) {
		t.Fatalf("expected false when flow false")
	}
	// Volume false
	bars[len(bars)-1].TakerBuyQuote = 20
	bars[len(bars)-1].Volume = 15
	if CombinedCondition(bars) {
		t.Fatalf("expected false when volume false")
	}
	// Less than 20 bars
	short := bars[:10]
	if CombinedCondition(short) {
		t.Fatalf("expected false with insufficient bar history")
	}
}

func TestPhaseCondition(t *testing.T) {
	if !PhaseCondition(domain.PhaseFragile) {
		t.Fatalf("expected true for phase FRAGILE")
	}
	if !PhaseCondition(domain.PhaseDivergence) {
		t.Fatalf("expected true for phase DIVERGENCE")
	}
	if PhaseCondition(domain.PhaseSeed) {
		t.Fatalf("expected false for other phases")
	}
}

func TestHoldCapCondition(t *testing.T) {
	for cap := 1; cap <= 6; cap++ {
		if !HoldCapCondition(cap) {
			t.Fatalf("expected true for cap %d", cap)
		}
	}
	if HoldCapCondition(0) || HoldCapCondition(7) {
		t.Fatalf("expected false for out of range caps")
	}
}

func TestHardProtection(t *testing.T) {
	if !HardProtection() {
		t.Fatalf("hard protection should always return true")
	}
}

func TestShouldExit(t *testing.T) {
	bars := make([]domain.Bar, 0, 21)
	for i := 0; i < 20; i++ {
		bars = append(bars, domain.Bar{Volume: float64(10 + i)})
	}
	bars = append(bars, domain.Bar{Volume: 30, QuoteVolume: 100, TakerBuyQuote: 20})
	// Condition 1: Phase FRAGILE
	if !ShouldExit(domain.PhaseFragile, bars, 0, false) {
		t.Fatalf("expected exit when phase is FRAGILE")
	}
	// Condition 2: Hold cap
	if !ShouldExit(domain.PhaseSeed, bars, 3, false) {
		t.Fatalf("expected exit for hold cap 3")
	}
	// Condition 3: Combined
	if !ShouldExit(domain.PhaseSeed, bars, 0, false) {
		t.Fatalf("expected exit for combined condition")
	}
	// No conditions
	bars = bars[:2]
	if ShouldExit(domain.PhaseSeed, bars, 0, false) {
		t.Fatalf("expected no exit when no conditions satisfied")
	}
	// Hard protection
	if !ShouldExit(domain.PhaseSeed, bars, 0, true) {
		t.Fatalf("expected exit when hard protection enabled")
	}
}
