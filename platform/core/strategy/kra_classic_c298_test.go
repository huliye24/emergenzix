package strategy

import (
	"math"
	"reflect"
	"testing"
)

func c298Fixture() (C298Config, []C298Interval, []C298Account) {
	c := C298Config{"frozen-v1", "SYNTHETIC", 100, 3, .95}
	w := []C298Interval{{1, 10}, {10, 20}, {20, 30}, {30, 40}}
	mk := func(v []float64) []C298Return {
		o := make([]C298Return, len(v))
		for i, x := range v {
			o[i] = C298Return{Known: true, Active: true, GrossBP: x, AvailableAt: w[i].End}
		}
		return o
	}
	return c, w, []C298Account{{"b", mk([]float64{-10, -20, 5, 15})}, {"a", mk([]float64{-10, -20, 5, 15})}, {"c", mk([]float64{10, 20, -5, -15})}}
}
func TestC298SynchronousLossAndDistinctIdentity(t *testing.T) {
	c, w, a := c298Fixture()
	before := append([]C298Account(nil), a...)
	r, e := C298SynchronousStress(c, w, a)
	if e != nil || r.IndependentSamplesClaimed || r.ExpectedIntervals != 4 || r.CompleteIntervals != 4 || r.AggregateNetBP != -10 || r.AggregateLeftTailBP != -20 || r.AggregateMaxDrawdownBP != 30 || r.AnyAccountLossIntervals != 4 || r.AllAccountsLossIntervals != 0 || len(r.Pairs) != 3 {
		t.Fatal(r, e)
	}
	p := r.Pairs[0]
	if p.A != "a" || p.B != "b" || !p.HighCorrelation || !p.CorrelationKnown || math.Abs(p.Correlation-1) > 1e-12 || p.JointLosses != 2 {
		t.Fatal(p)
	}
	if !r.Pairs[1].CorrelationKnown || math.Abs(r.Pairs[1].Correlation+1) > 1e-12 || r.Pairs[1].HighCorrelation {
		t.Fatal(r.Pairs[1])
	}
	if !reflect.DeepEqual(before, a) {
		t.Fatal("account order mutated")
	}
	a[0], a[2] = a[2], a[0]
	q, e := C298SynchronousStress(c, w, a)
	if e != nil || !reflect.DeepEqual(r, q) {
		t.Fatal("input order changes report")
	}
}
func TestC298MissingFlatCostAndInsufficient(t *testing.T) {
	c, w, a := c298Fixture()
	a[2].Returns[0] = C298Return{}
	a[0].Returns[1].FeeBP = 2
	a[1].Returns[1].FeeBP = 2
	for i := range a {
		a[i].Returns[3] = C298Return{Known: true, AvailableAt: w[3].End}
	}
	r, e := C298SynchronousStress(c, w, a)
	if e != nil || r.UnknownIntervals != 1 || r.CompleteIntervals != 3 || r.FlatIntervals != 1 || r.AggregateNetBP != -19 || r.AggregateCostBP != 4 || r.Pairs[0].Valid != 4 || r.Pairs[0].JointLosses != 2 || r.Pairs[1].Valid != 3 || r.Pairs[1].Unknown != 1 {
		t.Fatal(r, e)
	}
	a[2].Returns[1] = C298Return{}
	r, e = C298SynchronousStress(c, w, a)
	if e != nil || r.Pairs[1].CorrelationKnown || r.Pairs[1].HighCorrelation || r.UnknownIntervals != 2 {
		t.Fatal(r, e)
	}
	for i := range a[0].Returns {
		a[0].Returns[i] = C298Return{Known: true, AvailableAt: w[i].End}
	}
	r, e = C298SynchronousStress(c, w, a)
	if e != nil || r.Pairs[0].CorrelationKnown {
		t.Fatal("constant falsely correlated", r, e)
	}
}
func TestC298IndependentReference(t *testing.T) {
	c, w, a := c298Fixture()
	a = a[:2]
	a[0].Returns[0].GrossBP = -5
	a[0].Returns[1].GrossBP = -9
	x, y := []float64{-5, -9, 5, 15}, []float64{-10, -20, 5, 15}
	var sx, sy float64
	for i := range x {
		sx += x[i]
		sy += y[i]
	}
	sx /= 4
	sy /= 4
	var cv, vx, vy float64
	for i := range x {
		dx, dy := x[i]-sx, y[i]-sy
		cv += dx * dy
		vx += dx * dx
		vy += dy * dy
	}
	want := cv / math.Sqrt(vx*vy)
	r, e := C298SynchronousStress(c, w, a)
	if e != nil || !r.Pairs[0].CorrelationKnown || math.Abs(r.Pairs[0].Correlation-want) > 1e-12 || r.AllAccountsLossIntervals != 2 || r.AggregateLeftTailBP != -29 {
		t.Fatal(r, e, want)
	}
}
func TestC298RejectUnsafeInput(t *testing.T) {
	for name, alter := range map[string]func(*C298Config, []C298Interval, []C298Account){
		"duplicate account": func(c *C298Config, w []C298Interval, a []C298Account) { a[0].ID = a[1].ID },
		"overlap":           func(c *C298Config, w []C298Interval, a []C298Account) { w[1].Start = 9 },
		"future":            func(c *C298Config, w []C298Interval, a []C298Account) { a[0].Returns[0].AvailableAt = c.Cutoff + 1 },
		"before close":      func(c *C298Config, w []C298Interval, a []C298Account) { a[0].Returns[0].AvailableAt = 9 },
		"nan":               func(c *C298Config, w []C298Interval, a []C298Account) { a[0].Returns[0].GrossBP = math.NaN() },
		"inf":               func(c *C298Config, w []C298Interval, a []C298Account) { a[0].Returns[0].FundingBP = math.Inf(1) },
		"negative cost":     func(c *C298Config, w []C298Interval, a []C298Account) { a[0].Returns[0].FeeBP = -1 },
		"hidden missing":    func(c *C298Config, w []C298Interval, a []C298Account) { a[0].Returns[0].Known = false },
		"out of bound":      func(c *C298Config, w []C298Interval, a []C298Account) { a[0].Returns[0].GrossBP = c298MaxBP + 1 },
		"threshold":         func(c *C298Config, w []C298Interval, a []C298Account) { c.HighCorrelationThreshold = math.NaN() },
		"sealed":            func(c *C298Config, w []C298Interval, a []C298Account) { c.Partition = "SEALED_TEST" },
		"sample count":      func(c *C298Config, w []C298Interval, a []C298Account) { c.MinPairSamples = 2 },
		"alignment":         func(c *C298Config, w []C298Interval, a []C298Account) { a[0].Returns = a[0].Returns[:3] }} {
		t.Run(name, func(t *testing.T) {
			c, w, a := c298Fixture()
			alter(&c, w, a)
			r, e := C298SynchronousStress(c, w, a)
			if e == nil || r.ExpectedIntervals != 0 {
				t.Fatal("invalid accepted", r, e)
			}
		})
	}
	c, _, a := c298Fixture()
	if _, e := C298SynchronousStress(c, make([]C298Interval, c298MaxRows+1), a); e == nil {
		t.Fatal("row budget")
	}
}

// Gross 1 minus 2^-54 then minus 1 is strictly negative in exact binary
// input arithmetic, although a left-associated Float64 subtraction rounds
// it to zero. Equal nonconstant sequences are mathematically +1 correlated.
func TestC298ExactNetAndCorrelationEndpoints(t *testing.T) {
	c, w, a := c298Fixture()
	c.HighCorrelationThreshold = 1
	for i := range a[0].Returns {
		a[0].Returns[i].GrossBP = float64(i + 1)
		a[1].Returns[i].GrossBP = float64(i + 1)
	}
	short := []C298Account{{ID: a[0].ID, Returns: a[0].Returns[:3]}, {ID: a[1].ID, Returns: a[1].Returns[:3]}}
	r, e := C298SynchronousStress(c, w[:3], short)
	if e != nil || !r.Pairs[0].HighCorrelation || r.Pairs[0].Correlation != 1 {
		t.Errorf("perfect correlation missed at exact threshold: %+v %v", r, e)
	}
	a = a[:2]
	for j := range a {
		a[j].Returns[0].GrossBP = 1
		a[j].Returns[0].FeeBP = math.Ldexp(1, -54)
		a[j].Returns[0].SlippageBP = 1
	}
	r, e = C298SynchronousStress(c, w, a)
	if e != nil || r.Pairs[0].JointLosses != 1 || r.AllAccountsLossIntervals != 1 || r.AggregateLeftTailBP != -math.Ldexp(1, -53) || r.AggregateMaxDrawdownBP != math.Ldexp(1, -53) {
		t.Errorf("negative cancellation misclassified: %+v %v", r, e)
	}
	// Near-perfect but not mathematically perfect: no false admission at 1.
	c, w, a = c298Fixture()
	c.HighCorrelationThreshold = 1
	a = a[:2]
	a[0].Returns[0].GrossBP = math.Nextafter(a[0].Returns[0].GrossBP, 0)
	r, e = C298SynchronousStress(c, w, a)
	if e != nil || !r.Pairs[0].CorrelationKnown || r.Pairs[0].HighCorrelation || r.Pairs[0].Correlation >= 1 {
		t.Errorf("near-perfect correlation falsely certified at 1: %+v %v", r, e)
	}
}
