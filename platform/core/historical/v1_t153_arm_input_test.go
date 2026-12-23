package historical

import (
	"context"
	"fmt"
	"math/rand"
	"testing"
	"time"
)

type armInputTestStrategy struct {
	calls int
	out   []Decision
	seen  []float64
}

func (s *armInputTestStrategy) Run(ctx context.Context, bars []Bar, rnd *rand.Rand) ([]Decision, error) {
	s.calls++
	if len(bars) > 0 {
		s.seen = append(s.seen, bars[0].Close)
		bars[0].Close = 999
	}
	s.out[0] = Decision{Action: fmt.Sprintf("call%d", s.calls), Amount: float64(s.calls)}
	return s.out, nil
}

func TestV1T153_1_ArmInputIsolation(t *testing.T) {
	sharedBars := []Bar{{Time: time.Unix(1000, 0).UTC(), Close: 100}}
	sharedParams := map[string]string{"p": "orig"}
	strategy := &armInputTestStrategy{out: []Decision{{Action: "initial"}}}
	loader := func(symbol string) ([]Bar, error) { return sharedBars, nil }
	factory := func(id, version string, params map[string]string) Strategy {
		params["p"] = "mutated"
		return strategy
	}
	r := NewRunner(loader, factory)
	manifest := ExperimentManifest{
		DataHash: "hash", Start: time.Unix(0, 0), End: time.Unix(2000, 0),
		Symbols: []string{"BTC", "ETH"}, StrategyID: "s", Parameters: sharedParams, RandomSeed: 7,
	}
	res, err := r.Run(context.Background(), manifest)
	if err != nil {
		t.Fatal(err)
	}
	if sharedBars[0].Close != 100 {
		t.Fatalf("caller bars mutated: %v", sharedBars[0].Close)
	}
	if sharedParams["p"] != "orig" {
		t.Fatalf("caller params mutated: %v", sharedParams["p"])
	}
	if len(res.ArmResults) != 2 {
		t.Fatalf("expected 2 arms, got %d", len(res.ArmResults))
	}
	if res.ArmResults[0].Decisions[0].Action != "call1" || res.ArmResults[1].Decisions[0].Action != "call2" {
		t.Fatalf("decision slices shared: %+v", res.ArmResults)
	}
	if len(strategy.seen) != 2 || strategy.seen[0] != 100 || strategy.seen[1] != 100 {
		t.Fatalf("second arm saw mutated bars: %v", strategy.seen)
	}
}
