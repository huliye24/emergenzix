package strategy

import (
	"bytes"
	"encoding/json"
	"errors"
	"math"
	"reflect"
	"testing"
)

func KILLC02Fixture() (KILLC02Plan, []KILLC02Day, KILLC02Weights) {
	ids := []string{"f1", "f2"}
	values := []string{"f1/l2/v1", "f2/l2/v1"}
	p := KILLC02Plan{
		KILLC02LC01Plan:        KILLC01Plan{KILLC01CohortID: "cohort-1", KILLC01FactorIDs: ids, KILLC01EligibleDates: []int64{10, 20}, KILLC01AsOfDate: 30, KILLC01Purpose: KILLC01PurposeEvaluation, KILLC01WeightsMode: KILLC01WeightsEqualDate},
		KILLC02NormalizationID: "unit-l2-v1", KILLC02FactorValueIDs: values, KILLC02TargetID: "target-v1", KILLC02TargetNormalizationID: "target-scale-v1",
		KILLC02Support: []KILLC02DateSupport{{KILLC02Date: 10, KILLC02RowIDs: []string{"a", "b"}}, {KILLC02Date: 20, KILLC02RowIDs: []string{"a", "c", "d"}}},
	}
	days := []KILLC02Day{
		{KILLC02LC01Day: KILLC01Day{KILLC01CohortID: "cohort-1", KILLC01Date: 10, KILLC01FactorIDs: append([]string(nil), ids...), KILLC01Rows: [][]float64{{1, 0}, {0, 1}}, KILLC01Target: []float64{0, 1}}, KILLC02AvailableAt: 11, KILLC02RowIDs: []string{"a", "b"}},
		{KILLC02LC01Day: KILLC01Day{KILLC01CohortID: "cohort-1", KILLC01Date: 20, KILLC01FactorIDs: append([]string(nil), ids...), KILLC01Rows: [][]float64{{1, 0}, {0, 1}, {0, 0}}, KILLC01Target: []float64{0, 2, 1}}, KILLC02AvailableAt: 21, KILLC02RowIDs: []string{"a", "c", "d"}},
	}
	for i := range days {
		days[i].KILLC02NormalizationID = p.KILLC02NormalizationID
		days[i].KILLC02FactorValueIDs = append([]string(nil), values...)
		days[i].KILLC02TargetID = p.KILLC02TargetID
		days[i].KILLC02TargetNormalizationID = p.KILLC02TargetNormalizationID
	}
	return p, days, KILLC02Weights{KILLC02FactorIDs: append([]string(nil), ids...), KILLC02FactorValueIDs: append([]string(nil), values...), KILLC02NormalizationID: p.KILLC02NormalizationID, KILLC02TargetID: p.KILLC02TargetID, KILLC02TargetNormalizationID: p.KILLC02TargetNormalizationID, KILLC02Values: []float64{1, 1}}
}

func TestKILLC02HandDateWeightedSSE(t *testing.T) {
	p, d, w := KILLC02Fixture()
	for _, c := range []struct {
		name     string
		declared []float64
		want, q  float64
	}{
		{"equal", nil, 2, 3}, {"declared", []float64{1, 3}, 2.5, 4},
	} {
		t.Run(c.name, func(t *testing.T) {
			if c.declared != nil {
				p.KILLC02LC01Plan.KILLC01WeightsMode = KILLC01WeightsDeclared
				p.KILLC02LC01Plan.KILLC01DeclaredWeights = c.declared
			}
			m, err := KILLC02BuildMatrix(p, d)
			if err != nil {
				t.Fatal(err)
			}
			if m.KILLC02LC01Stats.KILLC01Q != c.q || m.KILLC02LC01Stats.KILLC01UnitTarget {
				t.Fatalf("q wrongly forced to 1: %+v", m.KILLC02LC01Stats)
			}
			s, err := KILLC02Reconcile(p, d, w, m, KILLC02Tolerance{})
			if err != nil || s.KILLC02DirectSSE != c.want || s.KILLC02MatrixSSE != c.want ||
				s.KILLC02Scale != KILLC02Scale || s.KILLC02DateCount != 2 || s.KILLC02TotalRows != 5 ||
				!reflect.DeepEqual(s.KILLC02RowsPerDate, []int{2, 3}) || s.KILLC02Purpose != KILLC01PurposeEvaluation || !s.KILLC02WeakCrossSection || s.KILLC02Q != c.q || s.KILLC02UnitTarget {
				t.Fatalf("date-weighted SSE: %+v %v", s, err)
			}
			// Observation SSE_t = 1, 3. Pooled-row mean would be 4/5.
			// Independently recompute directly, no LC01 matrix or residual API.
			hand := 0.0
			for i, day := range d {
				for j, row := range day.KILLC02LC01Day.KILLC01Rows {
					res := row[0] + row[1] - day.KILLC02LC01Day.KILLC01Target[j]
					hand += s.KILLC02DateWeights[i] * res * res
				}
			}
			if hand != s.KILLC02DirectSSE || s.KILLC02DirectSSE == 0.8 {
				t.Fatal("wrong sample scale")
			}
			if c.declared == nil {
				// C=I,r=[0,1.5], normal-equation residual is 1.25,
				// while the observation loss is 2. They are not interchangeable.
				normal, err := KILLC02ResidualSumSquared(w.KILLC02Values, m.KILLC02LC01Stats.KILLC01C, m.KILLC02LC01Stats.KILLC01R)
				if err != nil || normal != 1.25 || normal == s.KILLC02DirectSSE {
					t.Fatalf("normal-equation diagnostic: %g %v", normal, err)
				}
			}
		})
	}
}

func TestKILLC02UnitTargetIdenticalAndNearCancellation(t *testing.T) {
	p, d, w := KILLC02Fixture()
	p.KILLC02RequireUnitTarget = true
	d[1].KILLC02LC01Day.KILLC01Target = []float64{0, 1, 0}
	m, err := KILLC02BuildMatrix(p, d)
	if err != nil || m.KILLC02LC01Stats.KILLC01Q != 1 || !m.KILLC02LC01Stats.KILLC01UnitTarget {
		t.Fatalf("unit fixture %+v %v", m, err)
	}
	w.KILLC02Values = []float64{0, 1}
	z, err := KILLC02Reconcile(p, d, w, m, KILLC02Tolerance{})
	if err != nil || z.KILLC02DirectSSE != 0 || z.KILLC02MatrixSSE != 0 {
		t.Fatalf("exact fit %+v %v", z, err)
	}
	// A prediction one ulp away from the target must not round to exact fit.
	w.KILLC02Values[1] = math.Nextafter(1, 2)
	e := w.KILLC02Values[1] - 1
	s, err := KILLC02Reconcile(p, d, w, m, KILLC02Tolerance{})
	if err != nil || s.KILLC02DirectSSE != e*e || s.KILLC02MatrixRaw != e*e || s.KILLC02DirectSSE <= 0 {
		t.Fatalf("near-zero loss lost: %+v %v", s, err)
	}
}

func TestKILLC02FrozenCohortIdentityAndImmutability(t *testing.T) {
	p, d, w := KILLC02Fixture()
	original, _ := json.Marshal(struct {
		P KILLC02Plan
		D []KILLC02Day
		W KILLC02Weights
	}{p, d, w})
	m, err := KILLC02BuildMatrix(p, d)
	if err != nil {
		t.Fatal(err)
	}
	m2, err := KILLC02BuildMatrix(p, d)
	if err != nil || !kilLC02SameStats(m.KILLC02LC01Stats, m2.KILLC02LC01Stats) || m.KILLC02CohortDigest != m2.KILLC02CohortDigest {
		t.Fatal("non-deterministic receipt")
	}
	r, err := KILLC02Reconcile(p, d, w, m, KILLC02Tolerance{})
	if err != nil {
		t.Fatal(err)
	}
	r.KILLC02DateWeights[0] = 99
	r.KILLC02CoefficientWeights.KILLC02Values[0] = 99
	after, _ := json.Marshal(struct {
		P KILLC02Plan
		D []KILLC02Day
		W KILLC02Weights
	}{p, d, w})
	if !bytes.Equal(original, after) || m.KILLC02LC01Stats.KILLC01Weights[0] != 0.5 {
		t.Fatal("caller-owned state mutated")
	}
	// Rename both declared and supplied rows: numerical matrix stays equal,
	// but old receipt cannot be used for a different cohort identity.
	p.KILLC02Support[0].KILLC02RowIDs[0] = "other"
	d[0].KILLC02RowIDs[0] = "other"
	n, err := KILLC02BuildMatrix(p, d)
	if err != nil {
		t.Fatal(err)
	}
	if n.KILLC02CohortDigest == m.KILLC02CohortDigest || !kilLC02SameStats(n.KILLC02LC01Stats, m.KILLC02LC01Stats) {
		t.Fatal("raw cohort not separately bound")
	}
	out, err := KILLC02Reconcile(p, d, w, m, KILLC02Tolerance{})
	if !errors.Is(err, KILLC02ErrMismatch) || !reflect.DeepEqual(out, KILLC02Result{}) {
		t.Fatalf("stale receipt %+v %v", out, err)
	}
}

func TestKILLC02MatrixAndScaleMismatch(t *testing.T) {
	for _, tc := range []struct {
		name string
		edit func(*KILLC02Plan, []KILLC02Day, *KILLC02Weights, *KILLC02Matrix)
	}{
		{"q changed", func(_ *KILLC02Plan, _ []KILLC02Day, _ *KILLC02Weights, m *KILLC02Matrix) {
			m.KILLC02LC01Stats.KILLC01Q = 1
		}},
		{"matrix changed", func(_ *KILLC02Plan, _ []KILLC02Day, _ *KILLC02Weights, m *KILLC02Matrix) {
			m.KILLC02LC01Stats.KILLC01C[0][1] = 0.5
		}},
		{"row mean substituted", func(_ *KILLC02Plan, _ []KILLC02Day, _ *KILLC02Weights, m *KILLC02Matrix) {
			for i := range m.KILLC02LC01Stats.KILLC01C {
				for j := range m.KILLC02LC01Stats.KILLC01C[i] {
					m.KILLC02LC01Stats.KILLC01C[i][j] /= 5
				}
				m.KILLC02LC01Stats.KILLC01R[i] /= 5
			}
			m.KILLC02LC01Stats.KILLC01Q /= 5
		}},
		{"target values revised", func(_ *KILLC02Plan, d []KILLC02Day, _ *KILLC02Weights, _ *KILLC02Matrix) {
			d[1].KILLC02LC01Day.KILLC01Target = []float64{0, 1, 2}
		}},
		{"normalizer revision", func(p *KILLC02Plan, d []KILLC02Day, _ *KILLC02Weights, _ *KILLC02Matrix) {
			p.KILLC02NormalizationID = "v2"
			for i := range d {
				d[i].KILLC02NormalizationID = "v2"
			}
		}},
		{"target identity revised", func(p *KILLC02Plan, d []KILLC02Day, _ *KILLC02Weights, _ *KILLC02Matrix) {
			p.KILLC02TargetID = "new-target"
			for i := range d {
				d[i].KILLC02TargetID = "new-target"
			}
		}},
		{"weights reordered", func(_ *KILLC02Plan, _ []KILLC02Day, w *KILLC02Weights, _ *KILLC02Matrix) {
			w.KILLC02FactorIDs = []string{"f2", "f1"}
		}},
		{"fit vs evaluation", func(p *KILLC02Plan, _ []KILLC02Day, _ *KILLC02Weights, _ *KILLC02Matrix) {
			p.KILLC02LC01Plan.KILLC01Purpose = KILLC01PurposeFit
		}},
		{"date weights changed", func(p *KILLC02Plan, _ []KILLC02Day, _ *KILLC02Weights, _ *KILLC02Matrix) {
			p.KILLC02LC01Plan.KILLC01WeightsMode = KILLC01WeightsDeclared
			p.KILLC02LC01Plan.KILLC01DeclaredWeights = []float64{1, 3}
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p, d, w := KILLC02Fixture()
			m, err := KILLC02BuildMatrix(p, d)
			if err != nil {
				t.Fatal(err)
			}
			tc.edit(&p, d, &w, &m)
			s, err := KILLC02Reconcile(p, d, w, m, KILLC02Tolerance{})
			if err == nil || !reflect.DeepEqual(s, KILLC02Result{}) {
				t.Fatalf("mismatch accepted %+v %v", s, err)
			}
		})
	}
}

func TestKILLC02InvalidOrUnknownInputs(t *testing.T) {
	for _, tc := range []struct {
		name string
		edit func(*KILLC02Plan, *[]KILLC02Day)
	}{
		{"late availability", func(_ *KILLC02Plan, d *[]KILLC02Day) { (*d)[1].KILLC02AvailableAt = 31 }},
		{"missing date", func(_ *KILLC02Plan, d *[]KILLC02Day) { *d = (*d)[:1] }},
		{"row roster mismatch", func(_ *KILLC02Plan, d *[]KILLC02Day) { (*d)[0].KILLC02RowIDs = []string{"b", "a"} }},
		{"factor version mismatch", func(_ *KILLC02Plan, d *[]KILLC02Day) { (*d)[0].KILLC02FactorValueIDs[0] = "wrong" }},
		{"target normalization mismatch", func(_ *KILLC02Plan, d *[]KILLC02Day) { (*d)[0].KILLC02TargetNormalizationID = "wrong" }},
		{"constant nonzero target", func(_ *KILLC02Plan, d *[]KILLC02Day) { (*d)[0].KILLC02LC01Day.KILLC01Target = []float64{1, 1} }},
		{"missing target", func(_ *KILLC02Plan, d *[]KILLC02Day) { (*d)[0].KILLC02LC01Day.KILLC01Target = nil }},
		{"one asset", func(_ *KILLC02Plan, d *[]KILLC02Day) { (*d)[0].KILLC02LC01Day.KILLC01Rows = [][]float64{{1, 0}} }},
		{"nonfinite", func(_ *KILLC02Plan, d *[]KILLC02Day) { (*d)[0].KILLC02LC01Day.KILLC01Rows[0][0] = math.NaN() }},
		{"nonunit normalized factor", func(_ *KILLC02Plan, d *[]KILLC02Day) { (*d)[0].KILLC02LC01Day.KILLC01Rows[0][0] = 2 }},
		{"unit target requested but nonunit", func(p *KILLC02Plan, _ *[]KILLC02Day) { p.KILLC02RequireUnitTarget = true }},
		{"negative date weight", func(p *KILLC02Plan, _ *[]KILLC02Day) {
			p.KILLC02LC01Plan.KILLC01WeightsMode = KILLC01WeightsDeclared
			p.KILLC02LC01Plan.KILLC01DeclaredWeights = []float64{-1, 2}
		}},
		{"underflow date weight", func(p *KILLC02Plan, _ *[]KILLC02Day) {
			p.KILLC02LC01Plan.KILLC01WeightsMode = KILLC01WeightsDeclared
			p.KILLC02LC01Plan.KILLC01DeclaredWeights = []float64{math.SmallestNonzeroFloat64, math.MaxFloat64}
		}},
		{"row cap", func(_ *KILLC02Plan, d *[]KILLC02Day) {
			(*d)[0].KILLC02LC01Day.KILLC01Rows = make([][]float64, KILLC02MaxRows+1)
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p, d, _ := KILLC02Fixture()
			tc.edit(&p, &d)
			m, err := KILLC02BuildMatrix(p, d)
			if err == nil || !reflect.DeepEqual(m, KILLC02Matrix{}) {
				t.Fatalf("invalid accepted %+v %v", m, err)
			}
		})
	}
	p, d, w := KILLC02Fixture()
	m, err := KILLC02BuildMatrix(p, d)
	if err != nil {
		t.Fatal(err)
	}
	w.KILLC02Values[0] = math.MaxFloat64
	s, err := KILLC02Reconcile(p, d, w, m, KILLC02Tolerance{})
	if err == nil || !reflect.DeepEqual(s, KILLC02Result{}) {
		t.Fatal("nonfinite derived SSE accepted")
	}
	w.KILLC02Values[0] = 1
	s, err = KILLC02Reconcile(p, d, w, m, KILLC02Tolerance{KILLC02Absolute: 1})
	if err == nil || !reflect.DeepEqual(s, KILLC02Result{}) {
		t.Fatal("unbounded comparison tolerance accepted")
	}
}

func TestKILLC02MaterialNegativeRejected(t *testing.T) {
	if got, err := KILLC02QuadraticLoss([]float64{1}, [][]float64{{1}}, []float64{1}, 0); err == nil {
		t.Fatalf("negative quadratic loss admitted: %g", got)
	}
	for _, c := range []struct {
		weights []float64
		C       [][]float64
		r       []float64
		q       float64
	}{
		{[]float64{1}, [][]float64{{1}}, []float64{1}, -1},
		{[]float64{1, 2}, [][]float64{{1, 2}, {0, 1}}, []float64{0, 0}, 1},
		{[]float64{1}, [][]float64{{math.Inf(1)}}, []float64{0}, 1},
		{[]float64{math.SmallestNonzeroFloat64}, [][]float64{{1}}, []float64{0}, 0},
	} {
		if _, err := KILLC02QuadraticLoss(c.weights, c.C, c.r, c.q); err == nil {
			t.Fatal("invalid matrix-only loss accepted")
		}
	}
	if got, err := KILLC02QuadraticLoss([]float64{2, 3}, KILLC02RowWiseIdentity(2), []float64{2, 3}, 13); err != nil || got != 0 {
		t.Fatalf("exact matrix objective: %g %v", got, err)
	}
}

func TestKILLC02RoundedMatrixCancellation(t *testing.T) {
	p, d, w := KILLC02Fixture()
	p.KILLC02LC01Plan.KILLC01EligibleDates = []int64{10}
	p.KILLC02LC01Plan.KILLC01FactorIDs = []string{"f1"}
	p.KILLC02FactorValueIDs = []string{"f1/l2/v1"}
	p.KILLC02Support = p.KILLC02Support[:1]
	d = d[:1]
	d[0].KILLC02FactorValueIDs = []string{"f1/l2/v1"}
	d[0].KILLC02LC01Day.KILLC01FactorIDs = []string{"f1"}
	d[0].KILLC02LC01Day.KILLC01Rows = [][]float64{{0.6}, {0.8}}
	d[0].KILLC02LC01Day.KILLC01Target = []float64{0.42, 0.5599999999999999}
	w = KILLC02Weights{KILLC02FactorIDs: []string{"f1"}, KILLC02FactorValueIDs: []string{"f1/l2/v1"}, KILLC02NormalizationID: p.KILLC02NormalizationID, KILLC02TargetID: p.KILLC02TargetID, KILLC02TargetNormalizationID: p.KILLC02TargetNormalizationID, KILLC02Values: []float64{0.7}}
	m, err := KILLC02BuildMatrix(p, d)
	if err != nil {
		t.Fatal(err)
	}
	// Exact sums of rounded C, r, q yield a tiny negative matrix loss.
	// Insufficient tolerance must HOLD rather than clamp unconditionally.
	if out, err := KILLC02Reconcile(p, d, w, m, KILLC02Tolerance{}); !errors.Is(err, KILLC02ErrMismatch) || !reflect.DeepEqual(out, KILLC02Result{}) {
		t.Fatalf("zero tolerance admitted cancellation %+v %v", out, err)
	}
	out, err := KILLC02Reconcile(p, d, w, m, KILLC02Tolerance{KILLC02Absolute: 1e-16})
	if err != nil || !out.KILLC02TinyNegativeCancellation || out.KILLC02MatrixRaw >= 0 || out.KILLC02MatrixSSE != 0 ||
		out.KILLC02DirectSSE <= 0 || out.KILLC02Error <= 0 || out.KILLC02Error > out.KILLC02Tolerance {
		t.Fatalf("cancellation not faithfully reported %+v %v", out, err)
	}
}

func TestKILLC02OneAssetUnknown(t *testing.T) {
	p, d, _ := KILLC02Fixture()
	p.KILLC02Support[0].KILLC02RowIDs = []string{"a"}
	d[0].KILLC02RowIDs = []string{"a"}
	d[0].KILLC02LC01Day.KILLC01Rows = [][]float64{{1, 0}}
	d[0].KILLC02LC01Day.KILLC01Target = []float64{1}
	m, err := KILLC02BuildMatrix(p, d)
	if !errors.Is(err, KILLC02ErrUnknown) || !reflect.DeepEqual(m, KILLC02Matrix{}) {
		t.Fatalf("one-asset degeneracy must remain UNKNOWN %+v %v", m, err)
	}
}

func TestKILLC02CoefficientScopeAndBounds(t *testing.T) {
	p, d, w := KILLC02Fixture()
	m, err := KILLC02BuildMatrix(p, d)
	if err != nil {
		t.Fatal(err)
	}
	w.KILLC02FactorValueIDs[0] = "wrong-version"
	if out, err := KILLC02Reconcile(p, d, w, m, KILLC02Tolerance{}); err == nil || !reflect.DeepEqual(out, KILLC02Result{}) {
		t.Fatal("wrong coefficient normalization scope accepted")
	}
	p.KILLC02FactorValueIDs = make([]string, KILLC02MaxFactors+1)
	w.KILLC02FactorValueIDs = make([]string, KILLC02MaxFactors+1)
	if out, err := KILLC02Reconcile(p, d, w, m, KILLC02Tolerance{}); err == nil || !reflect.DeepEqual(out, KILLC02Result{}) {
		t.Fatal("oversized coefficient identity roster accepted")
	}
}

func TestKILLC02MalformedPublicEntryGuard(t *testing.T) {
	p, d, w := KILLC02Fixture()
	m, err := KILLC02BuildMatrix(p, d)
	if err != nil {
		t.Fatal(err)
	}
	// Exact malformed row/target shape previously dangerous through the
	// unvalidated standalone direct helper. The public entries validate first.
	d[0].KILLC02LC01Day.KILLC01Rows = [][]float64{{1}}
	d[0].KILLC02LC01Day.KILLC01Target = nil
	if got, err := KILLC02BuildMatrix(p, d); err == nil || !reflect.DeepEqual(got, KILLC02Matrix{}) {
		t.Fatal("malformed matrix input accepted")
	}
	if got, err := KILLC02Reconcile(p, d, w, m, KILLC02Tolerance{}); err == nil || !reflect.DeepEqual(got, KILLC02Result{}) {
		t.Fatal("malformed reconciliation accepted")
	}
}
