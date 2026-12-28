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
	p := KILDIV01Plan{Identity: id, TrainStart: 2, TrainEnd: 10, TrainCutoff: 12, FrozenAt: 13, PreregisteredAt: 1, Threshold: .01, ExpectedSupport: 10, MinSupport: 4, SignRule: "TRAIN_IC_SIGN_STRICT_ABS_THRESHOLD"}
	e := KILDIV01TrainEvidence{Identity: id, Partition: "TRAIN", TrainFitSHA: KILDIV01digest("fit"), SupportSHA: KILDIV01digest("support"), ProofSHA: KILDIV01digest("proof"), TrainStart: 2, TrainEnd: 10, AvailableAt: 11, Planned: 10, Valid: 8, ICKnown: true, IC: ic, PlanSHA: KILDIV01PlanDigest(p), PlanReceiptSource: "synthetic-registry", PlanReceiptID: fmt.Sprint("plan-receipt", pol), PlanAvailableAt: 1}
	e.PlanReceiptSHA = KILDIV01PlanReceiptDigest(e.PlanSHA, e.PlanReceiptSource, e.PlanReceiptID, e.PlanAvailableAt)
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
func TestKILDIV01ReviewerPosthocThreshold(t *testing.T) {
	p, e := KILDIV01fixture(1, .3)
	r, err := KILDIV01Freeze(p, e)
	if err != nil || r.KILDIV01Sign() != 1 {
		t.Fatal(r, err)
	}
	p.Threshold = .4
	if q, err := KILDIV01Freeze(p, e); err == nil {
		t.Fatal("same evidence replay under changed threshold", q)
	}
}
func TestKILDIV01ReviewerPreregistrationBinding(t *testing.T) {
	p, e := KILDIV01fixture(1, .3)
	r, err := KILDIV01Freeze(p, e)
	if err != nil || r.KILDIV01PlanSHA() != e.PlanSHA || r.KILDIV01Sign() != 1 {
		t.Fatal(r, err)
	}
	for _, f := range []func(*KILDIV01Plan){func(p *KILDIV01Plan) { p.MinSupport = 8 }, func(p *KILDIV01Plan) { p.ExpectedSupport = 11 }, func(p *KILDIV01Plan) { p.TrainCutoff = 13 }, func(p *KILDIV01Plan) { p.PreregisteredAt = 2 }} {
		v := p
		f(&v)
		if q, err := KILDIV01Freeze(v, e); err == nil {
			t.Fatal("changed plan admitted", q)
		}
	}
	for _, f := range []func(*KILDIV01TrainEvidence){func(e *KILDIV01TrainEvidence) { e.PlanAvailableAt = 2 }, func(e *KILDIV01TrainEvidence) { e.PlanAvailableAt = 0 }, func(e *KILDIV01TrainEvidence) { e.PlanReceiptSHA = e.ProofSHA }, func(e *KILDIV01TrainEvidence) { e.PlanSHA = KILDIV01digest("changed") }} {
		v := e
		f(&v)
		if q, err := KILDIV01Freeze(p, v); err == nil {
			t.Fatal("invalid preregistration evidence", q)
		}
	}
}
func TestKILDIV01ReviewerReceiptRebinding(t *testing.T) {
	p, e := KILDIV01fixture(1, .3)
	r, err := KILDIV01Freeze(p, e)
	if err != nil || r.KILDIV01Sign() != 1 {
		t.Fatal(r, err)
	}
	p.Threshold = .4
	e.PlanSHA = KILDIV01PlanDigest(p)
	if q, err := KILDIV01Freeze(p, e); err == nil {
		t.Fatal("same prior receipt rebinding to changed plan", q)
	}
}
func TestKILDIV01ReviewerCanonicalReceipt(t *testing.T) {
	p, e := KILDIV01fixture(1, .3)
	if r, err := KILDIV01Freeze(p, e); err != nil || r.KILDIV01Sign() != 1 {
		t.Fatal(r, err)
	}
	for _, f := range []func(*KILDIV01TrainEvidence){func(e *KILDIV01TrainEvidence) { e.PlanReceiptSource = "other" }, func(e *KILDIV01TrainEvidence) { e.PlanReceiptID = "other" }, func(e *KILDIV01TrainEvidence) { e.PlanReceiptSHA = KILDIV01digest("arbitrary") }} {
		v := e
		f(&v)
		if q, err := KILDIV01Freeze(p, v); err == nil {
			t.Fatal(q)
		}
	}
	if KILDIV01PlanReceiptDigest(e.PlanSHA, "", "id", 1) != "" {
		t.Fatal("unbound receipt source")
	}
}
