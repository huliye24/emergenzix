package strategy

import (
	"crypto/sha256"
	"fmt"
	"math"
	"reflect"
	"testing"
)

func KILDIV01digest(s string) string { return fmt.Sprintf("%x", sha256.Sum256([]byte(s))) }
func KILDIV01fixture(pol int, ic float64) (KILDIV01Plan, KILDIV01TrainEvidence) {
	id := KILDIV01Identity{"SYNTHETIC_OFFLINE", "d", "c", KILDIV01digest("expression"), KILDIV01digest(fmt.Sprint("signed", pol)), "v1", pol}
	p := KILDIV01Plan{id, 1, 10, 12, 13, .01, 10, 4, "TRAIN_IC_SIGN_STRICT_ABS_THRESHOLD"}
	e := KILDIV01TrainEvidence{id, "TRAIN", KILDIV01digest("fit"), KILDIV01digest("support"), KILDIV01digest("proof"), 1, 10, 11, 10, 8, true, ic}
	return p, e
}
func TestKILDIV01NegationCombination(t *testing.T) {
	p, e := KILDIV01fixture(1, .3)
	a, err := KILDIV01Freeze(p, e)
	if err != nil || a.KILDIV01Sign() != 1 {
		t.Fatal(a, err)
	}
	pp, ee := KILDIV01fixture(-1, -.3)
	b, err := KILDIV01Freeze(pp, ee)
	if err != nil || b.KILDIV01Sign() != -1 {
		t.Fatal(b, err)
	}
	x := []KILDIV01DevValue{{p.Identity, a.KILDIV01Digest(), "DEVELOPMENT", 14, 15, true, 3, -.4, 2}}
	y := []KILDIV01DevValue{{pp.Identity, b.KILDIV01Digest(), "DEVELOPMENT", 14, 15, true, -3, .4, -2}}
	before := append([]KILDIV01DevValue(nil), x...)
	q, err := KILDIV01Apply([]KILDIV01Receipt{a}, x, 16)
	r, er := KILDIV01Apply([]KILDIV01Receipt{b}, y, 16)
	if err != nil || er != nil || !q.CombinationKnown || !r.CombinationKnown || q.Combination != 6 || r.Combination != 6 || q.Terms[0].OrientedValue != r.Terms[0].OrientedValue || q.Terms[0].OrientedWeight != r.Terms[0].OrientedWeight || q.Terms[0].OrientedDevScore != r.Terms[0].OrientedDevScore || !reflect.DeepEqual(x, before) {
		t.Fatal(q, r, err, er)
	}
	if r, e := KILDIV01Apply([]KILDIV01Receipt{a, b}, append(x, y...), 16); e == nil {
		t.Fatal("duplicate expression class admitted", r)
	}
}
func TestKILDIV01UnknownThresholdAndMissing(t *testing.T) {
	for _, ic := range []float64{0, .01, -.01, .001} {
		p, e := KILDIV01fixture(1, ic)
		r, err := KILDIV01Freeze(p, e)
		if err != nil || r.KILDIV01Sign() != 0 || r.KILDIV01Status() != "UNKNOWN" {
			t.Fatal(r, err)
		}
		q, err := KILDIV01Apply([]KILDIV01Receipt{r}, []KILDIV01DevValue{{p.Identity, r.KILDIV01Digest(), "DEVELOPMENT", 14, 15, true, 1, 1, 1}}, 16)
		if err != nil || q.CombinationKnown || len(q.Terms) != 0 {
			t.Fatal(q, err)
		}
	}
	p, e := KILDIV01fixture(1, .2)
	r, _ := KILDIV01Freeze(p, e)
	q, err := KILDIV01Apply([]KILDIV01Receipt{r}, nil, 16)
	if err != nil || q.CombinationKnown || q.Expected != 1 || q.Observed != 0 {
		t.Fatal(q, err)
	}
	e.Valid = 1
	r, err = KILDIV01Freeze(p, e)
	if err != nil || r.sign != 0 {
		t.Fatal(r, err)
	}
}
func TestKILDIV01InvalidEvidence(t *testing.T) {
	p, e := KILDIV01fixture(1, .2)
	for _, f := range []func(*KILDIV01TrainEvidence){func(e *KILDIV01TrainEvidence) { e.Partition = "OOS" }, func(e *KILDIV01TrainEvidence) { e.AvailableAt = 13 }, func(e *KILDIV01TrainEvidence) { e.Valid = 11 }, func(e *KILDIV01TrainEvidence) { e.IC = math.NaN() }, func(e *KILDIV01TrainEvidence) { e.ProofSHA = e.TrainFitSHA }, func(e *KILDIV01TrainEvidence) { e.Identity.OrientationVersion = "stale" }} {
		v := e
		f(&v)
		if q, err := KILDIV01Freeze(p, v); err == nil {
			t.Fatal(q)
		}
	}
	r, _ := KILDIV01Freeze(p, e)
	x := KILDIV01DevValue{p.Identity, r.KILDIV01Digest(), "DEVELOPMENT", 14, 15, true, 1, 1, 1}
	for _, f := range []func(*KILDIV01DevValue){func(v *KILDIV01DevValue) { v.Partition = "OOS" }, func(v *KILDIV01DevValue) { v.ReceiptSHA = KILDIV01digest("old") }, func(v *KILDIV01DevValue) { v.AvailableAt = 17 }, func(v *KILDIV01DevValue) { v.RawWeight = math.Inf(1) }, func(v *KILDIV01DevValue) { v.RawWeight = math.MaxFloat64; v.RawValue = 2 }, func(v *KILDIV01DevValue) { v.Identity.OrientationVersion = "stale" }} {
		v := x
		f(&v)
		if q, e := KILDIV01Apply([]KILDIV01Receipt{r}, []KILDIV01DevValue{v}, 16); e == nil || q.CombinationKnown {
			t.Fatal(q)
		}
	}
}
