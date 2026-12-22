package historical_test

import (
	"context"
	"math/rand"
	"testing"
	"time"

	hist "github.com/huliye24/emergenzix/platform/core/historical"
)

// mockStrategy implements Strategy for testing.
type mockStrategy struct{}

func (m *mockStrategy) Run(ctx context.Context, bars []hist.Bar, rnd *rand.Rand) ([]hist.Decision, error) {
	decisions := make([]hist.Decision, len(bars))
	for i, b := range bars {
		action := "BUY"
		if b.Close < b.Open {
			action = "SELL"
		}
		decisions[i] = hist.Decision{Timestamp: b.Time, Action: action, Amount: 1.0}
	}
	return decisions, nil
}

func TestRunnerIsolation(t *testing.T) {
	loader := func(symbol string) ([]hist.Bar, error) {
		base := time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC)
		bars := []hist.Bar{ {
			Time:   base,
			Open:   1.0,
			High:   2.0,
			Low:    0.0,
			Close:  1.5,
			Volume: 100,
		}, {
			Time:   base.Add(time.Hour),
			Open:   1.5,
			High:   2.5,
			Low:    1.0,
			Close:  1.0,
			Volume: 200,
		}, {
			Time:   base.Add(2 * time.Hour),
			Open:   1.0,
			High:   1.8,
			Low:    0.8,
			Close:  1.3,
			Volume: 150,
		} }
		return bars, nil
	}

	factory := func(strategyID, version string, params map[string]string) hist.Strategy {
		return &mockStrategy{}
	}

	runner := hist.NewRunner(loader, factory)

	manifest := hist.ExperimentManifest{
		DataHash:        "hash1",
		Start:           time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC),
		End:             time.Date(2023, 1, 2, 0, 0, 0, 0, time.UTC),
		Symbols:         []string{"BTCUSD", "ETHUSD"},
		StrategyID:      "mock",
		StrategyVersion: "v1",
		Parameters:      map[string]string{},
		RegimeVersion:   "rv1",
		RiskAssumption:  "ra",
		RandomSeed:      42,
		Cutoff:          0,
		RunVersion:      "v1",
	}

	ctx := context.Background()

	exp1, err := runner.Run(ctx, manifest)
	if err != nil {
		t.Fatalf("run1 error: %v", err)
	}

	exp2, err := runner.Run(ctx, manifest)
	if err != nil {
		t.Fatalf("run2 error: %v", err)
	}

	if exp1.EvidenceHash != exp2.EvidenceHash {
		t.Errorf("reproducibility failed: hash mismatch")
	}

	if len(exp1.ArmResults) != 2 || len(exp2.ArmResults) != 2 {
		t.Fatalf("unexpected arm count: %d, %d", len(exp1.ArmResults), len(exp2.ArmResults))
	}
}
