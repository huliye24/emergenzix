package strategy

import "testing"

func TestClassicC238EntryAdvantage(t *testing.T) {
	// Define synthetic data.
	entryA := []float64{1.0, 1.5, 1.2, 1.1, 0.9}
	entryB := []float64{1.1, 1.6, 1.3, 1.2, 1.0}
	exit := []float64{1.3, 1.7, 1.5, 1.4, 1.2}

	// Baseline using first candidate.
	baseline := RandomBaselineEntries(entryA, exit)
	baselineRate := Simulate(baseline)

	// Entry‑advantage using lower of the two candidates.
	adv := AdjustEntriesWithAdvantage(entryA, entryB, exit)
	advRate := Simulate(adv)

	if baselineRate >= advRate {
		t.Fatalf("expected advantage strategy to have higher win rate, got baseline %v, advantage %v", baselineRate, advRate)
	}

	// Verify that the win rates are within [0,1]
	if baselineRate < 0 || baselineRate > 1 || advRate < 0 || advRate > 1 {
		t.Fatalf("win rates out of bounds: baseline %v, adv %v", baselineRate, advRate)
	}
}

// Optional sanity check: running Simulate with empty slice returns 0.
func TestSimulateEmpty(t *testing.T) {
	if Simulate(nil) != 0 {
		t.Fatalf("expected 0 for empty trade slice")
	}
}
