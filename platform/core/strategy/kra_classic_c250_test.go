package strategy

import "testing"

func TestFixedKellyBetterThanBaseline(t *testing.T) {
	initial := 1000.0
	winProb := 0.6
	steps := 50
	trials := 2000

	kStats := RunFixedKelly(initial, winProb, steps, trials)
	bStats := RunBaseline(initial)

	if kStats.MeanFinal <= bStats.MeanFinal {
		t.Fatalf("expected Kelly mean %v to exceed baseline %v", kStats.MeanFinal, bStats.MeanFinal)
	}
}

func TestFixedKellyRuinProbability(t *testing.T) {
	initial := 1000.0
	winProb := 0.6
	steps := 100
	trials := 2000

	kStats := RunFixedKelly(initial, winProb, steps, trials)

	if kStats.RuinProb > 0.01 {
		t.Fatalf("expected ruin probability <= 0.01, got %v", kStats.RuinProb)
	}
}
