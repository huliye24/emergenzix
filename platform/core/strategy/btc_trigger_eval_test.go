package strategy

import (
	"testing"

	"github.com/huliye24/emergenzix/platform/core/domain"
)

func triggerBar(high, low, close float64) domain.Bar {
	return domain.Bar{Instrument: "BTCUSDT", High: high, Low: low, Close: close}
}

func flatBars(n int, high, low, close float64) []domain.Bar {
	out := make([]domain.Bar, n)
	for i := range out {
		out[i] = triggerBar(high, low, close)
	}
	return out
}

func TestLeagueTriggerMechanisms(t *testing.T) {
	base := flatBars(7, 110, 90, 100)
	breakoutLong := append([]domain.Bar(nil), base...)
	breakoutLong[6] = triggerBar(120, 100, 120)
	breakoutShort := append([]domain.Bar(nil), base...)
	breakoutShort[6] = triggerBar(100, 80, 80)
	reclaimLong := append([]domain.Bar(nil), base...)
	reclaimLong[5] = triggerBar(100, 90, 95)
	reclaimLong[6] = triggerBar(110, 100, 105)
	reclaimShort := append([]domain.Bar(nil), base...)
	reclaimShort[5] = triggerBar(110, 100, 105)
	reclaimShort[6] = triggerBar(100, 90, 95)

	cases := []struct {
		name      string
		in        LeagueTriggerInput
		wantKind  LeagueTriggerKind
		wantMatch bool
	}{
		{"strength", LeagueTriggerInput{Symbol: "BTC", Direction: domain.Long, PriorPhase: domain.PhaseValidation, Phase: domain.PhaseReinforcement, Bars: base}, LeagueTriggerStrength, true},
		{"repair", LeagueTriggerInput{Symbol: "BTC", Direction: domain.Short, PriorPhase: domain.PhaseDivergence, Phase: domain.PhaseValidation, Bars: base}, LeagueTriggerRepair, true},
		{"breakout long", LeagueTriggerInput{Symbol: "BTC", Direction: domain.Long, Bars: breakoutLong}, LeagueTriggerBreakout, true},
		{"breakout short", LeagueTriggerInput{Symbol: "BTC", Direction: domain.Short, Bars: breakoutShort}, LeagueTriggerBreakout, true},
		{"reclaim long", LeagueTriggerInput{Symbol: "BTC", Direction: domain.Long, Bars: reclaimLong}, LeagueTriggerReclaim, true},
		{"reclaim short", LeagueTriggerInput{Symbol: "BTC", Direction: domain.Short, Bars: reclaimShort}, LeagueTriggerReclaim, true},
		{"breakout tie", LeagueTriggerInput{Symbol: "BTC", Direction: domain.Long, Bars: append(append([]domain.Bar(nil), base[:6]...), triggerBar(110, 100, 110))}, "", false},
		{"insufficient", LeagueTriggerInput{Symbol: "BTC", Direction: domain.Long, Bars: base[:6]}, "", false},
		{"mixed symbol", LeagueTriggerInput{Symbol: "ETH", Direction: domain.Long, Bars: base}, "", false},
		{"invalid direction", LeagueTriggerInput{Symbol: "BTC", Direction: domain.Flat, Bars: base}, "", false},
		{"no trigger", LeagueTriggerInput{Symbol: "BTC", Direction: domain.Long, Bars: base}, "", false},
		{"first trigger strength wins", LeagueTriggerInput{Symbol: "BTC", Direction: domain.Long, PriorPhase: domain.PhaseValidation, Phase: domain.PhaseReinforcement, Bars: breakoutLong}, LeagueTriggerStrength, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			kind, ok := LeagueTrigger(tc.in)
			if ok != tc.wantMatch || kind != tc.wantKind {
				t.Fatalf("got (%q,%v), want (%q,%v)", kind, ok, tc.wantKind, tc.wantMatch)
			}
		})
	}
}
