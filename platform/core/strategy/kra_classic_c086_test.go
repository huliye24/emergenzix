package strategy

import (
	"testing"

	"github.com/huliye24/emergenzix/platform/core/domain"
)

func TestKRAC086KraClassicC086(t *testing.T) {
	stg := KRAC086NewKraClassicC086()

	bars := []domain.Bar{
		{Instrument: "BTCUSD", Close: 100},
		{Instrument: "BTCUSD", Close: 100.4}, // small change
		{Instrument: "BTCUSD", Close: 100.8}, // small change
		{Instrument: "BTCUSD", Close: 105},   // large jump, should trigger enter
	}

	for i, b := range bars {
		decisions := stg.OnBar(Context{}, b)
		if i < 3 {
			// First three bars should produce DecisionWait.
			if len(decisions) != 1 || decisions[0].Kind != domain.DecisionWait {
				t.Fatalf("bar %d: expected wait decision, got %+v", i, decisions)
			}
		} else {
			// Last bar should produce DecisionEnter.
			if len(decisions) != 1 || decisions[0].Kind != domain.DecisionEnter {
				t.Fatalf("bar %d: expected enter decision, got %+v", i, decisions)
			}
			if decisions[0].Side != domain.Long {
				t.Fatalf("bar %d: expected long side, got %v", i, decisions[0].Side)
			}
		}
	}
}
