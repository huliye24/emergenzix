package strategy

import (
	"crypto/sha256"
	"fmt"
	"math"
	"reflect"
	"testing"
)

func KILDIV03digest(s string) string { return fmt.Sprintf("%x", sha256.Sum256([]byte(s))) }
func KILDIV03fixture(a [][]float64, eig []float64) (KILDIV03Plan, KILDIV03Matrix, KILDIV03Spectrum) {
	id := KILDIV03Identity{"SYNTHETIC_OFFLINE", "dataset", "cohort", "source", KILDIV03digest("support"), "GRAM", "", "solver-v1", KILDIV03digest("solver")}
	n := len(a)
	factors := []string{}
	support := [][]string{}
	counts := [][]int{}
	for i := 0; i < n; i++ {
		factors = append(factors, KILDIV03digest(fmt.Sprint(i)))
		s := []string{}
		c := []int{}
		for j := 0; j < n; j++ {
			s = append(s, id.SupportSHA)
			c = append(c, 100)
		}
		support = append(support, s)
		counts = append(counts, c)
	}
	m := KILDIV03Matrix{id, factors, 100, 10, a, support, counts}
	id.MatrixSHA = KILDIV03MatrixDigest(m)
	m.Identity = id
	p := KILDIV03Plan{id, factors, 100, 1, 30, "REJECT_NEGATIVE", 1e-12, 1e-12, 1e-10, 1e-10}
	s := KILDIV03Spectrum{id, 10, 20, KILDIV03digest("proof"), true, 1e-14, nil}
	for i, x := range eig {
		v := make([]float64, n)
		v[i] = 1
		// Independent exact rank-one fixture: two equal diagonal entries with
		// offdiagonal ±1. Supply normalized plus/minus basis explicitly.
		if n == 2 && a[0][0] == 1 && a[1][1] == 1 && math.Abs(a[0][1]) == 1 && a[0][1] == a[1][0] {
			u := math.Sqrt(.5)
			v = []float64{u, u}
			if (x == 2 && a[0][1] < 0) || (x == 0 && a[0][1] > 0) {
				v[1] = -u
			}
		}
		s.Eigenpairs = append(s.Eigenpairs, KILDIV03EigenReceipt{i, x, 0, true, KILDIV03digest(fmt.Sprint("eig", i)), v})
	}
	return p, m, s
}
func TestKILDIV03IdentityAndRankOne(t *testing.T) {
	for _, v := range []struct {
		m    [][]float64
		e    []float64
		want float64
	}{{[][]float64{{1, 0, 0}, {0, 1, 0}, {0, 0, 1}}, []float64{1, 1, 1}, 3}, {[][]float64{{1, 1}, {1, 1}}, []float64{2, 0}, 1}, {[][]float64{{1, -1}, {-1, 1}}, []float64{0, 2}, 1}, {[][]float64{{1e300, 0}, {0, 1e300}}, []float64{1e300, 1e300}, 2}, {[][]float64{{1e-300, 0}, {0, 1e-300}}, []float64{1e-300, 1e-300}, 2}} {
		p, m, s := KILDIV03fixture(v.m, v.e)
		before := append([]KILDIV03EigenReceipt(nil), s.Eigenpairs...)
		q, e := KILDIV03Audit(p, m, s)
		if e != nil || !q.DimensionKnown || q.ActualVerified || math.Abs(q.ParticipationRatio-v.want) > 1e-14 || math.Abs(q.EntropyEffectiveRank-v.want) > 1e-14 || !reflect.DeepEqual(before, s.Eigenpairs) {
			t.Fatal(q, e)
		}
	}
}
func TestKILDIV03RoundoffAndZero(t *testing.T) {
	p, m, s := KILDIV03fixture([][]float64{{1, 0, 0}, {0, 1, 0}, {0, 0, -1e-13}}, []float64{1, 1, -1e-13})
	if q, e := KILDIV03Audit(p, m, s); e == nil {
		t.Fatal(q)
	}
	p.RoundoffPolicy = "CLAMP_DECLARED_NEGATIVE_ROUNDOFF"
	q, e := KILDIV03Audit(p, m, s)
	if e != nil || q.NegativeRoundoff != 1 || q.Positive != 2 || q.ParticipationRatio != 2 || math.Abs(q.EntropyEffectiveRank-2) > 1e-14 || q.TraceRelativeError != 0 || q.RelativeNegativeCorrection <= 0 {
		t.Fatal(q, e)
	}
	p, m, s = KILDIV03fixture([][]float64{{0, 0}, {0, 0}}, []float64{0, 0})
	q, e = KILDIV03Audit(p, m, s)
	if e != nil || q.DimensionKnown || q.Status != "UNKNOWN_ZERO_TRACE" {
		t.Fatal(q, e)
	}
	p, m, s = KILDIV03fixture([][]float64{{1, 0}, {0, -1}}, []float64{1, -1})
	p.RoundoffPolicy = "CLAMP_DECLARED_NEGATIVE_ROUNDOFF"
	if q, e = KILDIV03Audit(p, m, s); e == nil {
		t.Fatal(q)
	}
}
func TestKILDIV03InvalidReceipt(t *testing.T) {
	for _, f := range []func(*KILDIV03Plan, *KILDIV03Matrix, *KILDIV03Spectrum){func(p *KILDIV03Plan, m *KILDIV03Matrix, s *KILDIV03Spectrum) { s.Eigenpairs = s.Eigenpairs[:1] }, func(p *KILDIV03Plan, m *KILDIV03Matrix, s *KILDIV03Spectrum) { s.Eigenpairs[0].ResidualKnown = false }, func(p *KILDIV03Plan, m *KILDIV03Matrix, s *KILDIV03Spectrum) { s.Eigenpairs[0].RelativeResidual = 1 }, func(p *KILDIV03Plan, m *KILDIV03Matrix, s *KILDIV03Spectrum) { s.Eigenpairs[1].Index = 0 }, func(p *KILDIV03Plan, m *KILDIV03Matrix, s *KILDIV03Spectrum) { s.Eigenpairs[0].Eigenvalue = math.NaN() }, func(p *KILDIV03Plan, m *KILDIV03Matrix, s *KILDIV03Spectrum) { s.Eigenpairs[0].Eigenvalue = 2 }, func(p *KILDIV03Plan, m *KILDIV03Matrix, s *KILDIV03Spectrum) {
		s.Eigenpairs[0].Eigenvalue = 2
		s.Eigenpairs[1].Eigenvalue = 0
	}, func(p *KILDIV03Plan, m *KILDIV03Matrix, s *KILDIV03Spectrum) {
		m.CellSupportSHA[0][1] = KILDIV03digest("other")
	}, func(p *KILDIV03Plan, m *KILDIV03Matrix, s *KILDIV03Spectrum) { m.CellSupportCount[0][1]-- }, func(p *KILDIV03Plan, m *KILDIV03Matrix, s *KILDIV03Spectrum) { s.Identity.SolverVersion = "stale" }, func(p *KILDIV03Plan, m *KILDIV03Matrix, s *KILDIV03Spectrum) { s.AvailableAt = 31 }, func(p *KILDIV03Plan, m *KILDIV03Matrix, s *KILDIV03Spectrum) { s.OrthogonalityKnown = false }} {
		p, m, s := KILDIV03fixture([][]float64{{1, 0}, {0, 1}}, []float64{1, 1})
		f(&p, &m, &s)
		if q, e := KILDIV03Audit(p, m, s); e == nil || q.DimensionKnown {
			t.Fatal(q, e)
		}
	}
	p, m, s := KILDIV03fixture([][]float64{{1, 2}, {0, 1}}, []float64{1, 1})
	if q, e := KILDIV03Audit(p, m, s); e == nil {
		t.Fatal(q)
	}
}
func TestKILDIV03ReviewerForgedSpectrum(t *testing.T) {
	for _, a := range [][][]float64{{{-1, 0, 0}, {0, 2, 0}, {0, 0, 2}}, {{1, -1, -1}, {-1, 1, -1}, {-1, -1, 1}}} {
		p, m, s := KILDIV03fixture(a, []float64{0, 0, 3})
		if q, e := KILDIV03Audit(p, m, s); e == nil || q.DimensionKnown {
			t.Fatal("counterfeit PSD despite matched trace/Frobenius", q, e)
		}
	}
}

func TestKILDIV03ReviewerVectorBounds(t *testing.T) {
	p, m, s := KILDIV03fixture([][]float64{{1, 0}, {0, 1}}, []float64{1, 1})
	s.Eigenpairs[1].Vector = []float64{1, 0}
	if q, e := KILDIV03Audit(p, m, s); e == nil {
		t.Fatal("duplicated orthogonal vector", q)
	}
	p, m, s = KILDIV03fixture([][]float64{{1, 0}, {0, 2}}, []float64{1, 2})
	s.Eigenpairs[0].Vector = []float64{0, 1}
	if q, e := KILDIV03Audit(p, m, s); e == nil {
		t.Fatal("incorrect residual", q)
	}
	p, m, s = KILDIV03fixture([][]float64{{1, 0}, {0, 1}}, []float64{1, 1})
	s.Eigenpairs[0].Vector = nil
	if q, e := KILDIV03Audit(p, m, s); e == nil {
		t.Fatal("missing vector", q)
	}
}
func TestKILDIV03ReviewerActualNegativeBeyondPolicy(t *testing.T) {
	for _, policy := range []string{"REJECT_NEGATIVE", "CLAMP_DECLARED_NEGATIVE_ROUNDOFF"} {
		p, m, s := KILDIV03fixture([][]float64{{1, 0}, {0, -1e-9}}, []float64{1, 0})
		p.RoundoffPolicy = policy
		p.NegativeTolerance = 1e-12
		p.TraceTolerance = 1e-8
		p.ResidualTolerance = 1e-8
		s.Eigenpairs[1].RelativeResidual = 1e-8
		if q, e := KILDIV03Audit(p, m, s); e == nil || q.DimensionKnown {
			t.Fatal("actual negative matrix exceeds declared policy", q, e)
		}
	}
}

func TestKILDIV03ReviewerPSDZeroPivotAndShift(t *testing.T) {
	p, m, s := KILDIV03fixture([][]float64{{0, 1e-10}, {1e-10, 1}}, []float64{0, 1})
	p.TraceTolerance = 1e-8
	p.ResidualTolerance = 1e-8
	s.Eigenpairs[0].RelativeResidual = 1e-8
	s.Eigenpairs[1].RelativeResidual = 1e-8
	if q, e := KILDIV03Audit(p, m, s); e == nil {
		t.Fatal("zero pivot/nonzero off-diagonal not PSD", q)
	}
	p, m, s = KILDIV03fixture([][]float64{{1, 0}, {0, -1e-13}}, []float64{1, 0})
	p.TraceTolerance = 1e-8
	p.ResidualTolerance = 1e-8
	s.Eigenpairs[1].RelativeResidual = 1e-8
	if q, e := KILDIV03Audit(p, m, s); e == nil {
		t.Fatal("REJECT policy cannot waive actual negativity", q)
	}
	p.RoundoffPolicy = "CLAMP_DECLARED_NEGATIVE_ROUNDOFF"
	if q, e := KILDIV03Audit(p, m, s); e != nil || !q.DimensionKnown || !q.PSDPolicyCertificate {
		t.Fatal(q, e)
	}
}

func TestKILDIV03PublicShapeGuards(t *testing.T) {
	if KILDIV03MatrixDigest(KILDIV03Matrix{}) != "" {
		t.Fatal("empty matrix fingerprint")
	}
	p, m, s := KILDIV03fixture([][]float64{{1, 0}, {0, 1}}, []float64{1, 1})
	m.Values[1] = nil
	if q, e := KILDIV03Audit(p, m, s); e == nil || q.DimensionKnown {
		t.Fatal(q, e)
	}
	p, m, s = KILDIV03fixture([][]float64{{1, 0}, {0, 1}}, []float64{1, 1})
	m.Identity.Dataset = string(make([]byte, 1024))
	if KILDIV03MatrixDigest(m) != "" {
		t.Fatal("oversized identity fingerprint")
	}
}
