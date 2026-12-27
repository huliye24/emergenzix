package historical

import (
	"context"
	"fmt"
	"math/rand"
	"time"
)

// KILDNEDN17MockStrategy is a minimal deterministic strategy used in
// experience‑review examples. It implements the Strategy interface.
// The name prefix KILDNEDN17 is required by the task.
//
// UseFailure, when true, causes Run to return an error instead of decisions.
// DecisionCount specifies how many decisions are produced when no failure.
// Each decision has the same Action; Amount grows with the index.
// Timestamp is set to the last bar time.
//
// Example:
//   strat := &KILDNEDN17MockStrategy{DecisionCount: 3}
//   decisions, err := strat.Run(ctx, bars, rand.New(rand.NewSource(42)))
//   // checks decisions, err nil
//
// The StrategyFactory used in examples simply constructs an instance
// with provided parameters.

type KILDNEDN17MockStrategy struct {
	UseFailure    bool
	DecisionCount int
	Action        string
}

// Run implements the Strategy interface.
func (s *KILDNEDN17MockStrategy) Run(ctx context.Context, bars []Bar, rnd *rand.Rand) ([]Decision, error) {
	if s.UseFailure {
		return nil, fmt.Errorf("mock strategy failure as requested")
	}
	if len(bars) == 0 {
		return nil, fmt.Errorf("no bars provided")
	}
	decisions := make([]Decision, s.DecisionCount)
	lastTime := bars[len(bars)-1].Time
	action := s.Action
	if action == "" {
		action = "BUY"
	}
	for i := 0; i < s.DecisionCount; i++ {
		amount := float64(i + 1)
		decisions[i] = Decision{Timestamp: lastTime, Action: action, Amount: amount}
	}
	return decisions, nil
}

// KILDNEDN17MockStrategyFactory adapts the underlying strategy for use
// by the Runner. It satisfies the StrategyFactory signature.
func KILDNEDN17MockStrategyFactory(strategyID, version string, params map[string]string) Strategy {
	_ = strategyID
	_ = version
	_ = params
	return &KILDNEDN17MockStrategy{DecisionCount: 2, Action: "BUY"}
}

// KILDNEDN17ExampleDataLoader provides deterministic Bars for a symbol.
func KILDNEDN17ExampleDataLoader(start time.Time, n int, closeStart float64) func(string) ([]Bar, error) {
	return func(symbol string) ([]Bar, error) {
		bars := make([]Bar, n)
		for i := 0; i < n; i++ {
			t := start.Add(time.Duration(i) * time.Minute)
			price := closeStart + float64(i)
			bars[i] = Bar{Time: t, Open: price, High: price + 1, Low: price - 1, Close: price, Volume: 1000}
		}
		return bars, nil
	}
}

// KILDNEDN17ExampleRunner constructs a Runner with the example loader and strategy factory.
func KILDNEDN17ExampleRunner() *Runner {
	loader := KILDNEDN17ExampleDataLoader(time.Unix(0, 0), 10, 100.0)
	factory := KILDNEDN17MockStrategyFactory
	return NewRunner(loader, factory)
}

// KILDNEDN17BuildExperimentManifest constructs a simple deterministic experiment manifest.
func KILDNEDN17BuildExperimentManifest(symbol string, seed int64) ExperimentManifest {
	return ExperimentManifest{
		DataHash:        "example-hash",
		Start:           time.Unix(0, 0),
		End:             time.Unix(1000, 0),
		Symbols:         []string{symbol},
		StrategyID:      "mock",
		StrategyVersion: "v1",
		Parameters:      map[string]string{},
		RegimeVersion:   "v1",
		RiskAssumption:  "none",
		RandomSeed:      seed,
		Cutoff:          0,
		RunVersion:      "v1",
	}
}
