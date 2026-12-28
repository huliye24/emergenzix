package strategy

import (
	"math"
	"reflect"
	"testing"
)

func TestT900x328ReversalRule_ShouldReverse(t *testing.T) {
	rule := T900x328NewReversalRule(30.0) // RSI < 30 for reversal

	tests := []struct {
		name   string
		prices []float64
		rsi    float64
		want   bool
	}{
		{
			name:   "no cross (ascending prices)",
			prices: []float64{10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23},
			rsi:    20,
			want:   false,
		},
		{
			name:   "crossover with low RSI",
			prices: []float64{20, 20, 20, 20, 20, 20, 20, 20, 20, 20, 5, 5, 5, 50},
			rsi:    25,
			want:   true,
		},
		{
			name:   "crossover but high RSI",
			prices: []float64{20, 20, 20, 20, 20, 20, 20, 20, 20, 20, 5, 5, 5, 50},
			rsi:    35,
			want:   false,
		},
		{
			name:   "insufficient data",
			prices: []float64{5, 6},
			rsi:    10,
			want:   false,
		},
	}

	for _, tc := range tests {
		got := rule.ShouldReverse(tc.prices, tc.rsi)
		if got != tc.want {
			t.Errorf("%s: got %v want %v", tc.name, got, tc.want)
		}
	}
}
func TestC015OriginalCounterexample(t *testing.T) {
	r := T900x328NewReversalRule(30)
	r.ShortWindow = 1000
	defer func() {
		if x := recover(); x != nil {
			t.Errorf("invalid window panic: %v", x)
		}
	}()
	if r.ShouldReverse([]float64{20, 20, 20, 20, 20, 20, 20, 20, 20, 20, 5, 5, 5, 50}, 25) {
		t.Error("invalid window returned signal")
	}
}

func c015Fixture() (C015Plan, []C015Feature, []C015Outcome) {
	z := C015Identity{"SYNTHETIC_ONLY", "frozen", "v1", "fixture", "synthetic-venue", "USD", "UTC-ms", "frozen-rsi"}
	p := C015Plan{z, []string{"A", "B", "C", "D"}, 1, 2, 20, 21, 30, 31, 1, 30, 70}
	in := []C015Feature{}
	out := []C015Outcome{}
	start, end, final, rsi := []float64{1000, 1, 10, 100}, []float64{1100, 2, 5, 100}, []float64{1210, 1, 6, 100}, []float64{80, 80, 20, 50}
	for i, a := range p.Universe {
		in = append(in, C015Feature{z, a, 2, 20, 3, 21, 21, start[i], end[i], rsi[i], true, true})
		out = append(out, C015Outcome{z, a, 20, 30, 31, final[i], true})
	}
	return p, in, out
}
func TestC015FrozenCrossSection(t *testing.T) {
	p, a, o := c015Fixture()
	before := append([]C015Feature(nil), a...)
	r, e := C015Audit(p, a, o)
	if e != nil || r.Status != "SYNTHETIC_COMPARISON_ONLY" || len(r.Ranks) != 4 || r.Ranks[0].Asset != "C" || r.Ranks[3].Asset != "B" || r.RankLow.Count != 1 || r.RankHigh.Count != 1 || math.Abs(r.RankLow.MeanForwardReturn-.2) > 1e-12 || math.Abs(r.RankHigh.MeanForwardReturn+.5) > 1e-12 || r.RSIHigh.Count != 2 || r.Empirical != "HOLD" || !reflect.DeepEqual(a, before) {
		t.Fatal(r, e)
	}
	rev := append([]C015Feature(nil), a...)
	rev[0], rev[3] = rev[3], rev[0]
	q, e := C015Audit(p, rev, o)
	if e != nil || !reflect.DeepEqual(r, q) {
		t.Fatal(q, e)
	}
	q, e = C015Audit(p, a[:3], o)
	if e != nil || q.Status != "UNKNOWN" || q.Ranks != nil || q.MissingRankInputs != 1 {
		t.Fatal(q, e)
	}
	q, e = C015Audit(p, a, o[:3])
	if e != nil || q.Status != "UNKNOWN" || len(q.Ranks) != 4 || q.MissingOutcomes != 1 || q.RankLow.MeanKnown {
		t.Fatal(q, e)
	}
}
func TestC015TieAndPIT(t *testing.T) {
	p, a, o := c015Fixture()
	a[3].EndClose = 50
	r, e := C015Audit(p, a, o)
	if e != nil || r.Status != "UNKNOWN" || len(r.Ranks) != 4 || r.Ranks[0].Rank != r.Ranks[1].Rank || r.Ranks[0].RankZone != "UNKNOWN" {
		t.Fatal(r, e)
	}
	a[1].RSIAvailable = 22
	if q, e := C015Audit(p, a, o); e == nil || q.Status != "INVALID" {
		t.Fatal(q, e)
	}
	p, a, o = c015Fixture()
	a[0].EndClose = math.NaN()
	if q, e := C015Audit(p, a, o); e == nil || q.Status != "INVALID" {
		t.Fatal(q, e)
	}
}
func TestC015UnavailableOutcomeNumericRange(t *testing.T) {
	p, a, o := c015Fixture()
	tiny := math.SmallestNonzeroFloat64
	a[0].StartClose, a[0].EndClose = tiny, tiny
	o[0].EndClose = math.MaxFloat64
	r, e := C015Audit(p, a, o)
	if e != nil || r.KnownOutcomes != 3 || r.MissingOutcomes != 1 || r.Status != "UNKNOWN" {
		t.Fatal("usable denominator must reject overflowing outcome", r, e)
	}
	for _, x := range r.Ranks {
		if x.Asset == "A" && (x.OutcomeKnown || x.ForwardReturn != 0) {
			t.Fatal("unrepresentable outcome payload", x)
		}
	}
}
func TestC015RawUsableDenominator(t *testing.T) {
	p, a, o := c015Fixture()
	a[0].StartClose, a[0].EndClose = math.SmallestNonzeroFloat64, math.SmallestNonzeroFloat64
	o[0].EndClose = math.MaxFloat64
	r, e := C015Audit(p, a, o)
	if e != nil || r.RawKnownOutcomes != 4 || r.KnownOutcomes != 3 || r.MissingOutcomes != 1 {
		t.Fatal(r, e)
	}
}
