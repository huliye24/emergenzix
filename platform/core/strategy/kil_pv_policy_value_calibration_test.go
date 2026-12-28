package strategy

import (
	"crypto/sha256"
	"fmt"
	"math"
	"reflect"
	"testing"
)

func KILPV06digest(s string) string { return fmt.Sprintf("%x", sha256.Sum256([]byte(s))) }
func KILPV06fixture() (KILPV06Plan, []KILPV06Row) {
	a := []string{"A", "B", "MASK"}
	id := KILPV06Identity{"SYNTHETIC_DEVELOPMENT_ONLY", KILPV06digest("dataset"), KILPV06digest("cohort"), KILPV06digest("policy"), KILPV06digest("reward"), KILPV06digest("eval"), KILPV06ActionSchemaDigest(a)}
	p := KILPV06Plan{id, 1, 30, []string{"a", "b", "c"}, a, []float64{-1, 0, 1}, 2, 2, 2, 0}
	r := []KILPV06Row{}
	for _, s := range p.ExpectedIDs {
		x := KILPV06Row{Identity: id, PlanSHA: KILPV06PlanDigest(p), ID: s, StateSHA: KILPV06digest(s + "state"), PredictionSHA: KILPV06digest(s + "pred"), RewardReceiptSHA: KILPV06digest(s + "reward"), VisitReceiptSHA: KILPV06digest(s + "visit"), Status: "VALID", EventAt: 10, PredictionAvailableAt: 11, RewardAvailableAt: 12, VisitAvailableAt: 13, AvailableAt: 13, ValueKnown: true, RewardKnown: true, PriorKnown: true, TargetKnown: true, Prediction: .5, Reward: .5, Legal: []bool{true, true, false}, PriorMass: []uint64{1, 1, 0}, VisitMass: []uint64{1, 1, 0}}
		x.ReceiptSHA = KILPV06RowDigest(x)
		r = append(r, x)
	}
	return p, r
}
func TestKILPV06PerfectAndReference(t *testing.T) {
	p, r := KILPV06fixture()
	before := append([]KILPV06Row(nil), r...)
	q, e := KILPV06Calibrate(p, r)
	if e != nil || !q.ValueKnown || !q.PolicyKnown || q.MAE != 0 || q.RMSE != 0 || q.Bias != 0 || q.ConstantMAE != .5 || q.CrossEntropy != math.Log(2) || q.KL != 0 || q.UniformCrossEntropy != math.Log(2) || q.Bins[0].Defined || q.Bins[1].Count != 3 || q.Bins[1].PredictedMean != .5 || q.ActualVerified || !reflect.DeepEqual(before, r) {
		t.Fatal(q, e)
	}
	for j := range r {
		r[j].Prediction = .75
		r[j].PriorMass = []uint64{9, 1, 0}
		r[j].ReceiptSHA = KILPV06RowDigest(r[j])
	}
	q, e = KILPV06Calibrate(p, r)
	want := -(math.Log(.9) + math.Log(.1)) / 2
	if e != nil || q.MAE != .25 || q.RMSE != .25 || q.Bias != .25 || math.Abs(q.CrossEntropy-want) > 1e-14 || math.Abs(q.KL-(want-math.Log(2))) > 1e-14 || q.CrossEntropy <= q.UniformCrossEntropy {
		t.Fatal(q, e)
	}
	r[0], r[2] = r[2], r[0]
	z, e := KILPV06Calibrate(p, r)
	if e != nil || !reflect.DeepEqual(z, q) {
		t.Fatal(z, q, e)
	}
}
func TestKILPV06InfiniteIllegalAndMissing(t *testing.T) {
	p, r := KILPV06fixture()
	r[0].PriorMass = []uint64{0, 1, 0}
	r[0].ReceiptSHA = KILPV06RowDigest(r[0])
	r[1].PriorMass = []uint64{1, 1, 1}
	r[1].ReceiptSHA = KILPV06RowDigest(r[1])
	q, e := KILPV06Calibrate(p, r)
	if e != nil || !q.PolicyInfinite || q.PolicyKnown || q.IllegalActions != 1 || q.ZeroSupport != 1 || q.ValidPolicy != 2 || q.FinitePolicy != 1 || q.InfinitePolicy != 1 || q.MissingPolicy != 1 || q.UniformCrossEntropy != math.Log(2) {
		t.Fatal(q, e)
	}
	p, r = KILPV06fixture()
	r[0].Status = "FAILED"
	r[0].RewardKnown = false
	r[0].TargetKnown = false
	r[0].Reward = 0
	r[0].RewardReceiptSHA = ""
	r[0].VisitReceiptSHA = ""
	r[0].RewardAvailableAt = 0
	r[0].VisitAvailableAt = 0
	r[0].VisitMass = nil
	r[0].AvailableAt = 11
	r[0].ReceiptSHA = KILPV06RowDigest(r[0])
	q, e = KILPV06Calibrate(p, r[:2])
	if e != nil || q.Failed != 1 || q.Missing != 1 || q.ValidValue != 1 || q.ValueKnown || q.PolicyKnown || q.Bins[1].Defined {
		t.Fatal(q, e)
	}
	q, e = KILPV06Calibrate(p, nil)
	if e != nil || q.Missing != 3 || q.ValueKnown || q.PolicyKnown {
		t.Fatal(q, e)
	}
}
func TestKILPV06InvalidAndFuture(t *testing.T) {
	for _, f := range []func(*KILPV06Plan, []KILPV06Row){func(p *KILPV06Plan, r []KILPV06Row) { p.ExpectedIDs = nil }, func(p *KILPV06Plan, r []KILPV06Row) {
		r[0].Identity.RewardSHA = KILPV06digest("other")
		r[0].ReceiptSHA = KILPV06RowDigest(r[0])
	}, func(p *KILPV06Plan, r []KILPV06Row) {
		r[0].Prediction = math.NaN()
		r[0].ReceiptSHA = KILPV06RowDigest(r[0])
	}, func(p *KILPV06Plan, r []KILPV06Row) { r[0].Reward = 2; r[0].ReceiptSHA = KILPV06RowDigest(r[0]) }, func(p *KILPV06Plan, r []KILPV06Row) {
		r[0].PriorMass[0] = math.MaxUint64
		r[0].ReceiptSHA = KILPV06RowDigest(r[0])
	}, func(p *KILPV06Plan, r []KILPV06Row) {
		r[0].RewardReceiptSHA = r[1].RewardReceiptSHA
		r[0].ReceiptSHA = KILPV06RowDigest(r[0])
	}, func(p *KILPV06Plan, r []KILPV06Row) {
		r[0].StateSHA = r[1].StateSHA
		r[0].ReceiptSHA = KILPV06RowDigest(r[0])
	}} {
		p, r := KILPV06fixture()
		f(&p, r)
		if q, e := KILPV06Calibrate(p, r); e == nil || q.Status != "INVALID" {
			t.Fatal(q, e)
		}
	}
	p, r := KILPV06fixture()
	r[0].AvailableAt = 31
	r[0].Reward = math.NaN()
	q, e := KILPV06Calibrate(p, r)
	z, e2 := KILPV06Calibrate(p, r[1:])
	if e != nil || e2 != nil || !reflect.DeepEqual(q, z) {
		t.Fatal(q, z, e, e2)
	}
}
