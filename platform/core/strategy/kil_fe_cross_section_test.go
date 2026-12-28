package strategy

import (
	"math"
	"testing"
	"time"
)

func KILFE03fixture(values ...float64) (KILFE03Plan, []KILFE03Input) {
	at := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	p := KILFE03Plan{Cohort: "c", DatasetVersion: "v1", FactorVersion: "f1", FrozenAt: at, Cutoff: at.Add(time.Hour), ScaleConvention: "RAW_MAD"}
	r := []KILFE03Input{}
	for j, x := range values {
		id := string(rune('A' + j))
		p.EligibleAssets = append(p.EligibleAssets, id)
		r = append(r, KILFE03Input{id, p.Cohort, p.DatasetVersion, p.FactorVersion, true, x, p.Cutoff})
	}
	return p, r
}
func TestKILFE03TiesAndDegenerate(t *testing.T) {
	p, r := KILFE03fixture(10, 10, 20)
	q, e := KILFE03TransformFactors(p, r)
	if e != nil || q.Outputs[0].Rank != 1.5 || q.Outputs[0].Percentile != 25 || q.Outputs[2].Rank != 3 || q.Outputs[0].NormalizedKnown || q.DispersionKnown {
		t.Fatal(q, e)
	}
	p, r = KILFE03fixture(7, 7)
	q, e = KILFE03TransformFactors(p, r)
	if e != nil || q.Outputs[0].Rank != 1.5 || q.Outputs[1].Percentile != 50 || q.DispersionKnown {
		t.Fatal(q, e)
	}
	p, r = KILFE03fixture(7)
	q, e = KILFE03TransformFactors(p, r)
	if e != nil || q.Outputs[0].Rank != 1 || q.Outputs[0].Percentile != 0 || q.DispersionKnown {
		t.Fatal(q, e)
	}
}
func TestKILFE03ReferenceOrderAndMissing(t *testing.T) {
	p, r := KILFE03fixture(1, 2, 3)
	r[0], r[2] = r[2], r[0]
	q, e := KILFE03TransformFactors(p, r)
	if e != nil || !q.DispersionKnown || q.ExactMAD != "1" || q.Outputs[0].ID != "C" || q.Outputs[0].Normalized != 1 || q.Outputs[2].Normalized != -1 || r[0].ID != "C" {
		t.Fatal(q, e)
	}
	p.ScaleConvention = "NORMAL_CONSISTENCY_1_4826"
	q, e = KILFE03TransformFactors(p, r)
	if e != nil || math.Abs(q.Outputs[0].Normalized-1/1.4826) > 1e-14 {
		t.Fatal(q, e)
	}
	q, e = KILFE03TransformFactors(p, r[:2])
	if e != nil || q.Valid != 2 || q.Missing != 1 || q.Eligible != 3 || q.DispersionKnown || q.Outputs[2].ID != "A" || q.Outputs[2].RankKnown || q.Outputs[0].NormalizedKnown {
		t.Fatal(q, e)
	}
	q, e = KILFE03TransformFactors(p, nil)
	if e != nil || q.Valid != 0 || q.Missing != 3 {
		t.Fatal(q, e)
	}
}
func TestKILFE03InvalidAndExtreme(t *testing.T) {
	for _, f := range []func(*KILFE03Plan, []KILFE03Input){func(p *KILFE03Plan, r []KILFE03Input) { r[0].Cohort = "other" }, func(p *KILFE03Plan, r []KILFE03Input) { r[0].AvailableAt = p.Cutoff.Add(time.Nanosecond) }, func(p *KILFE03Plan, r []KILFE03Input) { r[1] = r[0] }, func(p *KILFE03Plan, r []KILFE03Input) { r[0].Value = math.NaN() }, func(p *KILFE03Plan, r []KILFE03Input) { p.EligibleAssets = []string{"A", "A"} }, func(p *KILFE03Plan, r []KILFE03Input) { r[0].Known = false }, func(p *KILFE03Plan, r []KILFE03Input) { p.EligibleAssets = make([]string, KILFE03MaxAssets+1) }} {
		p, r := KILFE03fixture(1, 2, 3)
		f(&p, r)
		if q, e := KILFE03TransformFactors(p, r); e == nil || q.Status != "INVALID" {
			t.Fatal(q, e)
		}
	}
	p, r := KILFE03fixture(-math.MaxFloat64, 0, math.MaxFloat64)
	q, e := KILFE03TransformFactors(p, r)
	if e != nil || q.Outputs[0].Normalized != -1 || q.Outputs[2].Normalized != 1 {
		t.Fatal(q, e)
	}
	u := math.SmallestNonzeroFloat64
	p, r = KILFE03fixture(u, 2*u)
	q, e = KILFE03TransformFactors(p, r)
	if e != nil || q.Outputs[0].Normalized != -1 || q.Outputs[1].Normalized != 1 {
		t.Fatal(q, e)
	}
}
