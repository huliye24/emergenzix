package strategy

import (
	"github.com/huliye24/emergenzix/platform/core/domain"
	"testing"
)

func TestKraClassicC219TrendChange(t *testing.T) {
	s := NewKraClassicC219()
	// Feed 10 rising bars to establish bullish trend.
	for i := 0; i < 10; i++ {
		bar := domain.Bar{Instrument: "BTC-USDT", Close: float64(100 + i)}
		decisions := s.OnBar(struct{}{}, bar)
		if len(decisions) != 1 {
			t.Fatalf("expected 1 decision, got %d", len(decisions))
		}
		if decisions[0].Kind != domain.DecisionWait && i < 9 {
			t.Fatalf("expected wait on bar %d, got %s", i, decisions[0].Kind)
		}
	}
	// Next bar bullish still, still wait.
	bar := domain.Bar{Instrument: "BTC-USDT", Close: 110}
	decisions := s.OnBar(struct{}{}, bar)
	if decisions[0].Kind != domain.DecisionWait {
		t.Fatalf("expected wait on rising bar, got %s", decisions[0].Kind)
	}
	// Flip to bearish.
	bar = domain.Bar{Instrument: "BTC-USDT", Close: 85}
	decisions = s.OnBar(struct{}{}, bar)
	if decisions[0].Kind != domain.DecisionEnter || decisions[0].Side != domain.Short {
		t.Fatalf("expected short entry on trend flip, got %s %v", decisions[0].Kind, decisions[0].Side)
	}
	// Another bearish bar, wait.
	bar = domain.Bar{Instrument: "BTC-USDT", Close: 80}
	decisions = s.OnBar(struct{}{}, bar)
	if decisions[0].Kind != domain.DecisionWait {
		t.Fatalf("expected wait on bearish bar, got %s", decisions[0].Kind)
	}
	// Flip back to bullish.
	bar = domain.Bar{Instrument: "BTC-USDT", Close: 120}
	decisions = s.OnBar(struct{}{}, bar)
	if decisions[0].Kind != domain.DecisionEnter || decisions[0].Side != domain.Long {
		t.Fatalf("expected long entry on reverse trend, got %s %v", decisions[0].Kind, decisions[0].Side)
	}
}
