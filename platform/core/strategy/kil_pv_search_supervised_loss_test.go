package strategy

import (
	"crypto/sha256"
	"fmt"
	"math"
	"reflect"
	"testing"
)

func KILPV04digest(s string) string { return fmt.Sprintf("%x", sha256.Sum256([]byte(s))) }
func KILPV04fixture() (KILPV04Plan, KILPV04Target, KILPV04Prediction) {
	a := []string{"A", "B", "MASKED"}
	id := KILPV04Identity{"SYNTHETIC_TRAIN_ONLY", KILPV04digest("data"), KILPV04digest("state"), KILPV04digest("visit"), KILPV04digest("reward"), KILPV04ActionSchemaDigest(a)}
	p := KILPV04Plan{id, 1, 20, a, []bool{true, true, false}, "VISIT_POLICY", "MSE", "PER_EXAMPLE_SUM", 2, 0}
	d := KILPV04PlanDigest(p)
	y := KILPV04Target{Identity: id, PlanSHA: d, StateReceiptSHA: KILPV04digest("sr"), VisitReceiptSHA: KILPV04digest("vr"), RewardReceiptSHA: KILPV04digest("rr"), StateAvailableAt: 3, VisitAvailableAt: 5, RewardAvailableAt: 6, VisitKnown: true, RewardKnown: true, Visits: []uint64{7, 3, 0}, Pi: []float64{.7, .3, 0}, Z: .25}
	y.TargetSHA = KILPV04TargetDigest(y)
	x := KILPV04Prediction{id, d, append([]string(nil), a...), []float64{0, 0, 1e9}, .5}
	return p, y, x
}
func TestKILPV04HandAndExtreme(t *testing.T) {
	p, y, x := KILPV04fixture()
	q, e := KILPV04SupervisedLoss(p, y, x)
	if e != nil || !q.PolicyKnown || !q.ValueKnown || math.Abs(q.PolicyLoss-math.Log(2)) > 1e-14 || q.ValueLoss != .125 || q.GradValue != 1 || math.Abs(q.GradLogits[0]+.2) > 1e-14 || math.Abs(q.GradLogits[1]-.2) > 1e-14 || q.GradLogits[2] != 0 {
		t.Fatal(q, e)
	}
	x.Logits = []float64{1e9, 0, math.MaxFloat64}
	q, e = KILPV04SupervisedLoss(p, y, x)
	if e != nil || q.PolicyLoss != 3e8 || math.Abs(q.GradLogits[0]-.3) > 1e-14 || q.GradLogits[1] != -.3 || q.GradLogits[2] != 0 {
		t.Fatal(q, e)
	}
	x.Logits = []float64{1e100, 1e100, -1e100}
	q, e = KILPV04SupervisedLoss(p, y, x)
	if e != nil || math.Abs(q.PolicyLoss-math.Log(2)) > 1e-14 {
		t.Fatal(q, e)
	}
}
func TestKILPV04FiniteDifferenceAndImmutability(t *testing.T) {
	p, y, x := KILPV04fixture()
	p.ValueLoss = "HUBER"
	p.HuberDelta = .1
	x.PlanSHA = KILPV04PlanDigest(p)
	y.PlanSHA = x.PlanSHA
	y.TargetSHA = KILPV04TargetDigest(y)
	x.Logits = []float64{.4, -.2, 10}
	before := append([]float64(nil), x.Logits...)
	q, e := KILPV04SupervisedLoss(p, y, x)
	if e != nil || !reflect.DeepEqual(before, x.Logits) {
		t.Fatal(q, e)
	}
	h := 1e-6
	for j := range x.Logits {
		a, b := x, x
		a.Logits = append([]float64(nil), x.Logits...)
		b.Logits = append([]float64(nil), x.Logits...)
		a.Logits[j] += h
		b.Logits[j] -= h
		u, e1 := KILPV04SupervisedLoss(p, y, a)
		v, e2 := KILPV04SupervisedLoss(p, y, b)
		if e1 != nil || e2 != nil || math.Abs((u.TotalLoss-v.TotalLoss)/(2*h)-q.GradLogits[j]) > 1e-8 {
			t.Fatal(j, u, v, q)
		}
	}
	a, b := x, x
	a.Value += h
	b.Value -= h
	u, _ := KILPV04SupervisedLoss(p, y, a)
	v, _ := KILPV04SupervisedLoss(p, y, b)
	if math.Abs((u.TotalLoss-v.TotalLoss)/(2*h)-q.GradValue) > 1e-8 {
		t.Fatal(u, v, q)
	}
}
func TestKILPV04TerminalUnknownAndInvalid(t *testing.T) {
	p, y, x := KILPV04fixture()
	p.PolicyMode = "TERMINAL_VALUE_ONLY"
	p.Legal = []bool{false, false, false}
	x.PlanSHA = KILPV04PlanDigest(p)
	y.PlanSHA = x.PlanSHA
	y.VisitKnown = false
	y.VisitReceiptSHA = ""
	y.VisitAvailableAt = 0
	y.Visits = nil
	y.Pi = nil
	y.TargetSHA = KILPV04TargetDigest(y)
	q, e := KILPV04SupervisedLoss(p, y, x)
	if e != nil || q.PolicyKnown || !q.ValueKnown || q.PolicyLoss != 0 || !reflect.DeepEqual(q.GradLogits, []float64{0, 0, 0}) {
		t.Fatal(q, e)
	}
	y.RewardKnown = false
	y.RewardReceiptSHA = ""
	y.RewardAvailableAt = 0
	y.Z = 0
	y.TargetSHA = KILPV04TargetDigest(y)
	q, e = KILPV04SupervisedLoss(p, y, x)
	if e != nil || q.ValueKnown || len(q.GradLogits) != 0 || q.Status != "UNKNOWN_TARGET" {
		t.Fatal(q, e)
	}
	for _, f := range []func(*KILPV04Plan, *KILPV04Target, *KILPV04Prediction){func(p *KILPV04Plan, y *KILPV04Target, x *KILPV04Prediction) {
		y.Pi[0] = .8
		y.TargetSHA = KILPV04TargetDigest(*y)
	}, func(p *KILPV04Plan, y *KILPV04Target, x *KILPV04Prediction) {
		y.Visits = []uint64{0, 0, 0}
		y.Pi = []float64{0, 0, 0}
		y.TargetSHA = KILPV04TargetDigest(*y)
	}, func(p *KILPV04Plan, y *KILPV04Target, x *KILPV04Prediction) { p.Legal = []bool{false, false, false} }, func(p *KILPV04Plan, y *KILPV04Target, x *KILPV04Prediction) { x.Value = 2 }, func(p *KILPV04Plan, y *KILPV04Target, x *KILPV04Prediction) { y.RewardReceiptSHA = "" }, func(p *KILPV04Plan, y *KILPV04Target, x *KILPV04Prediction) { x.Logits = nil }, func(p *KILPV04Plan, y *KILPV04Target, x *KILPV04Prediction) { x.Logits[0] = math.NaN() }, func(p *KILPV04Plan, y *KILPV04Target, x *KILPV04Prediction) { x.ActionOrder[0] = "B" }, func(p *KILPV04Plan, y *KILPV04Target, x *KILPV04Prediction) {
		y.Z = -2
		y.TargetSHA = KILPV04TargetDigest(*y)
	}} {
		p, y, x = KILPV04fixture()
		f(&p, &y, &x)
		if q, e = KILPV04SupervisedLoss(p, y, x); e == nil || q.Status != "INVALID" || len(q.GradLogits) != 0 {
			t.Fatal(q, e)
		}
	}
}
func TestKILPV04OneLegal(t *testing.T) {
	p, y, x := KILPV04fixture()
	p.Legal = []bool{true, false, false}
	x.PlanSHA = KILPV04PlanDigest(p)
	y.PlanSHA = x.PlanSHA
	y.Visits = []uint64{1, 0, 0}
	y.Pi = []float64{1, 0, 0}
	y.TargetSHA = KILPV04TargetDigest(y)
	q, e := KILPV04SupervisedLoss(p, y, x)
	if e != nil || q.PolicyLoss != 0 || !reflect.DeepEqual(q.GradLogits, []float64{0, 0, 0}) {
		t.Fatal(q, e)
	}
}
func TestKILPV04ReviewerSaturatedMaximum(t *testing.T) {
	p, y, x := KILPV04fixture()
	y.Visits = []uint64{1, 0, 0}
	y.Pi = []float64{1, 0, 0}
	y.TargetSHA = KILPV04TargetDigest(y)
	x.Logits = []float64{40, 0, 1000}
	q, e := KILPV04SupervisedLoss(p, y, x)
	want := math.Log1p(math.Exp(-40))
	if e != nil || q.PolicyLoss <= 0 || math.Abs(q.PolicyLoss-want) > want*1e-14 || math.Abs(q.GradLogits[0]+math.Exp(-40)) > want*1e-14 || math.Abs(q.GradLogits[1]-math.Exp(-40)) > want*1e-14 || q.GradLogits[2] != 0 {
		t.Fatal(q, e, want)
	}
}
func TestKILPV04ReviewerSaturatedTailOrderAndComplement(t *testing.T) {
	p, y, x := KILPV04fixture()
	y.Visits = []uint64{0, 1, 0}
	y.Pi = []float64{0, 1, 0}
	y.TargetSHA = KILPV04TargetDigest(y)
	x.Logits = []float64{-40, 0, math.MaxFloat64}
	q, e := KILPV04SupervisedLoss(p, y, x)
	want := math.Exp(-40)
	if e != nil || math.Abs(q.GradLogits[0]-want) > want*1e-14 || math.Abs(q.GradLogits[1]+want) > want*1e-14 || q.GradLogits[2] != 0 {
		t.Fatal(q, e)
	}
	y.Visits = []uint64{1, 999999999999, 0}
	y.Pi = []float64{1e-12, .999999999999, 0}
	y.TargetSHA = KILPV04TargetDigest(y)
	q, e = KILPV04SupervisedLoss(p, y, x)
	if e != nil || math.Abs(q.GradLogits[1]-(1e-12-want)) > 1e-26 {
		t.Fatal(q, e)
	}
}
func TestKILPV04ReviewerAggregateSubnormalAndWeightedSquare(t *testing.T) {
	p, y, x := KILPV04fixture()
	n := KILPV04MaxActions
	p.Actions = make([]string, n)
	p.Legal = make([]bool, n)
	x.Logits = make([]float64, n)
	y.Visits = make([]uint64, n)
	y.Pi = make([]float64, n)
	for j := 0; j < n; j++ {
		p.Actions[j] = fmt.Sprint("action-", j)
		p.Legal[j] = true
		x.Logits[j] = -746
	}
	x.Logits[0] = 0
	y.Visits[0] = 1
	y.Pi[0] = 1
	p.Identity.ActionSchemaSHA = KILPV04ActionSchemaDigest(p.Actions)
	y.Identity = p.Identity
	x.Identity = p.Identity
	x.ActionOrder = append([]string(nil), p.Actions...)
	x.PlanSHA = KILPV04PlanDigest(p)
	y.PlanSHA = x.PlanSHA
	y.TargetSHA = KILPV04TargetDigest(y)
	q, e := KILPV04SupervisedLoss(p, y, x)
	want := math.Exp(math.Log(float64(n-1)) - 746)
	if e != nil || q.PolicyLoss <= 0 || math.Abs(q.PolicyLoss-want) > 2*math.SmallestNonzeroFloat64 || math.Abs(q.GradLogits[0]+want) > 2*math.SmallestNonzeroFloat64 {
		t.Error("aggregate positive subnormal lost", q.PolicyLoss, q.GradLogits[0], want, e)
	}
	p, y, x = KILPV04fixture()
	p.ValueCoefficient = 1e6
	x.PlanSHA = KILPV04PlanDigest(p)
	y.PlanSHA = x.PlanSHA
	x.Value = 1e-163
	y.Z = 0
	y.TargetSHA = KILPV04TargetDigest(y)
	q, e = KILPV04SupervisedLoss(p, y, x)
	want = (x.Value * 1e3) * (x.Value * 1e3)
	if e != nil || q.ValueLoss <= 0 || math.Abs(q.ValueLoss-want) > 2*math.SmallestNonzeroFloat64 {
		t.Error("weighted positive subnormal lost", q.ValueLoss, want, e)
	}
}
func TestKILPV04ReviewerWeightedDisplayAndFailClosed(t *testing.T) {
	p, y, x := KILPV04fixture()
	p.ValueCoefficient = 1e6
	x.PlanSHA = KILPV04PlanDigest(p)
	y.PlanSHA = x.PlanSHA
	x.Value = 1e-163
	y.Z = 0
	y.TargetSHA = KILPV04TargetDigest(y)
	q, e := KILPV04SupervisedLoss(p, y, x)
	if e != nil || !q.RawValueDisplayUnderflow || q.RawValueLoss != 0 || q.ValueLoss <= 0 {
		t.Fatal(q, e)
	}
	p.ValueCoefficient = 1
	x.PlanSHA = KILPV04PlanDigest(p)
	y.PlanSHA = x.PlanSHA
	y.TargetSHA = KILPV04TargetDigest(y)
	q, e = KILPV04SupervisedLoss(p, y, x)
	if e == nil || q.Status != "INVALID" || len(q.GradLogits) != 0 {
		t.Fatal("unrepresentable weighted loss reported as success", q, e)
	}
}
