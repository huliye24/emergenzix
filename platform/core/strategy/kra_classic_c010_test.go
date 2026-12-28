package strategy

import (
	"github.com/huliye24/emergenzix/platform/core/domain"
	"testing"
)

func TestT900x322ClassicC010Metadata(t *testing.T) {
	s := &T900x322ClassicC010{}
	if got := s.ID(); got != "C010" {
		t.Fatalf("ID() = %s, want C010", got)
	}
	if got := s.Version(); got != 1 {
		t.Fatalf("Version() = %d, want 1", got)
	}
}

func TestT900x322ClassicC010OnBar(t *testing.T) {
	s := &T900x322ClassicC010{}
	bars := []struct {
		name   string
		bar    domain.Bar
		want   domain.Side
		expect domain.DecisionKind
	}{
		{"long momentum",
			domain.Bar{Instrument: "X", Open: 100, Close: 101.5, Volume: 2000, Interval: "1m"},
			domain.Long, domain.DecisionEnter},
		{"short momentum",
			domain.Bar{Instrument: "X", Open: 100, Close: 98.5, Volume: 2000, Interval: "1m"},
			domain.Short, domain.DecisionEnter},
		{"low volume",
			domain.Bar{Instrument: "X", Open: 100, Close: 110, Volume: 500, Interval: "1m"},
			domain.Flat, domain.DecisionWait},
		{"small movement",
			domain.Bar{Instrument: "X", Open: 100, Close: 100.5, Volume: 2000, Interval: "1m"},
			domain.Flat, domain.DecisionWait},
	}

	for _, tc := range bars {
		decisions := s.OnBar(Context{}, tc.bar)
		if len(decisions) != 1 {
			t.Fatalf("%s: expected 1 decision, got %d", tc.name, len(decisions))
		}
		dec := decisions[0]
		if dec.Kind != tc.expect {
			t.Errorf("%s: kind = %s, want %s", tc.name, dec.Kind, tc.expect)
		}
		if dec.Side != tc.want {
			t.Errorf("%s: side = %v, want %v", tc.name, dec.Side, tc.want)
		}
		if dec.Instrument != "X" {
			t.Errorf("%s: instrument = %s", tc.name, dec.Instrument)
		}
	}
}
