package strategy

import (
	"github.com/huliye24/emergenzix/platform/core/domain"
	"testing"
)

// TestKraClassicC197_ExitOnDecay verifies that the strategy emits an exit
// decision when the momentum starts to decay after a period of positive
// price slope.
func TestKraClassicC197_ExitOnDecay(t *testing.T) {
	s := NewKraClassicC197()
	ctx := Context{Instrument: "BTCUSDT", NowMs: 0}
	bars := []domain.Bar{
		{Instrument: "BTCUSDT", Open: 1000, Close: 1000},
		{Instrument: "BTCUSDT", Open: 1000, Close: 1010},
		{Instrument: "BTCUSDT", Open: 1010, Close: 1020},
		{Instrument: "BTCUSDT", Open: 1020, Close: 1025},
	}
	var decisions []domain.Decision
	for _, b := range bars {
		decisions = append(decisions, s.OnBar(ctx, b)...)
	}
	if len(decisions) == 0 {
		t.Fatalf("expected exit decision, got none")
	}
	last := decisions[len(decisions)-1]
	if last.Kind != domain.DecisionExit {
		t.Fatalf("expected exit decision, got %v", last.Kind)
	}
}

// TestKraClassicC197_NoExitIfMomentumStable ensures that the strategy
// does not emit an exit when the momentum remains stable or increases.
func TestKraClassicC197_NoExitIfMomentumStable(t *testing.T) {
	s := NewKraClassicC197()
	ctx := Context{Instrument: "BTCUSDT", NowMs: 0}
	bars := []domain.Bar{
		{Instrument: "BTCUSDT", Open: 1000, Close: 1000},
		{Instrument: "BTCUSDT", Open: 1000, Close: 1010},
		{Instrument: "BTCUSDT", Open: 1010, Close: 1021},
		{Instrument: "BTCUSDT", Open: 1021, Close: 1032},
	}
	decisions := []domain.Decision{}
	for _, b := range bars {
		decisions = append(decisions, s.OnBar(ctx, b)...)
	}
	for _, d := range decisions {
		if d.Kind == domain.DecisionExit {
			t.Fatalf("unexpected exit decision when momentum stable")
		}
	}
}
