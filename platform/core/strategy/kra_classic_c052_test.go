package strategy

import (
	"math"
	"math/rand"
	"reflect"
	"testing"
	"time"
)

func c052Fixture() C052Protocol {
	t0 := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	return C052Protocol{Scope: C052SyntheticScope, FixtureID: "synthetic-1", Version: "1",
		PriceUnit: "quote/base", VolumeUnit: "lots", FrozenAt: t0, Cutoff: t0.Add(time.Hour),
		RangeLow: 90, RangeHigh: 100, BreakoutFraction: .05, ReversalFraction: .05, MinBreakoutVolume: 10}
}
func c052Ticks(p C052Protocol, prices []float64, volumes []int64) []C052Tick {
	out := make([]C052Tick, len(prices))
	for i, x := range prices {
		at := p.FrozenAt.Add(time.Duration(i+1) * time.Second)
		v := p.MinBreakoutVolume
		if volumes != nil {
			v = volumes[i]
		}
		out[i] = C052Tick{EventAt: at, AvailableAt: at, Known: true, Price: x, Volume: v}
	}
	return out
}
func c052AssertCounts(t *testing.T, r C052Report) {
	t.Helper()
	if len(r.Rows) != r.Expected || r.Valid+r.Unknown != r.Expected {
		t.Fatalf("denominator mismatch %+v", r)
	}
	if r.UpBreakouts+r.DownBreakouts != r.DistributionReversals+r.AbsorptionReversals+r.ResetWithoutReversal+r.Interrupted+r.OpenAtCutoff {
		t.Fatalf("episode denominator mismatch %+v", r)
	}
	if r.PerformanceEvaluated || r.TradingPermitted || r.CostBasis != "NOT_EVALUATED_NO_TRADES" {
		t.Fatalf("unexpected performance/authority %+v", r)
	}
}
func c052RequireStates(t *testing.T, r C052Report, want []C052State) {
	t.Helper()
	got := make([]C052State, len(r.Rows))
	for i, row := range r.Rows {
		got[i] = row.State
		if row.Reason == "" {
			t.Fatalf("unexplained row %d", i)
		}
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("states %v want %v", got, want)
	}
	c052AssertCounts(t, r)
}

// Counterexample from original review: a move 100=>110=>130=>120 previously
// remained Breakout because the first breakout price was never updated.
func TestC052ReviewCounterexampleHighWater(t *testing.T) {
	p := c052Fixture()
	input := c052Ticks(p, []float64{100, 110, 130, 120}, []int64{1, 20, 20, 20})
	before := append([]C052Tick(nil), input...)
	r, e := EvaluateC052(p, input)
	if e != nil {
		t.Fatal(e)
	}
	c052RequireStates(t, r, []C052State{C052Range, C052UpBreakout, C052UpBreakout, C052DistributionProxy})
	if r.UpBreakouts != 1 || r.DistributionReversals != 1 || r.OpenAtCutoff != 0 {
		t.Fatal(r)
	}
	again, e := EvaluateC052(p, input)
	if e != nil || !reflect.DeepEqual(r, again) || !reflect.DeepEqual(input, before) {
		t.Fatalf("non-determinism or mutated input: %v", e)
	}
	// Causal prefix: later observations must not revise previous labels.
	prefix, e := EvaluateC052(p, input[:2])
	if e != nil || !reflect.DeepEqual(prefix.Rows, r.Rows[:2]) || prefix.OpenAtCutoff != 1 {
		t.Fatal(prefix, e)
	}
}

func TestC052ReviewCounterexampleOrdering(t *testing.T) {
	p := c052Fixture()
	x := c052Ticks(p, []float64{100, 110}, []int64{1, 20})
	x[0], x[1] = x[1], x[0]
	if r, e := EvaluateC052(p, x); e == nil || r.Expected != 0 || r.Rows != nil {
		t.Fatalf("reverse time should reject, got %+v %v", r, e)
	}
}

func TestC052SymmetricEpisodesAndRearm(t *testing.T) {
	p := c052Fixture()
	x := c052Ticks(p, []float64{95, 82, 70, 74, 77, 95, 110, 125, 115, 95, 84}, nil)
	r, e := EvaluateC052(p, x)
	if e != nil {
		t.Fatal(e)
	}
	c052RequireStates(t, r, []C052State{
		C052Range, C052DownBreakout, C052DownBreakout, C052AbsorptionProxy, C052AbsorptionProxy,
		C052Range, C052UpBreakout, C052UpBreakout, C052DistributionProxy, C052Range, C052DownBreakout})
	if r.UpBreakouts != 1 || r.DownBreakouts != 2 || r.DistributionReversals != 1 || r.AbsorptionReversals != 1 || r.OpenAtCutoff != 1 {
		t.Fatal(r)
	}
}

func TestC052NegativeAndBoundaryResults(t *testing.T) {
	p := c052Fixture()
	p.BreakoutFraction = .125
	p.ReversalFraction = .25
	// A first outside row cannot create an episode. At exactly the upper
	// boundary=112.5, volume 9 is unconfirmed; volume 10 confirms. Return
	// to range=100 is a reset WITHOUT the 25% reversal. A lower boundary
	// 78.75 with volume 10 then starts a down episode, left open.
	x := c052Ticks(p, []float64{120, 100, 112.5, 112.5, 100, 78.75}, []int64{10, 0, 9, 10, 2, 10})
	r, e := EvaluateC052(p, x)
	if e != nil {
		t.Fatal(e)
	}
	c052RequireStates(t, r, []C052State{C052UnconfirmedOutside, C052Range, C052UnconfirmedOutside, C052UpBreakout, C052Range, C052DownBreakout})
	if r.ResetWithoutReversal != 1 || r.OpenAtCutoff != 1 || r.UnconfirmedRows != 2 {
		t.Fatal(r)
	}
	// Exact adverse fraction counts as a reversal.
	p.ReversalFraction = .125
	y := c052Ticks(p, []float64{100, 120, 128, 112}, nil)
	r, e = EvaluateC052(p, y)
	if e != nil {
		t.Fatal(e)
	}
	if r.Rows[3].State != C052DistributionProxy || r.DistributionReversals != 1 {
		t.Fatal(r)
	}
}

func TestC052MissingAndCutoff(t *testing.T) {
	p := c052Fixture()
	p.Cutoff = p.FrozenAt.Add(6 * time.Second)
	x := c052Ticks(p, []float64{95, 110, 0, 120, 95, 110, 125, 0}, nil)
	x[2].Known = false
	x[2].Price = math.NaN()
	x[2].Volume = -1
	// Future availability may carry invalid placeholder payload; it is
	// deliberately not read and cannot extend the high or cause a reversal.
	x[6].Price = math.Inf(1)
	x[7].Price = math.NaN()
	x[7].Volume = -1
	r, e := EvaluateC052(p, x)
	if e != nil {
		t.Fatal(e)
	}
	c052RequireStates(t, r, []C052State{C052Range, C052UpBreakout, C052Unknown, C052UnconfirmedOutside, C052Range, C052UpBreakout, C052Unknown, C052Unknown})
	if r.Unknown != 3 || r.Valid != 5 || r.Interrupted != 1 || r.OpenAtCutoff != 1 ||
		r.Rows[2].Reason != "MISSING" || r.Rows[6].Reason != "AFTER_CUTOFF" {
		t.Fatal(r)
	}
	r2, e := EvaluateC052(p, x[:6])
	if e != nil || !reflect.DeepEqual(r2.Rows, r.Rows[:6]) || r2.OpenAtCutoff != r.OpenAtCutoff {
		t.Fatal(r2, e)
	}
	r3, e := EvaluateC052(p, nil)
	if e != nil || r3.Status != "UNKNOWN" || r3.Expected != 0 {
		t.Fatal(r3, e)
	}
	c052AssertCounts(t, r3)
}

func TestC052Validation(t *testing.T) {
	p := c052Fixture()
	tests := []struct {
		name  string
		alter func(*C052Protocol, []C052Tick)
	}{
		{"wrong scope", func(p *C052Protocol, _ []C052Tick) { p.Scope = "SEALED_TEST" }},
		{"no id", func(p *C052Protocol, _ []C052Tick) { p.FixtureID = "" }},
		{"bad unit", func(p *C052Protocol, _ []C052Tick) { p.VolumeUnit = " lots " }},
		{"freeze/cutoff", func(p *C052Protocol, _ []C052Tick) { p.Cutoff = p.FrozenAt }},
		{"bad range", func(p *C052Protocol, _ []C052Tick) { p.RangeLow = p.RangeHigh }},
		{"nan threshold", func(p *C052Protocol, _ []C052Tick) { p.BreakoutFraction = math.NaN() }},
		{"zero reversal", func(p *C052Protocol, _ []C052Tick) { p.ReversalFraction = 0 }},
		{"infinite reversal", func(p *C052Protocol, _ []C052Tick) { p.ReversalFraction = math.Inf(1) }},
		{"zero min volume", func(p *C052Protocol, _ []C052Tick) { p.MinBreakoutVolume = 0 }},
		{"overflow boundary", func(p *C052Protocol, _ []C052Tick) { p.RangeHigh = math.MaxFloat64 }},
		{"collapsed boundary", func(p *C052Protocol, _ []C052Tick) { p.BreakoutFraction = math.SmallestNonzeroFloat64 }},
		{"duplicate time", func(_ *C052Protocol, x []C052Tick) { x[1].EventAt = x[0].EventAt }},
		{"event before freeze", func(p *C052Protocol, x []C052Tick) { x[0].EventAt = p.FrozenAt }},
		{"available before event", func(p *C052Protocol, x []C052Tick) { x[0].AvailableAt = p.FrozenAt }},
		{"availability regression", func(p *C052Protocol, x []C052Tick) { x[0].AvailableAt = p.FrozenAt.Add(9 * time.Second) }},
		{"zero event", func(_ *C052Protocol, x []C052Tick) { x[0].EventAt = time.Time{} }},
		{"nan price", func(_ *C052Protocol, x []C052Tick) { x[1].Price = math.NaN() }},
		{"infinite price", func(_ *C052Protocol, x []C052Tick) { x[1].Price = math.Inf(1) }},
		{"zero price", func(_ *C052Protocol, x []C052Tick) { x[1].Price = 0 }},
		{"negative volume", func(_ *C052Protocol, x []C052Tick) { x[1].Volume = -1 }},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			q := p
			x := c052Ticks(q, []float64{95, 110}, nil)
			tc.alter(&q, x)
			r, e := EvaluateC052(q, x)
			if e == nil || r.Expected != 0 || r.Rows != nil {
				t.Fatalf("invalid input accepted: %+v %v", r, e)
			}
		})
	}
	if _, e := EvaluateC052(p, make([]C052Tick, C052MaxTicks+1)); e == nil {
		t.Fatal("over-budget input accepted")
	}
}

// Independent integer reference for a single armed episode that never returns
// to the range. The exact adverse ratio test for 1/8 is integer arithmetic,
// independent of EvaluateC052's float threshold and state implementation.
func TestC052IntegerReference(t *testing.T) {
	p := c052Fixture()
	p.ReversalFraction = .125
	rng := rand.New(rand.NewSource(20261228))
	for _, up := range []bool{true, false} {
		for k := 0; k < 64; k++ {
			prices := []float64{95}
			start := 110
			minPrice, maxPrice := 106, 150
			expectedBefore, expectedAfter := C052UpBreakout, C052DistributionProxy
			if !up {
				start = 80
				minPrice, maxPrice = 45, 84
				expectedBefore, expectedAfter = C052DownBreakout, C052AbsorptionProxy
			}
			prices = append(prices, float64(start))
			extreme := start
			reversed := false
			want := []C052State{C052Range, expectedBefore}
			for i := 0; i < 30; i++ {
				x := minPrice + rng.Intn(maxPrice-minPrice+1)
				prices = append(prices, float64(x))
				if !reversed {
					if up {
						if x > extreme {
							extreme = x
						}
						reversed = 8*(extreme-x) >= extreme
					} else {
						if x < extreme {
							extreme = x
						}
						reversed = 8*(x-extreme) >= extreme
					}
				}
				state := expectedBefore
				if reversed {
					state = expectedAfter
				}
				want = append(want, state)
			}
			r, e := EvaluateC052(p, c052Ticks(p, prices, nil))
			if e != nil {
				t.Fatal(e)
			}
			c052RequireStates(t, r, want)
		}
	}
}

func TestC052FrozenMissingCohort(t *testing.T) {
	p := c052Fixture()
	full := c052Ticks(p, []float64{95, 110, 125, 120}, nil)
	expected := []time.Time{}
	for _, x := range full {
		expected = append(expected, x.EventAt)
	}
	// The legacy version cannot bind the frozen cohort; reflection keeps
	// this regression executable against that exact implementation.
	field := reflect.ValueOf(&p).Elem().FieldByName("ExpectedEvents")
	if field.IsValid() {
		field.Set(reflect.ValueOf(expected))
	}
	sparse := []C052Tick{full[0], full[1], full[3]}
	r, e := EvaluateC052(p, sparse)
	if e != nil || r.Expected != 4 || r.Valid != 3 || r.Unknown != 1 || r.Interrupted != 1 || r.OpenAtCutoff != 0 || len(r.Rows) != 4 || r.Rows[2].Reason != "EXPECTED_EVENT_MISSING" || !r.Rows[2].AvailableAt.IsZero() || r.Rows[3].State != C052UnconfirmedOutside {
		t.Fatalf("omission passed as observed path: %+v %v", r, e)
	}
	c052AssertCounts(t, r)
}

func TestC052FrozenCohortTimingAndCopies(t *testing.T) {
	p := c052Fixture()
	x := c052Ticks(p, []float64{95, 110, 125, 120}, nil)
	for _, v := range x {
		p.ExpectedEvents = append(p.ExpectedEvents, v.EventAt)
	}
	before := append([]time.Time(nil), p.ExpectedEvents...)
	// The late row is not in the information set and cannot bridge a breakout.
	x[2].AvailableAt = p.Cutoff.Add(time.Second)
	x[3].AvailableAt = x[2].AvailableAt // preserve actual availability ordering
	x[2].Price = math.NaN()
	r, e := EvaluateC052(p, x)
	if e != nil || !r.CohortBound || r.Expected != 4 || r.Valid != 2 || r.Unknown != 2 || r.Interrupted != 1 || r.OpenAtCutoff != 0 || r.Rows[2].Reason != "AFTER_CUTOFF" {
		t.Fatal(r, e)
	}
	if !reflect.DeepEqual(before, p.ExpectedEvents) {
		t.Fatal("input mutated")
	}
	r.Protocol.ExpectedEvents[0] = time.Time{}
	if !reflect.DeepEqual(before, p.ExpectedEvents) {
		t.Fatal("report aliases input")
	}
	empty, e := EvaluateC052(p, nil)
	if e != nil || empty.Expected != 4 || empty.Unknown != 4 || empty.Valid != 0 || !empty.CohortBound || empty.Status != "UNKNOWN" {
		t.Fatal(empty, e)
	}
	q := p
	q.ExpectedEvents = nil
	legacy, e := EvaluateC052(q, x[:2])
	if e != nil || legacy.CohortBound || legacy.Status != "ORDINAL_UNBOUND_DIAGNOSTIC" {
		t.Fatal(legacy, e)
	}
	for _, edit := range []func(*C052Protocol, []C052Tick){
		func(p *C052Protocol, x []C052Tick) { p.ExpectedEvents[1] = p.ExpectedEvents[0] },
		func(p *C052Protocol, x []C052Tick) { p.ExpectedEvents[0] = p.FrozenAt },
		func(p *C052Protocol, x []C052Tick) { p.ExpectedEvents[3] = p.Cutoff.Add(time.Second) },
		func(p *C052Protocol, x []C052Tick) { p.ExpectedEvents = []time.Time{} },
		func(p *C052Protocol, x []C052Tick) { x[0].EventAt = x[0].EventAt.Add(time.Millisecond) },
	} {
		q := p
		q.ExpectedEvents = append([]time.Time(nil), before...)
		y := append([]C052Tick(nil), x...)
		edit(&q, y)
		if got, e := EvaluateC052(q, y); e == nil || got.Expected != 0 || got.Rows != nil {
			t.Fatal(got, e)
		}
	}
}
