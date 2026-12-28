package strategy

import (
	"github.com/huliye24/emergenzix/platform/core/domain"
	"math"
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
			domain.Flat, domain.DecisionWait},
		{"short momentum",
			domain.Bar{Instrument: "X", Open: 100, Close: 98.5, Volume: 2000, Interval: "1m"},
			domain.Flat, domain.DecisionWait},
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

func TestC010RegressionNoFundamentalsNoValueSignal(t *testing.T) {
	s := &T900x322ClassicC010{}
	got := s.OnBar(Context{}, domain.Bar{Instrument: "X", Open: 100, Close: 110, Volume: 2000})
	if len(got) != 1 || got[0].Kind != domain.DecisionWait || got[0].Side != domain.Flat {
		t.Fatalf("price/volume alone cannot establish value: %+v", got)
	}
}

func TestC010ComparatorOnly(t *testing.T) {
	for _, tc := range []struct {
		open, close, vol float64
		want             int
	}{
		{100, 101, 1000, 1}, {100, 99, 1000, -1}, {100, 100.5, 1000, 0}, {100, 103, 999, 0}, {100, 100, 1000, 0},
	} {
		r := C010FrozenMomentumComparator(tc.open, tc.close, tc.vol)
		if !r.Defined || r.Direction != tc.want || r.Status != "DEFINED_MOMENTUM_ONLY" {
			t.Fatalf("%+v", r)
		}
		got := (&T900x322ClassicC010{}).OnBar(Context{}, domain.Bar{Instrument: "X", Open: tc.open, Close: tc.close, Volume: tc.vol})
		if got[0].Kind != domain.DecisionWait || got[0].Reason != "UNKNOWN_NO_VERIFIED_FUNDAMENTALS" || got[0].Side != domain.Flat {
			t.Fatalf("%+v", got)
		}
	}
	for _, a := range [][3]float64{{0, 1, 1000}, {1, -1, 1000}, {1, 2, -1}, {math.NaN(), 1, 1000}, {1, math.Inf(1), 1000}, {math.SmallestNonzeroFloat64, math.MaxFloat64, 1000}} {
		if r := C010FrozenMomentumComparator(a[0], a[1], a[2]); r.Defined || r.Direction != 0 {
			t.Fatalf("invalid comparator %+v", r)
		}
	}
}
