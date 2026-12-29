package strategy

import (
	"errors"
	"math"
	"math/big"
	"reflect"
	"testing"
)

func KILCG01Reference(x []float64) []float64 {
	// Independent rational mean and Euclidean norm; values are exact rationals,
	// not integer coefficients or the implementation's implicit scale.
	mean := new(big.Rat)
	values := make([]*big.Rat, len(x))
	for i, v := range x {
		values[i] = new(big.Rat).SetFloat64(v)
		mean.Add(mean, values[i])
	}
	mean.Quo(mean, big.NewRat(int64(len(x)), 1))
	norm := new(big.Rat)
	for _, v := range values {
		v.Sub(v, mean)
		norm.Add(norm, new(big.Rat).Mul(v, v))
	}
	d := new(big.Float).SetPrec(8192).SetRat(norm)
	d.Sqrt(d)
	out := make([]float64, len(x))
	for i, v := range values {
		f := new(big.Float).SetPrec(8192).SetRat(v)
		f.Quo(f, d)
		out[i], _ = f.Float64()
	}
	return out
}
func KILCG01AssertReference(t *testing.T, x []float64) {
	t.Helper()
	before := append([]float64(nil), x...)
	u, e := KILCG01CenteredUnitVector(x)
	if e != nil {
		t.Fatalf("finite distinct fixture rejected: %v", e)
	}
	if !reflect.DeepEqual(x, before) {
		t.Fatal("input mutated")
	}
	w := KILCG01Reference(x)
	var sum, norm float64
	for i, v := range u {
		// Relative one-ULP neighborhood including exact subnormals and +/-zero.
		ulp := math.Abs(math.Nextafter(w[i], math.Inf(1)) - w[i])
		if math.Abs(v-w[i]) > ulp || math.IsNaN(v) || math.IsInf(v, 0) {
			t.Fatalf("reference mismatch at %d: got %.17g want %.17g (ULP %.17g)", i, v, w[i], ulp)
		}
		if w[i] != 0 && v == 0 {
			t.Fatalf("representable residual erased at %d", i)
		}
		sum += v
		norm += v * v
	}
	if math.Abs(sum) > KILCG01Tolerance || math.Abs(math.Sqrt(norm)-1) > KILCG01Tolerance {
		t.Fatalf("not centered unit %g %g", sum, norm)
	}
}
func TestKILCG01ReferenceBoundary(t *testing.T) {
	m := math.MaxFloat64
	s := math.SmallestNonzeroFloat64
	for _, tc := range []struct {
		name string
		x    []float64
	}{
		{"basic", []float64{1, 2, 3}},
		{"negative translated", []float64{-3, -2, -1}},
		{"sign reversal", []float64{-1, -2, -3}},
		{"max mixed", []float64{m, -m}},
		{"max same sign", []float64{m, m, math.Nextafter(m, 0)}},
		{"max negative", []float64{-m, -m, math.Nextafter(-m, 0)}},
		{"mixed sign and tiny", []float64{m, -m, 1, s, 0}},
		{"large cancellation", []float64{m, m, -m, -m, 1, -1}},
		{"subnormal", []float64{s, 2 * s, 3 * s, 4 * s}},
		{"subnormal signs", []float64{-s, s, 0}},
		{"mixed magnitudes representable residual", []float64{m, -m, 1e-15, 1, 0}},
		{"adjacent high", []float64{math.Ldexp(1, 1000), math.Nextafter(math.Ldexp(1, 1000), math.Inf(1))}},
	} {
		t.Run(tc.name, func(t *testing.T) { KILCG01AssertReference(t, tc.x) })
	}
}
func TestKILCG01Invariances(t *testing.T) {
	base := []float64{1, 2, 3, 6}
	u, e := KILCG01CenteredUnitVector(base)
	if e != nil {
		t.Fatal(e)
	}
	for _, tc := range []struct {
		x    []float64
		sign float64
	}{
		{[]float64{-19, -18, -17, -14}, 1},
		{[]float64{2, 4, 6, 12}, 1},
		{[]float64{-1, -2, -3, -6}, -1},
	} {
		v, e := KILCG01CenteredUnitVector(tc.x)
		if e != nil {
			t.Fatal(e)
		}
		for i := range u {
			if math.Abs(v[i]-tc.sign*u[i]) > 1e-15 {
				t.Fatalf("invariance failed: %v %v", u, v)
			}
		}
	}
}
func TestKILCG01InvalidUnknown(t *testing.T) {
	for _, tc := range []struct {
		x    []float64
		want error
	}{
		{nil, KILCG01ErrUnknown}, {[]float64{42}, KILCG01ErrUnknown}, {[]float64{2, 2}, KILCG01ErrUnknown},
		{[]float64{0, math.Copysign(0, -1)}, KILCG01ErrUnknown},
		{[]float64{1, math.NaN()}, KILCG01ErrInvalid}, {[]float64{1, math.Inf(1)}, KILCG01ErrInvalid},
		{make([]float64, KILCG01MaxRows+1), KILCG01ErrInvalid},
	} {
		if u, e := KILCG01CenteredUnitVector(tc.x); u != nil || !errors.Is(e, tc.want) {
			t.Fatalf("expected nil/%v got %v/%v", tc.want, u, e)
		}
	}
}
func KILCG01Fixture() KILCG01Request {
	return KILCG01Request{CohortID: "cohort", DatasetVersion: "data-v1", EvaluatorID: "pearson", EvaluatorVersion: "eval-v1", Rows: []KILCG01Row{{"row-z", true, 1}, {"row-a", true, 2}, {"row-m", true, 3}}}
}
func TestKILCG01Manifest(t *testing.T) {
	p := KILCG01Fixture()
	first, e := KILCG01NormalizeCohort(p)
	if e != nil {
		t.Fatal(e)
	}
	if !reflect.DeepEqual(first.RowIDs, []string{"row-z", "row-a", "row-m"}) || len(first.ReceiptSHA256) != 64 {
		t.Fatal("missing manifest")
	}
	second, e := KILCG01NormalizeCohort(p)
	if e != nil || !reflect.DeepEqual(first, second) {
		t.Fatal("non-deterministic")
	}
	changed := []func(*KILCG01Request){
		func(p *KILCG01Request) { p.CohortID = "different" },
		func(p *KILCG01Request) { p.DatasetVersion = "data-v2" },
		func(p *KILCG01Request) { p.EvaluatorID = "other" },
		func(p *KILCG01Request) { p.EvaluatorVersion = "eval-v2" },
		func(p *KILCG01Request) { p.Rows[0].ID = "other" },
		func(p *KILCG01Request) { p.Rows[0], p.Rows[1] = p.Rows[1], p.Rows[0] },
		func(p *KILCG01Request) { p.Rows[0].Value = 4 },
	}
	for _, edit := range changed {
		q := KILCG01Fixture()
		edit(&q)
		r, e := KILCG01NormalizeCohort(q)
		if e != nil || r.ReceiptSHA256 == first.ReceiptSHA256 {
			t.Fatal("manifest identity lost")
		}
	}
	p.Rows[0].ID = "mutated"
	p.Rows[0].Value = 100
	if first.RowIDs[0] != "row-z" || !reflect.DeepEqual(first.Unit, second.Unit) {
		t.Fatal("result aliases caller")
	}
	first.RowIDs[0] = "x"
	first.Unit[0] = 99
	if second.RowIDs[0] != "row-z" || second.Unit[0] == 99 {
		t.Fatal("separate results alias")
	}
}
func TestKILCG01ManifestRejections(t *testing.T) {
	for _, tc := range []struct {
		edit func(*KILCG01Request)
		want error
	}{
		{func(p *KILCG01Request) { p.Rows[1].Present = false }, KILCG01ErrUnknown},
		{func(p *KILCG01Request) { p.Rows[1].Present = false; p.Rows[1].Value = math.NaN() }, KILCG01ErrUnknown},
		{func(p *KILCG01Request) { p.Rows[1].ID = p.Rows[0].ID }, KILCG01ErrInvalid},
		{func(p *KILCG01Request) { p.Rows[1].ID = "" }, KILCG01ErrInvalid},
		{func(p *KILCG01Request) { p.EvaluatorVersion = "" }, KILCG01ErrInvalid},
		{func(p *KILCG01Request) { p.DatasetVersion = "" }, KILCG01ErrInvalid},
		{func(p *KILCG01Request) { p.CohortID = "" }, KILCG01ErrInvalid},
		{func(p *KILCG01Request) { p.Rows[1].Value = math.Inf(-1) }, KILCG01ErrInvalid},
	} {
		p := KILCG01Fixture()
		tc.edit(&p)
		r, e := KILCG01NormalizeCohort(p)
		if !reflect.DeepEqual(r, KILCG01Result{}) || !errors.Is(e, tc.want) {
			t.Fatalf("partial result/incorrect error: %+v %v", r, e)
		}
	}
}
func TestKILCG01RedRegression(t *testing.T) {
	cases := [][]float64{{-3, -2, -1}, {math.MaxFloat64, math.MaxFloat64, math.Nextafter(math.MaxFloat64, 0)}}
	for _, x := range cases {
		u, e := KILCG01CenteredUnitVector(x)
		if e != nil {
			t.Errorf("finite distinct vector rejected: %v", e)
			continue
		}
		for i := 1; i < len(x); i++ {
			if x[i] > x[i-1] && !(u[i] > u[i-1]) || x[i] < x[i-1] && !(u[i] < u[i-1]) {
				t.Errorf("normalization reversed order: %v", u)
			}
		}
	}
}

// At the binary64 zero/min-subnormal midpoint, even 256-bit division
// loses the perturbation: exact rational centered numerator is necessary.
func TestKILCG01SubnormalMidpoint(t *testing.T) {
	m, a, s := math.Ldexp(1, 1023), math.Ldexp(1, -51), math.SmallestNonzeroFloat64
	x := []float64{m, m, -m, -m, a, -a, -s}
	KILCG01AssertReference(t, x)
	u, e := KILCG01CenteredUnitVector(x)
	if e != nil || u[4] != s || u[5] != 0 {
		t.Fatalf("midpoint: %v %v", u, e)
	}
}
