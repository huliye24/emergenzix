package strategy

import (
	"crypto/sha256"
	"fmt"
	"math"
	"reflect"
	"testing"
)

func KILFE07Hash(s string) string { return fmt.Sprintf("%x", sha256.Sum256([]byte(s))) }
func KILFE07Fixture() (KILFE07Plan, []KILFE07Candidate, []KILFE07Comparison) {
	p := KILFE07Plan{"SYNTHETIC_OFFLINE", "v1", KILFE07Hash("rank"), KILFE07Hash("metric"), "SIGNED_PEARSON_ABSOLUTE_REDUNDANCY", 1, 100, .9, 8000, 8}
	c := []KILFE07Candidate{}
	for i, v := range []string{"bull", "bull", "bull", "bear"} {
		id := fmt.Sprint(i)
		c = append(c, KILFE07Candidate{KILFE07Hash("factor" + id), v, "family" + id, KILFE07Hash("evidence" + id), "v1", p.RankingSHA, i, 10, true, true, 10, 10})
	}
	pair := func(a, b int, v float64) KILFE07Comparison {
		return KILFE07Comparison{c[a].FactorSHA, c[b].FactorSHA, c[a].Regime, p.MeasureSHA, KILFE07Hash(fmt.Sprintf("pair%d-%d", a, b)), 20, true, 10, 10, v}
	}
	return p, c, []KILFE07Comparison{pair(0, 1, -.95), pair(0, 2, .2), pair(1, 2, .4)}
}
func TestKILFE07InverseRedundancyAndRegime(t *testing.T) {
	p, c, x := KILFE07Fixture()
	before := append([]KILFE07Candidate(nil), c...)
	pairs := append([]KILFE07Comparison(nil), x...)
	a, e := KILFE07BuildArchive(p, c, x)
	if e != nil {
		t.Fatal(e)
	}
	s := a.KILFE07Snapshot()
	if s.ActualVerified || s.SelectedCount != 3 || s.RequiredPairs != 3 || s.KnownPairs != 3 || len(s.Rejections) != 1 || s.Rejections[0].FactorSHA != c[1].FactorSHA || s.Rejections[0].Reason != "REDUNDANT_ABSOLUTE_SIMILARITY" || s.Selected[2].Regime != "bear" || !reflect.DeepEqual(before, c) || !reflect.DeepEqual(pairs, x) {
		t.Fatal(s)
	}
	for k := 0; k < 32; k++ {
		q := append([]KILFE07Candidate(nil), c...)
		q[k%4], q[(k+1)%4] = q[(k+1)%4], q[k%4]
		z := append([]KILFE07Comparison(nil), x...)
		z[k%3].A, z[k%3].B = z[k%3].B, z[k%3].A
		z[k%3], z[(k+1)%3] = z[(k+1)%3], z[k%3]
		b, e := KILFE07BuildArchive(p, q, z)
		if e != nil || !reflect.DeepEqual(s, b.KILFE07Snapshot()) {
			t.Fatal(b, e)
		}
	}
	s.Selected[0].Rank = 999
	s.Rejections[0].Reason = "mutated"
	if a.KILFE07Snapshot().Selected[0].Rank == 999 || a.KILFE07Snapshot().Rejections[0].Reason == "mutated" {
		t.Fatal("alias")
	}
}
func TestKILFE07MissingPairNeverZero(t *testing.T) {
	p, c, x := KILFE07Fixture()
	a, e := KILFE07BuildArchive(p, c, x[:2])
	if e != nil {
		t.Fatal(e)
	}
	s := a.KILFE07Snapshot()
	if s.Status != "UNKNOWN_INCOMPLETE_COMPARISONS" || s.SelectedCount != 0 || s.KnownPairs != 2 {
		t.Fatal(s)
	}
	x[2].Known = false
	x[2].Similarity = 0
	x[2].Expected = 0
	x[2].Observed = 0
	a, e = KILFE07BuildArchive(p, c, x)
	if e != nil || a.KILFE07Snapshot().SelectedCount != 0 {
		t.Fatal(a, e)
	}
}
func TestKILFE07CutoffCoverageAndCap(t *testing.T) {
	p, c, x := KILFE07Fixture()
	c[1].AvailableAt = p.Cutoff + 1
	c[2].Observed = 1
	// Keep supplied comparison census consistent with the intentionally ineligible factor.
	x[1].Observed = 1
	x[2].Observed = 1
	p.MaxSelected = 1
	a, e := KILFE07BuildArchive(p, c, x)
	if e != nil {
		t.Fatal(e)
	}
	s := a.KILFE07Snapshot()
	if s.SelectedCount != 1 || s.EligibleCount != 2 || s.RequiredPairs != 0 || len(s.Rejections) != 3 {
		t.Fatal(s)
	}
	p, c, x = KILFE07Fixture()
	x[0].Similarity = p.AbsThreshold
	a, e = KILFE07BuildArchive(p, c, x)
	if e != nil || a.KILFE07Snapshot().SelectedCount != 3 {
		t.Fatal(a, e)
	}
}
func TestKILFE07InvalidEvidence(t *testing.T) {
	for _, f := range []func(*KILFE07Plan, []KILFE07Candidate, []KILFE07Comparison){
		func(p *KILFE07Plan, c []KILFE07Candidate, x []KILFE07Comparison) { c[1].FactorSHA = c[0].FactorSHA },
		func(p *KILFE07Plan, c []KILFE07Candidate, x []KILFE07Comparison) { c[1].EvidenceSHA = c[0].EvidenceSHA },
		func(p *KILFE07Plan, c []KILFE07Candidate, x []KILFE07Comparison) { x[0].Similarity = math.NaN() },
		func(p *KILFE07Plan, c []KILFE07Candidate, x []KILFE07Comparison) { x[0].Similarity = -1.1 },
		func(p *KILFE07Plan, c []KILFE07Candidate, x []KILFE07Comparison) { x[0].B = c[3].FactorSHA },
		func(p *KILFE07Plan, c []KILFE07Candidate, x []KILFE07Comparison) { x[1] = x[0] },
		func(p *KILFE07Plan, c []KILFE07Candidate, x []KILFE07Comparison) { p.AbsThreshold = math.Inf(1) },
		func(p *KILFE07Plan, c []KILFE07Candidate, x []KILFE07Comparison) {
			c[0].RankingSHA = KILFE07Hash("other")
		},
	} {
		p, c, x := KILFE07Fixture()
		f(&p, c, x)
		if a, e := KILFE07BuildArchive(p, c, x); e == nil || a != nil {
			t.Fatal(a, e)
		}
	}
	p, _, _ := KILFE07Fixture()
	if a, e := KILFE07BuildArchive(p, make([]KILFE07Candidate, KILFE07MaxCandidates+1), nil); e == nil || a != nil {
		t.Fatal(a, e)
	}
}

func TestKILFE07PairMinimumAndCensus(t *testing.T) {
	p, c, x := KILFE07Fixture()
	x[0].Expected = 1
	x[0].Observed = 1
	a, e := KILFE07BuildArchive(p, c, x)
	if e != nil || a == nil || a.KILFE07Snapshot().Status != "UNKNOWN_INCOMPLETE_COMPARISONS" || a.KILFE07Snapshot().SelectedCount != 0 {
		t.Errorf("single matched observation accepted as Pearson evidence: %+v %v", a, e)
	}
	p, c, x = KILFE07Fixture()
	c[0].Observed = 8 // eligible at 80%, but pair cannot contain ten matched observations
	if a, e := KILFE07BuildArchive(p, c, x); e == nil || a != nil {
		t.Errorf("pair exceeds candidate observed census: %+v %v", a, e)
	}
	p, c, x = KILFE07Fixture()
	x[0].Expected = 11
	x[0].Observed = 10
	if a, e := KILFE07BuildArchive(p, c, x); e == nil || a != nil {
		t.Errorf("pair exceeds candidate expected census: %+v %v", a, e)
	}
	p, c, x = KILFE07Fixture()
	x[0].Expected = 3
	x[0].Observed = 3
	if a, e := KILFE07BuildArchive(p, c, x); e != nil || a.KILFE07Snapshot().SelectedCount != 3 {
		t.Fatalf("minimum three matched samples should pass: %+v %v", a, e)
	}
}
