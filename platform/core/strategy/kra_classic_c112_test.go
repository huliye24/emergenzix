package strategy

import (
	"math"
	"math/rand"
	"reflect"
	"testing"
)

func c112Fixture() C112Config {
	return C112Config{SourceID: "fixture-source", DatasetVersion: "synthetic-v1", Market: "fixture", PriceTickUnit: "one tick", TimeUnit: "UTC_UNIX_MS", Scope: "SYNTHETIC_ENGINEERING", FrozenAt: 99, SessionStart: 100, SessionEnd: 110, Cutoff: 111, LowerTick: 100, UpperTickExclusive: 104, BinWidthTicks: 1, ValueAreaBP: 7000, ExpectedIntervals: 4}
}
func c112Row(a, b, p int64) C112Interval {
	return C112Interval{SourceID: "fixture-source", DatasetVersion: "synthetic-v1", Market: "fixture", PriceTickUnit: "one tick", TimeUnit: "UTC_UNIX_MS", Scope: "SYNTHETIC_ENGINEERING", Start: a, End: b, AvailableAt: b, Known: true, PriceTick: p}
}
func c112CheckMass(t *testing.T, r C112Report) {
	t.Helper()
	var total int64
	var count int
	for _, b := range r.Bins {
		total += b.OccupiedMillis
		count += b.Intervals
	}
	if total != r.ObservedMillis || count != r.KnownIntervals || r.ExpectedMillis != r.ObservedMillis+r.MissingMillis ||
		r.MissingMillis != r.UnknownIntervalMillis+r.UncoveredGapMillis || r.ExpectedIntervals != r.KnownIntervals+r.MissingIntervals ||
		r.TradingPermitted || r.CostStatus != "NOT_EVALUATED_NO_TRADES" {
		t.Fatal("mass/authority mismatch", r)
	}
}

func TestC112TimeProfileHandTieAndBoundary(t *testing.T) {
	c := c112Fixture()
	v := []C112Interval{c112Row(100, 102, 100), c112Row(102, 105, 101), c112Row(105, 108, 102), c112Row(108, 110, 103)}
	before := append([]C112Interval(nil), v...)
	r, e := CalculateC112TimeProfile(c, v)
	if e != nil || r.Status != "COMPLETE_SYNTHETIC_TIME_PROFILE" || !r.POCKnown || !r.ValueAreaKnown ||
		r.POCLowerTick != 101 || r.POCUpperTickExclusive != 102 || r.POCTieCount != 2 ||
		r.TargetMillis != 7 || r.ValueAreaMillis != 8 || r.ValueAreaLowerTick != 100 || r.ValueAreaUpperTickExclusive != 103 {
		t.Fatal(r, e)
	}
	for i, x := range []int64{2, 3, 3, 2} {
		if r.Bins[i].OccupiedMillis != x {
			t.Fatal(r.Bins)
		}
	}
	c112CheckMass(t, r)
	again, e := CalculateC112TimeProfile(c, v)
	if e != nil || !reflect.DeepEqual(r, again) || !reflect.DeepEqual(v, before) {
		t.Fatal("nondeterminism or mutation", e)
	}
}

func TestC112EmptyBinAndIncomplete(t *testing.T) {
	c := c112Fixture()
	c.ExpectedIntervals = 2
	c.UpperTickExclusive = 103
	c.ValueAreaBP = 7500
	r, e := CalculateC112TimeProfile(c, []C112Interval{c112Row(100, 105, 100), c112Row(105, 110, 102)})
	if e != nil || !r.POCKnown || r.POCLowerTick != 100 || r.Bins[1].OccupiedMillis != 0 || r.ValueAreaMillis != 10 || r.TargetMillis != 8 || r.ValueAreaUpperTickExclusive != 103 {
		t.Fatal(r, e)
	}
	c112CheckMass(t, r)
	c = c112Fixture()
	c.ExpectedIntervals = 4
	c.Cutoff = 106
	late := c112Row(105, 107, math.MaxInt64)
	v := []C112Interval{c112Row(100, 102, 101), {Start: 103, End: 105}, late}
	r, e = CalculateC112TimeProfile(c, v)
	if e != nil || r.POCKnown || r.ValueAreaKnown || r.Status != "UNKNOWN_INCOMPLETE_SESSION" || r.ObservedMillis != 2 ||
		r.UnknownIntervalMillis != 2 || r.UncoveredGapMillis != 6 || r.MissingMillis != 8 || r.MissingIntervals != 3 || r.LateIntervals != 0 {
		t.Fatal(r, e)
	}
	c112CheckMass(t, r)
	r, e = CalculateC112TimeProfile(c, nil)
	if e != nil || r.POCKnown || r.ObservedMillis != 0 || r.MissingMillis != 10 || r.MissingIntervals != 4 {
		t.Fatal(r, e)
	}
	c112CheckMass(t, r)
	// Even complete elapsed time cannot prove completeness if expected rows are missing.
	c = c112Fixture()
	r, e = CalculateC112TimeProfile(c, []C112Interval{c112Row(100, 110, 100)})
	if e != nil || r.POCKnown || r.MissingMillis != 0 || r.MissingIntervals != 3 {
		t.Fatal(r, e)
	}
}

func TestC112BoundsAndUnknownAvailability(t *testing.T) {
	c := c112Fixture()
	for _, tc := range []struct {
		name string
		rows []C112Interval
	}{
		{"overlap", []C112Interval{c112Row(100, 104, 101), c112Row(103, 106, 102)}},
		{"left outside", []C112Interval{c112Row(99, 102, 101)}},
		{"right outside", []C112Interval{c112Row(109, 111, 101)}},
		{"zero duration end boundary", []C112Interval{c112Row(110, 110, 101)}},
		{"outside tick exclusive", []C112Interval{c112Row(100, 102, 104)}},
		{"early availability", []C112Interval{{Start: 100, End: 102, AvailableAt: 101, Known: true, PriceTick: 100}}},
		{"missing carries price", []C112Interval{{Start: 100, End: 102, PriceTick: 100}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if r, e := CalculateC112TimeProfile(c, tc.rows); e == nil || r.POCKnown {
				t.Fatal(r, e)
			}
		})
	}
	for _, mut := range []func(*C112Config){
		func(c *C112Config) { c.Scope = "REAL_DATA" }, func(c *C112Config) { c.TimeUnit = "seconds" },
		func(c *C112Config) { c.PriceTickUnit = " " }, func(c *C112Config) { c.FrozenAt = c.SessionStart + 1 },
		func(c *C112Config) { c.BinWidthTicks = 3 }, func(c *C112Config) { c.ValueAreaBP = 0 },
		func(c *C112Config) { c.ExpectedIntervals = C112MaxIntervals + 1 },
		func(c *C112Config) { c.UpperTickExclusive = c.LowerTick + C112MaxBins + 1 },
	} {
		bad := c
		mut(&bad)
		if _, e := CalculateC112TimeProfile(bad, nil); e == nil {
			t.Fatal("bad config", bad)
		}
	}
	if _, e := CalculateC112TimeProfile(c, make([]C112Interval, 5)); e == nil {
		t.Fatal("excess count")
	}
	// Extreme duration: exact ceil fraction without overflowing a product.
	c.SessionStart = 1
	c.FrozenAt = 1
	c.SessionEnd = math.MaxInt64
	c.Cutoff = math.MaxInt64
	c.ExpectedIntervals = 1
	c.ValueAreaBP = 10000
	r, e := CalculateC112TimeProfile(c, []C112Interval{c112Row(1, math.MaxInt64, 100)})
	if e != nil || r.TargetMillis != math.MaxInt64-1 || r.ValueAreaMillis != r.TargetMillis {
		t.Fatal(r, e)
	}
	c112CheckMass(t, r)
}

// Independent integer-millisecond oracle: expand tiny synthetic intervals one
// millisecond each, unlike production duration aggregation. Compare all bins.
func TestC112IndependentTimeMassReference(t *testing.T) {
	rng := rand.New(rand.NewSource(425))
	for i := 0; i < 128; i++ {
		c := c112Fixture()
		c.SessionEnd = c.SessionStart + 20
		c.Cutoff = c.SessionEnd
		c.ExpectedIntervals = 1 + rng.Intn(6)
		v := make([]C112Interval, c.ExpectedIntervals)
		want := make([]int64, 4)
		start := c.SessionStart
		for j := range v {
			end := start + 1
			if j == len(v)-1 {
				end = c.SessionEnd
			} else {
				end += int64(rng.Intn(2))
			}
			p := 100 + int64(rng.Intn(4))
			v[j] = c112Row(start, end, p)
			for at := start; at < end; at++ {
				want[p-100]++
			}
			start = end
		}
		r, e := CalculateC112TimeProfile(c, v)
		if e != nil {
			t.Fatal(e)
		}
		var got []int64
		for _, b := range r.Bins {
			got = append(got, b.OccupiedMillis)
		}
		if !reflect.DeepEqual(want, got) {
			t.Fatal(want, got)
		}
		c112CheckMass(t, r)
	}
}

func TestC112RowIdentityBinding(t *testing.T) {
	c := c112Fixture()
	c.ExpectedIntervals = 1
	for _, mut := range []func(*C112Interval){
		func(x *C112Interval) { x.SourceID = "" }, func(x *C112Interval) { x.Market = "other" },
		func(x *C112Interval) { x.DatasetVersion = "v2" }, func(x *C112Interval) { x.PriceTickUnit = "other unit" },
		func(x *C112Interval) { x.TimeUnit = "seconds" }, func(x *C112Interval) { x.Scope = "REAL_DATA" },
	} {
		x := c112Row(100, 110, 101)
		mut(&x)
		if r, e := CalculateC112TimeProfile(c, []C112Interval{x}); e == nil || r.POCKnown {
			t.Fatal("unbound interval", r, e)
		}
	}
}

func TestC112CutoffVisiblePrefix(t *testing.T) {
	c := c112Fixture()
	c.Cutoff = 106
	rows := []C112Interval{c112Row(100, 102, 100), {Start: 103, End: 105}}
	want, e := CalculateC112TimeProfile(c, rows)
	if e != nil {
		t.Fatal(e)
	}
	future := c112Row(105, 108, math.MaxInt64)
	late := c112Row(102, 103, math.MaxInt64)
	late.AvailableAt = 107
	got, e := CalculateC112TimeProfile(c, append(append([]C112Interval(nil), rows...), future))
	if e != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("future interval metadata: %+v vs %+v, %v", got, want, e)
	}
	got, e = CalculateC112TimeProfile(c, []C112Interval{rows[0], late, rows[1], future})
	if e != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("postcutoff receipt metadata: %+v vs %+v, %v", got, want, e)
	}
	// An actually visible delayed completion is counted and can contribute.
	c.Cutoff = 108
	late.PriceTick = 102
	got, e = CalculateC112TimeProfile(c, []C112Interval{rows[0], late, rows[1]})
	if e != nil || got.ObservedMillis != 3 || got.InputIntervals != 3 || got.LateIntervals != 1 {
		t.Fatal(got, e)
	}
}

func TestC112MissingPlaceholderIdentity(t *testing.T) {
	c := c112Fixture()
	x := C112Interval{Start: 100, End: 102, Market: "foreign"}
	if q, e := CalculateC112TimeProfile(c, []C112Interval{x}); e == nil || q.InputIntervals != 0 {
		t.Error("foreign placeholder accepted")
	}
	x.Market = c.Market
	if q, e := CalculateC112TimeProfile(c, []C112Interval{x}); e == nil || q.InputIntervals != 0 {
		t.Error("partial placeholder accepted")
	}
}
func TestC112MissingPlaceholderAndNotDueMillis(t *testing.T) {
	c := c112Fixture()
	c.Cutoff = 106
	x := C112Interval{Start: 100, End: 102}
	r, e := CalculateC112TimeProfile(c, []C112Interval{x})
	if e != nil || r.MissingMillis != 10 || r.UncoveredGapMillis != 8 || r.UnknownIntervalMillis != 2 || r.NotDueMillis != 4 {
		t.Fatal(r, e)
	}
	x = c112Row(100, 102, 100)
	x.Known = false
	x.PriceTick = 0
	x.AvailableAt = 0
	q, e := CalculateC112TimeProfile(c, []C112Interval{x})
	if e != nil || !reflect.DeepEqual(r, q) {
		t.Fatal(q, e)
	}
	x.SourceID = "other"
	if q, e = CalculateC112TimeProfile(c, []C112Interval{x}); e == nil || q.InputIntervals != 0 {
		t.Fatal(q, e)
	}
	c.Cutoff = c.FrozenAt
	q, e = CalculateC112TimeProfile(c, nil)
	if e != nil || q.NotDueMillis != 10 || q.MissingMillis != 10 || q.UncoveredGapMillis != 10 {
		t.Fatal(q, e)
	}
}
