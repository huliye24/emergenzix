package strategy

import (
	"math"
	"reflect"
	"testing"
	"time"
)

func KILFE02Fixture() (KILFE02Plan, []KILFE02Observation) {
	t := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	id := KILFE02Identity{"SYNTHETIC_OFFLINE", "v1", "fixture", "BTC", "factor", "PRICE"}
	p := KILFE02Plan{id, t.Add(-time.Hour), t, t.Add(3 * time.Hour), time.Hour, 6}
	rows := []KILFE02Observation{}
	for i, v := range []float64{1, 2, 3, 4, 5, 6} {
		at := t.Add(time.Duration(i) * time.Hour)
		rows = append(rows, KILFE02Observation{id, at, at, true, v})
	}
	return p, rows
}
func TestKILFE02TrailingReference(t *testing.T) {
	p, x := KILFE02Fixture()
	before := append([]KILFE02Observation(nil), x...)
	lag, e := KILFE02Lag(p, x, 2)
	if e != nil || !lag.Known || lag.Value != 2 {
		t.Fatal(lag, e)
	}
	m, e := KILFE02Mean(p, x, 3)
	if e != nil || m.Value != 3 || m.Observed != 3 {
		t.Fatal(m, e)
	}
	sd, e := KILFE02Std(p, x, 3, 0)
	if e != nil || math.Abs(sd.Value-math.Sqrt(2./3)) > 1e-15 {
		t.Fatal(sd, e)
	}
	sd, e = KILFE02Std(p, x, 3, 1)
	if e != nil || sd.Value != 1 {
		t.Fatal(sd, e)
	}
	if !reflect.DeepEqual(before, x) {
		t.Fatal("mutated")
	}
	for k := 1; k <= 64; k++ {
		for i := range x {
			x[i].Value = float64(k * i)
		}
		r, e := KILFE02Mean(p, x, 4)
		if e != nil || r.Value != float64(3*k)/2 {
			t.Fatal(r, e)
		}
	}
}
func TestKILFE02MissingLateAndFutureSuffix(t *testing.T) {
	p, x := KILFE02Fixture()
	original, e := KILFE02Mean(p, x[:4], 3)
	if e != nil {
		t.Fatal(e)
	}
	x[4].Value = math.NaN()
	x[5].Value = math.Inf(1)
	after, e := KILFE02Mean(p, x, 3)
	if e != nil || !reflect.DeepEqual(original, after) {
		t.Fatal(original, after, e)
	}
	x[3].AvailableAt = p.Cutoff.Add(time.Second)
	r, e := KILFE02Lag(p, x, 0)
	if e != nil || r.Known || r.Late != 1 || r.Missing != 0 {
		t.Fatal(r, e)
	}
	r, e = KILFE02Mean(p, []KILFE02Observation{x[0], x[2], x[3]}, 3)
	if e != nil || r.Known || r.Observed != 1 || r.Missing != 1 || r.Late != 1 {
		t.Fatal(r, e)
	}
	r, e = KILFE02Mean(p, x, 5)
	if e != nil || r.Known || r.Warmup != 1 {
		t.Fatal(r, e)
	}
	r, e = KILFE02Std(p, x, 1, 1)
	if e != nil || r.Known {
		t.Fatal(r, e)
	}
}
func TestKILFE02TypedRatioAndSafeDivide(t *testing.T) {
	p, x := KILFE02Fixture()
	q, y := KILFE02Fixture()
	q.Identity.FeatureID = "den"
	for i := range y {
		y[i].Identity = q.Identity
		y[i].Value = 2
	}
	r, e := KILFE02Ratio(p, q, x, y)
	if e != nil || !r.Known || r.Unit != "DIMENSIONLESS" || r.Value != 2 {
		t.Fatal(r, e)
	}
	y[3].Value = 0
	r, e = KILFE02Ratio(p, q, x, y)
	if e != nil || r.Known || r.Observed != 2 {
		t.Fatal(r, e)
	}
	r, e = KILFE02SafeDivide(KILFE02Scalar{"PRICE", true, 0}, KILFE02Scalar{"DIMENSIONLESS", true, 2})
	if e != nil || !r.Known || r.Value != 0 || r.Unit != "PRICE" {
		t.Fatal(r, e)
	}
	for _, c := range [][2]KILFE02Scalar{{{"PRICE", true, 1}, {"VOLUME", true, 1}}, {{"PRICE", true, math.Inf(1)}, {"PRICE", true, 2}}, {{"PRICE", true, math.MaxFloat64}, {"DIMENSIONLESS", true, math.SmallestNonzeroFloat64}}} {
		if r, e := KILFE02SafeDivide(c[0], c[1]); e == nil || r.Known {
			t.Fatal(r, e)
		}
	}
}
func TestKILFE02RejectInvalidAndExtreme(t *testing.T) {
	for _, f := range []func(*KILFE02Plan, []KILFE02Observation){
		func(p *KILFE02Plan, x []KILFE02Observation) { x[1] = x[0] },
		func(p *KILFE02Plan, x []KILFE02Observation) { x[0].Value = math.NaN() },
		func(p *KILFE02Plan, x []KILFE02Observation) { x[1].Identity.Unit = "VOLUME" },
		func(p *KILFE02Plan, x []KILFE02Observation) { x[0].AvailableAt = x[0].EventAt.Add(-time.Second) },
		func(p *KILFE02Plan, x []KILFE02Observation) { p.ExpectedSlots = KILFE02MaxSamples + 1 },
		func(p *KILFE02Plan, x []KILFE02Observation) { x[0], x[1] = x[1], x[0] },
	} {
		p, x := KILFE02Fixture()
		f(&p, x)
		if r, e := KILFE02Mean(p, x, 3); e == nil || r.Known {
			t.Fatal(r, e)
		}
	}
	p, x := KILFE02Fixture()
	for i := range x {
		x[i].Value = math.MaxFloat64
	}
	m, e := KILFE02Mean(p, x, 4)
	if e != nil || m.Value != math.MaxFloat64 {
		t.Fatal(m, e)
	}
	sd, e := KILFE02Std(p, x, 4, 1)
	if e != nil || sd.Value != 0 || !sd.Known {
		t.Fatal(sd, e)
	}
	x[0].Value = -math.MaxFloat64
	x[2].Value = -math.MaxFloat64
	if r, e := KILFE02Std(p, x, 4, 1); e == nil || r.Known {
		t.Fatal(r, e)
	}
	if r, e := KILFE02Mean(p, x, KILFE02MaxLookback+1); e == nil || r.Known {
		t.Fatal(r, e)
	}
}

func TestKILFE02PrivateRangeAndPublicBounds(t *testing.T) {
	p, x := KILFE02Fixture()
	w, e := kilFE02Prepare(p, x)
	if e != nil {
		t.Fatal(e)
	}
	for _, z := range [][2]int{{-1, 1}, {0, -1}, {0, KILFE02MaxLookback + 1}, {KILFE02MaxLookback + 1, 1}} {
		r, v := kilFE02Range(p, w, z[0], z[1])
		if r.Status != "INVALID" || v != nil {
			t.Fatal(r, v)
		}
	}
	q := p
	q.Identity.FeatureID = "other"
	if r, v := kilFE02Range(q, w, 0, 1); r.Status != "INVALID" || v != nil {
		t.Fatal(r, v)
	}
	if r, e := KILFE02Lag(p, x, -1); e == nil || r.Status != "INVALID" {
		t.Fatal(r, e)
	}
	if r, e := KILFE02Mean(p, x, KILFE02MaxLookback+1); e == nil || r.Status != "INVALID" {
		t.Fatal(r, e)
	}
	if r, e := KILFE02SafeDivide(KILFE02Scalar{"PRICE", true, 2}, KILFE02Scalar{"PRICE", true, 1}); e != nil || !r.Known || r.Scope != "ARITHMETIC_ONLY_NO_TEMPORAL_EVIDENCE" || !r.EndEvent.IsZero() {
		t.Fatal(r, e)
	}
	if r, e := KILFE02Ratio(p, p, x, x); e != nil || !r.Known || r.Scope != "FROZEN_TEMPORAL_SLOTS" {
		t.Fatal(r, e)
	}
}
