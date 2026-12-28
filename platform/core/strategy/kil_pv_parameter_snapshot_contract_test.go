package strategy

import (
	"crypto/sha256"
	"fmt"
	"math"
	"reflect"
	"testing"
)

func KILPV07digest(s string) string { return fmt.Sprintf("%x", sha256.Sum256([]byte(s))) }
func KILPV07fixture() (KILPV07Meta, []KILPV07TensorSpec, []KILPV07Tensor) {
	m := KILPV07Meta{Scope: "SYNTHETIC_OFFLINE", ArchitectureSHA: KILPV07digest("arch"), SchemaSHA: KILPV07digest("schema"), ActionVocabSHA: KILPV07digest("vocab"), OptimizerKind: "ADAM_MOMENTS_V1", DatasetSHA: KILPV07digest("dataset"), ExperienceSHA: KILPV07digest("experience"), RewardSHA: KILPV07digest("reward"), PoolSHA: KILPV07digest("pool"), Stage: "BASELINE", Generation: 1, Seed: math.MaxUint64}
	s := []KILPV07TensorSpec{{"a", []int{2}}, {"b", []int{1, 1}}}
	v := []KILPV07Tensor{{"a", []int{2}, []float64{0, 1}, []float64{0, 0}, []float64{0, 0}}, {"b", []int{1, 1}, []float64{2}, []float64{0}, []float64{0}}}
	m.ContractSHA = KILPV07ContractDigest(m, s)
	return m, s, v
}
func TestKILPV07DigestAndCopy(t *testing.T) {
	m, s, v := KILPV07fixture()
	a, e := KILPV07NewSnapshot(m, s, v)
	b, e2 := KILPV07NewSnapshot(m, s, v)
	if e != nil || e2 != nil || a.KILPV07Digest() != b.KILPV07Digest() {
		t.Fatal(a, b, e, e2)
	}
	old := a.KILPV07Digest()
	v[0].Values[0] = math.Copysign(0, -1)
	b, e = KILPV07NewSnapshot(m, s, v)
	if e != nil || b.KILPV07Digest() == old {
		t.Fatal("signed zero bytes not preserved", b, e)
	}
	v[0].Values[0] = 1
	m.Seed = 1
	b, e = KILPV07NewSnapshot(m, s, v)
	if e != nil || b.KILPV07Digest() == old {
		t.Fatal(b, e)
	}
	s[0].Shape[0] = 99
	v[0].Shape[0] = 99
	spec, data := a.KILPV07Data()
	if a.KILPV07Digest() != old || spec[0].Shape[0] != 2 || data[0].Values[0] != 0 {
		t.Fatal(a, spec, data)
	}
	data[0].Values[0] = 999
	_, again := a.KILPV07Data()
	if again[0].Values[0] != 0 {
		t.Fatal("getter alias")
	}
}
func TestKILPV07InvalidShapeAndMoment(t *testing.T) {
	for _, f := range []func(*KILPV07Meta, []KILPV07TensorSpec, []KILPV07Tensor){func(m *KILPV07Meta, s []KILPV07TensorSpec, v []KILPV07Tensor) { v[0].Values = nil }, func(m *KILPV07Meta, s []KILPV07TensorSpec, v []KILPV07Tensor) { v[0].Values[0] = math.NaN() }, func(m *KILPV07Meta, s []KILPV07TensorSpec, v []KILPV07Tensor) { v[0].SecondMoment[0] = -1 }, func(m *KILPV07Meta, s []KILPV07TensorSpec, v []KILPV07Tensor) { v[0].FirstMoment[0] = 1 }, func(m *KILPV07Meta, s []KILPV07TensorSpec, v []KILPV07Tensor) { s[0].Shape = []int{math.MaxInt, 2} }, func(m *KILPV07Meta, s []KILPV07TensorSpec, v []KILPV07Tensor) { m.Generation = math.MaxUint64 }, func(m *KILPV07Meta, s []KILPV07TensorSpec, v []KILPV07Tensor) {
		m.ActionVocabSHA = KILPV07digest("other")
	}} {
		m, s, v := KILPV07fixture()
		f(&m, s, v)
		if a, e := KILPV07NewSnapshot(m, s, v); e == nil || a != nil {
			t.Fatal(a, e)
		}
	}
}
func KILPV07proposal(t *testing.T) (*KILPV07Snapshot, *KILPV07Snapshot, KILPV07PromotionPlan, KILPV07TrainingReceipt, KILPV07DevReceipt) {
	m, s, v := KILPV07fixture()
	a, e := KILPV07NewSnapshot(m, s, v)
	if e != nil {
		t.Fatal(e)
	}
	m.Stage = "CANDIDATE"
	m.Generation = 2
	m.ParentSHA = a.KILPV07Digest()
	m.OptimizerStep = 1
	v[0].Values[0] = .5
	v[0].FirstMoment[0] = .1
	v[0].SecondMoment[0] = .01
	b, e := KILPV07NewSnapshot(m, s, v)
	if e != nil {
		t.Fatal(e)
	}
	p := KILPV07PromotionPlan{a.KILPV07Digest(), m, "trainer", "independent-reviewer", KILPV07digest("dev-data"), KILPV07digest("dev-protocol"), 1, 20}
	ps := KILPV07PromotionPlanDigest(p)
	tr := KILPV07TrainingReceipt{ps, a.KILPV07Digest(), b.KILPV07Digest(), "trainer", "SYNTHETIC_TRAIN", KILPV07digest("train-run"), "", "COMPLETE", 2, 5}
	tr.ReceiptSHA = KILPV07TrainingReceiptDigest(tr)
	d := KILPV07DevReceipt{ps, b.KILPV07Digest(), tr.ReceiptSHA, "independent-reviewer", "INDEPENDENT_SYNTHETIC_DEVELOPMENT", p.DevDatasetSHA, p.DevProtocolSHA, KILPV07digest("dev-run"), "", "PASS", 6, 10}
	d.ReceiptSHA = KILPV07DevReceiptDigest(d)
	return a, b, p, tr, d
}
func TestKILPV07PromotionRollbackReplay(t *testing.T) {
	a, b, p, tr, d := KILPV07proposal(t)
	r := KILPV07Propose(a, b, p, tr, d)
	q := KILPV07Propose(a, b, p, tr, d)
	if !r.Changed || r.ActualVerified || r.Current == b || r.Current.KILPV07Digest() != b.KILPV07Digest() || !reflect.DeepEqual(r, q) {
		t.Fatal(r, q)
	}
	again := KILPV07Propose(r.Current, b, p, tr, d)
	if again.Changed || again.Current.KILPV07Digest() != b.KILPV07Digest() {
		t.Fatal(again)
	}
	for _, f := range []func(*KILPV07PromotionPlan, *KILPV07TrainingReceipt, *KILPV07DevReceipt){func(p *KILPV07PromotionPlan, tr *KILPV07TrainingReceipt, d *KILPV07DevReceipt) {
		p.ExpectedParentSHA = KILPV07digest("wrong")
	}, func(p *KILPV07PromotionPlan, tr *KILPV07TrainingReceipt, d *KILPV07DevReceipt) { tr.ReceiptSHA = "" }, func(p *KILPV07PromotionPlan, tr *KILPV07TrainingReceipt, d *KILPV07DevReceipt) {
		d.Status = "FAIL"
		d.ReceiptSHA = KILPV07DevReceiptDigest(*d)
	}, func(p *KILPV07PromotionPlan, tr *KILPV07TrainingReceipt, d *KILPV07DevReceipt) {
		d.Source = tr.Source
		d.ReceiptSHA = KILPV07DevReceiptDigest(*d)
	}, func(p *KILPV07PromotionPlan, tr *KILPV07TrainingReceipt, d *KILPV07DevReceipt) {
		d.RunSHA = tr.RunSHA
		d.ReceiptSHA = KILPV07DevReceiptDigest(*d)
	}, func(p *KILPV07PromotionPlan, tr *KILPV07TrainingReceipt, d *KILPV07DevReceipt) {
		d.AvailableAt = 21
		d.ReceiptSHA = KILPV07DevReceiptDigest(*d)
	}} {
		pp, tt, dd := p, tr, d
		f(&pp, &tt, &dd)
		v := KILPV07Propose(a, b, pp, tt, dd)
		if v.Changed || v.Current == a || v.Current.KILPV07Digest() != a.KILPV07Digest() {
			t.Fatal(v)
		}
	}
	v := KILPV07Propose(a, nil, p, tr, d)
	if v.Changed || v.Current.KILPV07Digest() != a.KILPV07Digest() {
		t.Fatal(v)
	}
	if q, e := KILPV07Restore(a, b.KILPV07Digest()); e == nil || q != nil {
		t.Fatal(q, e)
	}
	q2, e := KILPV07Restore(a, a.KILPV07Digest())
	if e != nil || q2 == a || !reflect.DeepEqual(a, q2) {
		t.Fatal(q2, e)
	}
}
func TestKILPV07ReviewerParentDevelopmentReuse(t *testing.T) {
	a, b, p, tr, d := KILPV07proposal(t)
	om, _ := a.KILPV07Meta()
	bm, _ := b.KILPV07Meta()
	spec, data := b.KILPV07Data()
	bm.DatasetSHA = KILPV07digest("new-train-data")
	bm.ExperienceSHA = KILPV07digest("new-train-experience")
	next, e := KILPV07NewSnapshot(bm, spec, data)
	if e != nil {
		t.Fatal(e)
	}
	for _, used := range []string{om.DatasetSHA, om.ExperienceSHA} {
		pp, tt, dd := p, tr, d
		pp.ExpectedCandidate = bm
		pp.DevDatasetSHA = used
		ps := KILPV07PromotionPlanDigest(pp)
		if ps == "" {
			t.Fatal("fixture plan invalid")
		}
		tt.PlanSHA = ps
		tt.CandidateSHA = next.KILPV07Digest()
		tt.ReceiptSHA = KILPV07TrainingReceiptDigest(tt)
		dd.PlanSHA = ps
		dd.CandidateSHA = next.KILPV07Digest()
		dd.TrainingReceiptSHA = tt.ReceiptSHA
		dd.DatasetSHA = used
		dd.ReceiptSHA = KILPV07DevReceiptDigest(dd)
		q := KILPV07Propose(a, next, pp, tt, dd)
		if q.Changed || q.Current == nil || q.Current.KILPV07Digest() != a.KILPV07Digest() {
			t.Fatal("parent training corpus reused as development", q)
		}
	}
}
