package historical

import (
	"math"
	"testing"
	"time"
)

func TestT900x186LegacyRegression(t *testing.T) {
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	end := start.Add(time.Second)
	for _, q := range []float64{math.NaN(), math.Inf(1), math.Inf(-1), -1} {
		if s, e := T900x186ComputeSignedFlow([]T900x186TradeObservation{{ID: "x", Timestamp: start, Qty: q, Side: "buy"}}, time.Second, start, end); e == nil {
			t.Errorf("invalid accepted q=%g %+v", q, s)
		}
	}
	if s, e := T900x186ComputeSignedFlow([]T900x186TradeObservation{{ID: "zero", Timestamp: start, Qty: 0, Side: "buy"}}, time.Second, start, end); e != nil || s.BuyCount != 1 || s.BuyVolume != 0 {
		t.Errorf("zero quantity %v %v", s, e)
	}
	if s, e := T900x186ComputeSignedFlow([]T900x186TradeObservation{{ID: "x", Timestamp: start, Qty: math.MaxFloat64, Side: "buy"}, {ID: "y", Timestamp: start, Qty: math.MaxFloat64, Side: "buy"}}, time.Second, start, end); e == nil {
		t.Errorf("overflow accepted %+v", s)
	}
	if s, e := T900x186ComputeSignedFlow(nil, time.Nanosecond, start, start.Add(10001*time.Nanosecond)); e == nil {
		t.Errorf("bucket bound absent: %+v", s)
	}
	if s, e := T900x186ComputeSignedFlow(nil, time.Hour, time.Date(1700, 1, 1, 0, 0, 0, 0, time.UTC), time.Date(2200, 1, 1, 0, 0, 0, 0, time.UTC)); e == nil {
		t.Errorf("time.Sub saturation accepted: %+v", s)
	}
}

func TestT900x186BucketBoundaryUnknownAndZero(t *testing.T) {
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	end := start.Add(35 * time.Nanosecond)
	obs := []T900x186TradeObservation{{"endMinusOne", end.Add(-time.Nanosecond), 2, "unknown"}, {"zero", start.Add(20 * time.Nanosecond), 0, "sell"}, {"first", start, 3, "buy"}, {"edge", start.Add(10 * time.Nanosecond), 1, "sell"}}
	s, e := T900x186ComputeSignedFlow(obs, 10*time.Nanosecond, start, end)
	if e != nil || s.Count != 4 || s.BuyCount != 1 || s.SellCount != 2 || s.UnknownCount != 1 || s.BuyVolume != 3 || s.SellVolume != 1 || s.UnknownVolume != 2 || s.KnownVolume != 4 || s.TotalVolume != 6 || s.Imbalance != .5 || s.UnknownFraction != 1.0/3 || s.EmptyBuckets != 0 || len(s.Buckets) != 4 || s.PITBound {
		t.Fatalf("%+v %v", s, e)
	}
	for i, b := range s.Buckets {
		if b.Empty || b.Totals.Count != 1 {
			t.Fatalf("bucket%d %+v", i, b)
		}
	}
	if s.Buckets[3].End != end || s.Buckets[3].Totals.ImbalanceKnown || !math.IsNaN(s.Buckets[3].Totals.Imbalance) || s.Buckets[3].Totals.UnknownFraction != 1 || s.Buckets[2].Totals.ImbalanceKnown || s.Buckets[2].Totals.UnknownFractionKnown {
		t.Fatalf("unknown/partial %+v", s.Buckets)
	}
	s, e = T900x186ComputeSignedFlow(obs[:1], 10*time.Nanosecond, start, end)
	if e != nil || s.EmptyBuckets != 3 || !s.Buckets[0].Empty || s.Buckets[3].Empty || s.ImbalanceKnown || !math.IsNaN(s.Imbalance) {
		t.Fatalf("%+v %v", s, e)
	}
	if _, e := T900x186ComputeSignedFlow([]T900x186TradeObservation{{"end", end, 1, "buy"}}, 10*time.Nanosecond, start, end); e == nil {
		t.Fatal("exclusive end accepted")
	}
}
func TestT900x186ExactShuffleAndCancellation(t *testing.T) {
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	end := start.Add(time.Second)
	x := []T900x186TradeObservation{{"a", start, 1, "buy"}, {"b", start, math.Ldexp(1, -54), "buy"}, {"c", start, 1, "sell"}}
	s, e := T900x186ComputeSignedFlow(x, time.Second, start, end)
	if e != nil || s.Imbalance <= 0 || !s.ImbalanceKnown || s.Imbalance != math.Ldexp(1, -55) {
		t.Fatalf("rounded neutrality %+v %v", s, e)
	}
	if x[0].ID != "a" || x[1].Qty != math.Ldexp(1, -54) || x[2].ID != "c" {
		t.Fatal("mutation")
	}
	y := []T900x186TradeObservation{x[2], x[1], x[0]}
	t2, e := T900x186ComputeSignedFlow(y, time.Second, start, end)
	if e != nil || t2.Imbalance != s.Imbalance || t2.BuyVolume != s.BuyVolume || t2.SellVolume != s.SellVolume || t2.TotalVolume != s.TotalVolume || t2.Count != s.Count {
		t.Fatalf("shuffle %+v %+v %v", s, t2, e)
	}
}
func TestT900x186InvalidIdentityTimeAndBudget(t *testing.T) {
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	end := start.Add(time.Second)
	row := T900x186TradeObservation{"x", start, 1, "buy"}
	cases := [][]T900x186TradeObservation{{row, row}, {{"", start, 1, "buy"}}, {{"x", time.Time{}, 1, "buy"}}, {{"x", start.In(time.FixedZone("notUTC", 3600)), 1, "buy"}}, {{"x", start, 1, "side"}}, {{"x", start.Add(-1), 1, "buy"}}}
	for _, x := range cases {
		if _, e := T900x186ComputeSignedFlow(x, time.Second, start, end); e == nil {
			t.Errorf("invalid accepted %+v", x)
		}
	}
	if _, e := T900x186ComputeSignedFlow(make([]T900x186TradeObservation, T900x186MaxObservations+1), time.Second, start, end); e == nil {
		t.Fatal("observation bound absent")
	}
}
func TestT900x186FrozenIdentityAndAvailability(t *testing.T) {
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	end := start.Add(time.Second)
	p := T900x186Plan{Scope: T900x186SyntheticScope, Source: "fixture", DatasetVersion: "v1", Instrument: "BTC", QuantityUnit: "BTC", FrozenAt: start.Add(-time.Second), RangeStart: start, RangeEnd: end, Cutoff: end.Add(time.Second), BucketWidth: time.Second, ExpectedObservations: 1}
	row := T900x186FrozenObservation{Observation: T900x186TradeObservation{"a", start, 1, "unknown"}, Scope: p.Scope, Source: p.Source, DatasetVersion: p.DatasetVersion, Instrument: p.Instrument, QuantityUnit: p.QuantityUnit, AvailableAt: end}
	s, e := T900x186AuditSignedFlow(p, []T900x186FrozenObservation{row})
	if e != nil || !s.PITBound || s.Scope != p.Scope || s.Source != p.Source || s.Cutoff != p.Cutoff || s.Count != 1 || s.ImbalanceKnown || s.UnknownFraction != 1 {
		t.Fatalf("%+v %v", s, e)
	}
	for _, mut := range []func(*T900x186FrozenObservation){func(r *T900x186FrozenObservation) { r.QuantityUnit = "USD" }, func(r *T900x186FrozenObservation) { r.Source = "other" }, func(r *T900x186FrozenObservation) { r.DatasetVersion = "v2" }, func(r *T900x186FrozenObservation) { r.AvailableAt = p.Cutoff.Add(time.Nanosecond) }, func(r *T900x186FrozenObservation) { r.AvailableAt = start.Add(-time.Nanosecond) }} {
		a := row
		mut(&a)
		if _, e := T900x186AuditSignedFlow(p, []T900x186FrozenObservation{a}); e == nil {
			t.Fatalf("invalid frozen row %+v", a)
		}
	}
	if _, e := T900x186AuditSignedFlow(p, nil); e == nil {
		t.Fatal("missing expected row accepted")
	}
}
func TestT900x186IndependentIntegerReference(t *testing.T) {
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	end := start.Add(53 * time.Nanosecond)
	for seed := 0; seed < 128; seed++ {
		var b, s, u [6]int
		var obs []T900x186TradeObservation
		for i := 0; i < 33; i++ {
			offset := (seed*(i+3) + i*i) % 53
			q := (seed + i*7) % 17
			side := []string{"buy", "sell", "unknown"}[(seed*3+i)%3]
			j := offset / 10
			switch side {
			case "buy":
				b[j] += q
			case "sell":
				s[j] += q
			case "unknown":
				u[j] += q
			}
			obs = append(obs, T900x186TradeObservation{ID: string(rune('A' + i)), Timestamp: start.Add(time.Duration(offset)), Qty: float64(q), Side: side})
		}
		got, e := T900x186ComputeSignedFlow(obs, 10*time.Nanosecond, start, end)
		if e != nil {
			t.Fatal(e)
		}
		for j, v := range got.Buckets {
			if v.Totals.BuyVolume != float64(b[j]) || v.Totals.SellVolume != float64(s[j]) || v.Totals.UnknownVolume != float64(u[j]) {
				t.Fatalf("seed%d bin%d %+v", seed, j, v)
			}
		}
	}
}

func TestT900x186ExactIntegerCeilingLargeRange(t *testing.T) {
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	width := time.Duration(1 << 53)
	end := start.Add(width + 1)
	x := []T900x186TradeObservation{{"before", start.Add(width - 1), 1, "buy"}, {"at", start.Add(width), 1, "sell"}}
	r, e := T900x186ComputeSignedFlow(x, width, start, end)
	if e != nil || len(r.Buckets) != 2 || r.EmptyBuckets != 0 || r.Buckets[0].Totals.BuyCount != 1 || r.Buckets[1].Totals.SellCount != 1 || r.Buckets[1].End.Sub(r.Buckets[1].Start) != 1 {
		t.Fatalf("%+v %v", r, e)
	}
}
