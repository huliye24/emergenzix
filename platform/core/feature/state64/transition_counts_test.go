package state64

import "testing"

func TestT21CountTransitionsBasic(t *testing.T) {
	sym := "BTCUSDT"
	records := []T21Record{
		{Symbol: sym, Slot: 1, Phase: t21_Early},
		{Symbol: sym, Slot: 2, Phase: t21_Early},
		{Symbol: sym, Slot: 3, Phase: t21_Validation},
		{Symbol: sym, Slot: 3, Phase: t21_Validation}, // duplicate, should be ignored
		{Symbol: sym, Slot: 5, Phase: t21_Validation}, // gap between 3 and 5, no transition
	}

	// Mixed symbol
	records = append(records, []T21Record{
		{Symbol: "ETHUSDT", Slot: 1, Phase: t21_Early},
		{Symbol: "ETHUSDT", Slot: 2, Phase: t21_Early},
		{Symbol: "ETHUSDT", Slot: 3, Phase: t21_Seed},
	}...)

	res := T21CountTransitions(records)

	btc, ok := res[sym]
	if !ok {
		t.Fatalf("no results for %s", sym)
	}

	// Transition counts
	earlyEarly := T21Transition{From: t21_Early, To: t21_Early}
	earlyVal := T21Transition{From: t21_Early, To: t21_Validation}
	if btc.Counts[earlyEarly] != 1 {
		t.Fatalf("expected Early->Early count 1, got %d", btc.Counts[earlyEarly])
	}
	if btc.Counts[earlyVal] != 1 {
		t.Fatalf("expected Early->Validation count 1, got %d", btc.Counts[earlyVal])
	}
	// No Validation->Validation transition
	if valVal, has := btc.Counts[T21Transition{From: t21_Validation, To: t21_Validation}]; has {
		t.Fatalf("did not expect Validation->Validation count, got %d", valVal)
	}

	// Max runs
	if btc.MaxRuns[t21_Early] != 2 {
		t.Fatalf("expected max run for Early 2, got %d", btc.MaxRuns[t21_Early])
	}
	if btc.MaxRuns[t21_Validation] != 1 {
		t.Fatalf("expected max run for Validation 1, got %d", btc.MaxRuns[t21_Validation])
	}
}
