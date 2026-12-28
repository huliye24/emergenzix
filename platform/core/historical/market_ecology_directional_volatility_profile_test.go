package historical

import (
	"math"
	"math/big"
	"reflect"
	"testing"
)

func me271Fixture() (ME271Plan, []ME271Observation) {
	id := ME271Identity{"SYNTHETIC_ENGINEERING", "D", "V", "S", "SYNTH-A", "VENUE", "SPOT", "STATE", "NATURAL_LOG_RETURN", "UTC_UNIX_MS"}
	p := ME271Plan{id, 1, 5, 6, 7, 20, 10, 60, 4, .5, .5}
	v := []ME271Observation{}
	for i, x := range []float64{.5, -.5, 0, 1} {
		e := int64(20 + i*10)
		v = append(v, ME271Observation{id, ME271PlanSHA(p), e, e, true, x})
	}
	return p, v
}
func TestME271CommonDenominatorAndTails(t *testing.T) {
	p, v := me271Fixture()
	before := append([]ME271Observation(nil), v...)
	r, e := ME271Audit(p, v)
	if e != nil || r.PositiveSemivariance != "5/16" || r.NegativeSemivariance != "1/16" || r.PositiveTailFrequency != "1/2" || r.NegativeTailFrequency != "1/4" || r.Positive != 2 || r.Negative != 1 || r.Zero != 1 || !r.FullProfileKnown || r.TradingPermitted || !reflect.DeepEqual(before, v) {
		t.Fatal(r, e)
	}
	for i := range v {
		v[i].LogReturn = 1
	}
	r, e = ME271Audit(p, v)
	if e != nil || r.PositiveSemivariance != "1" || r.NegativeSemivariance != "0" {
		t.Fatal(r, e)
	}
	for i := range v {
		v[i].LogReturn = -1
	}
	r, e = ME271Audit(p, v)
	if e != nil || r.NegativeSemivariance != "1" || r.PositiveSemivariance != "0" {
		t.Fatal(r, e)
	}
	for i := range v {
		v[i].LogReturn = 0
	}
	r, e = ME271Audit(p, v)
	if e != nil || r.Zero != 4 || r.PositiveSemivariance != "0" || r.NegativeSemivariance != "0" {
		t.Fatal(r, e)
	}
}
func TestME271TinyExactAndRare(t *testing.T) {
	p, v := me271Fixture()
	v[0].LogReturn = math.SmallestNonzeroFloat64
	r, e := ME271Audit(p, v[:1])
	if e != nil || r.FullProfileKnown || r.PositiveSemivariance == "0" || r.Missing != 3 {
		t.Fatal(r, e)
	}
	q := new(big.Rat).SetFloat64(v[0].LogReturn)
	q.Mul(q, q)
	if r.PositiveSemivariance != q.RatString() {
		t.Fatal("tiny exact lost")
	}
	r, e = ME271Audit(p, nil)
	if e != nil || r.MetricsKnown || r.PositiveTailFrequency != "" {
		t.Fatal(r, e)
	}
}
func TestME271AsOfAndInvalid(t *testing.T) {
	p, v := me271Fixture()
	p.Cutoff = 30
	a, e := ME271Audit(p, v[:2])
	future := ME271Observation{End: 40, Identity: ME271Identity{Scope: "bad"}, LogReturn: math.NaN()}
	b, e2 := ME271Audit(p, append(v[:2:2], future))
	if e != nil || e2 != nil || !reflect.DeepEqual(a, b) || a.NotDue != 2 {
		t.Fatal(a, b, e, e2)
	}
	p, v = me271Fixture()
	v[0].LogReturn = math.MaxFloat64
	if _, e := ME271Audit(p, v); e == nil {
		t.Fatal("overflow input accepted")
	}
	p, v = me271Fixture()
	v[0].LogReturn = math.NaN()
	if _, e := ME271Audit(p, v); e == nil {
		t.Fatal("NaN accepted")
	}
	p, v = me271Fixture()
	p.PositiveThreshold = .6
	if _, e := ME271Audit(p, v); e == nil {
		t.Fatal("posthoc threshold accepted")
	}
	p, v = me271Fixture()
	if _, e := ME271Audit(p, append(v, v[0])); e == nil {
		t.Fatal("duplicate")
	}
}

func TestME271NoReceiptSentinelOmission(t *testing.T) {
	p, v := me271Fixture()
	base, e := ME271Audit(p, v)
	if e != nil {
		t.Fatal(e)
	}
	missing := v[0]
	missing.Known = false
	missing.AvailableAt = 0
	missing.LogReturn = 0
	for _, rows := range [][]ME271Observation{append([]ME271Observation{missing}, v...), append(append([]ME271Observation(nil), v...), missing)} {
		got, e := ME271Audit(p, rows)
		if e != nil || !reflect.DeepEqual(got, base) {
			t.Errorf("zero sentinel alters receipt %v", e)
		}
	}
	q, e := ME271Audit(p, v[1:])
	got, e2 := ME271Audit(p, append([]ME271Observation{missing}, v[1:]...))
	if e != nil || e2 != nil || !reflect.DeepEqual(q, got) {
		t.Fatal(q, got, e, e2)
	}
	missing.LogReturn = 1
	if _, e := ME271Audit(p, []ME271Observation{missing}); e == nil {
		t.Fatal("payload in sentinel")
	}
}
