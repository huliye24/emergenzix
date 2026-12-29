package strategy

// KILLC02 independently reconciles observation residuals against the accepted
// LC01 date-weighted sufficient statistics. It never fits weights, calculates
// IC, loads data or selects an asset. The objective convention is explicitly
// nL = sum_t a_t * sum_{i=1}^{n_t} (X_{ti}w-y_{ti})^2, where the normalized
// date weights a_t sum to approximately one in binary64. nL is the name of
// this objective; no separate n or n_t division/multiplication is inferred.
import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"math/big"
	"reflect"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	KILLC02Scale            = "LC01_DATE_WEIGHTED_ROW_SSE_NL"
	KILLC02MaxDates         = 256
	KILLC02MaxFactors       = 64
	KILLC02MaxRows          = 4096    // total, not per-date
	KILLC02MaxWork          = 1 << 18 // small independent audit; not production Gram
	KILLC02MaxManifestBytes = 16 << 20
	KILLC02MaxTolerance     = 1e-8
)

var (
	KILLC02ErrInvalid  = errors.New("KILLC02 INVALID evidence")
	KILLC02ErrUnknown  = errors.New("KILLC02 UNKNOWN degenerate evidence")
	KILLC02ErrMismatch = errors.New("KILLC02 HOLD objective disagreement")
)

type KILLC02DateSupport struct {
	KILLC02Date   int64
	KILLC02RowIDs []string // exact frozen ordered row roster
}
type KILLC02Plan struct {
	KILLC02LC01Plan              KILLC01Plan // frozen purpose, cohort, dates, date weights and cutoff
	KILLC02NormalizationID       string      // immutable L2-column normalization protocol ID
	KILLC02FactorValueIDs        []string    // ordered normalized value/revision identities
	KILLC02TargetID              string
	KILLC02TargetNormalizationID string
	KILLC02RequireUnitTarget     bool
	KILLC02Support               []KILLC02DateSupport
}
type KILLC02Day struct {
	KILLC02LC01Day               KILLC01Day // ordered rows, factors and target
	KILLC02AvailableAt           int64      // same caller-frozen date clock as LC01
	KILLC02NormalizationID       string
	KILLC02FactorValueIDs        []string
	KILLC02TargetID              string
	KILLC02TargetNormalizationID string
	KILLC02RowIDs                []string
}
type KILLC02Weights struct {
	KILLC02FactorIDs             []string
	KILLC02FactorValueIDs        []string
	KILLC02NormalizationID       string
	KILLC02TargetID              string
	KILLC02TargetNormalizationID string
	KILLC02Values                []float64
}
type KILLC02Matrix struct {
	KILLC02CohortDigest [32]byte
	KILLC02LC01Stats    KILLC01Result
}
type KILLC02Tolerance struct {
	KILLC02Absolute float64
	KILLC02Relative float64
}
type KILLC02Result struct {
	KILLC02Scale                    string
	KILLC02CohortDigest             [32]byte
	KILLC02Purpose                  KILLC01Purpose
	KILLC02DateCount                int
	KILLC02TotalRows                int
	KILLC02RowsPerDate              []int
	KILLC02DateWeights              []float64
	KILLC02CoefficientWeights       KILLC02Weights
	KILLC02Q                        float64
	KILLC02UnitTarget               bool
	KILLC02WeakCrossSection         bool
	KILLC02DirectSSE                float64
	KILLC02MatrixRaw                float64
	KILLC02MatrixSSE                float64
	KILLC02Error                    float64
	KILLC02Tolerance                float64
	KILLC02TinyNegativeCancellation bool
}

func KILLC02Finite(x float64) bool { return !math.IsNaN(x) && !math.IsInf(x, 0) }
func KILLC02ID(s string) bool {
	if len(s) == 0 || len(s) > 128 || strings.TrimSpace(s) != s || !utf8.ValidString(s) {
		return false
	}
	for _, r := range s {
		if unicode.IsControl(r) || r == unicode.ReplacementChar {
			return false
		}
	}
	return true
}
func KILLC02IDs(ids []string, n int) bool {
	if len(ids) != n || n <= 0 || n > KILLC02MaxRows {
		return false
	}
	seen := make(map[string]bool, n)
	for _, id := range ids {
		if !KILLC02ID(id) || seen[id] {
			return false
		}
		seen[id] = true
	}
	return true
}
func KILLC02SameIDs(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// The binary64 values are lifted exactly into rational arithmetic for the
// small independent audit. Thus large-product cancellation cannot hide a
// finite residual, nor can a positive SSE silently underflow to zero.
func KILLC02Rat(x float64) *big.Rat { return new(big.Rat).SetFloat64(x) }
func KILLC02Float(r *big.Rat) (float64, error) {
	f, _ := r.Float64()
	if !KILLC02Finite(f) || (f == 0 && r.Sign() != 0) {
		return 0, KILLC02ErrInvalid
	}
	return f, nil
}

// Validate all identities, ordered support and work before the existing LC01
// aggregator allocates its statistics. No missing/constant target accepted.
func KILLC02Prepare(p KILLC02Plan, days []KILLC02Day) ([]KILLC01Day, []int, error) {
	l := p.KILLC02LC01Plan
	k, t := len(l.KILLC01FactorIDs), len(l.KILLC01EligibleDates)
	if k <= 0 || k > KILLC02MaxFactors || t <= 0 || t > KILLC02MaxDates ||
		len(days) != t || len(p.KILLC02Support) != t ||
		!KILLC02ID(l.KILLC01CohortID) || !KILLC02IDs(l.KILLC01FactorIDs, k) ||
		!KILLC02ID(p.KILLC02NormalizationID) || !KILLC02IDs(p.KILLC02FactorValueIDs, k) ||
		!KILLC02ID(p.KILLC02TargetID) || !KILLC02ID(p.KILLC02TargetNormalizationID) ||
		l.KILLC01AsOfDate <= 0 || !KILLC01PurposeValid(l.KILLC01Purpose) {
		return nil, nil, KILLC02ErrInvalid
	}
	if l.KILLC01WeightsMode == KILLC01WeightsEqualDate {
		if len(l.KILLC01DeclaredWeights) != 0 {
			return nil, nil, KILLC02ErrInvalid
		}
	} else if l.KILLC01WeightsMode == KILLC01WeightsDeclared {
		if len(l.KILLC01DeclaredWeights) != t {
			return nil, nil, KILLC02ErrInvalid
		}
		for _, v := range l.KILLC01DeclaredWeights {
			if !KILLC02Finite(v) || v < 0 {
				return nil, nil, KILLC02ErrInvalid
			}
		}
	} else {
		return nil, nil, KILLC02ErrInvalid
	}
	rowsTotal, work := 0, t*k*k
	if work > KILLC02MaxWork {
		return nil, nil, KILLC02ErrInvalid
	}
	// Bounds in this loop also bound arithmetic and allocations below.
	for i, d := range days {
		date := l.KILLC01EligibleDates[i]
		day := d.KILLC02LC01Day
		support := p.KILLC02Support[i]
		n := len(day.KILLC01Rows)
		if date <= 0 || date > l.KILLC01AsOfDate || (i > 0 && date <= l.KILLC01EligibleDates[i-1]) ||
			date != day.KILLC01Date || support.KILLC02Date != date || d.KILLC02AvailableAt < date || d.KILLC02AvailableAt > l.KILLC01AsOfDate ||
			day.KILLC01CohortID != l.KILLC01CohortID || !KILLC02SameIDs(day.KILLC01FactorIDs, l.KILLC01FactorIDs) ||
			d.KILLC02NormalizationID != p.KILLC02NormalizationID || !KILLC02SameIDs(d.KILLC02FactorValueIDs, p.KILLC02FactorValueIDs) ||
			d.KILLC02TargetID != p.KILLC02TargetID || d.KILLC02TargetNormalizationID != p.KILLC02TargetNormalizationID ||
			n > KILLC02MaxRows-rowsTotal {
			return nil, nil, KILLC02ErrInvalid
		}
		if n < 2 || len(day.KILLC01Target) == 0 {
			return nil, nil, KILLC02ErrUnknown
		}
		if len(day.KILLC01Target) != n || !KILLC02IDs(support.KILLC02RowIDs, n) || !KILLC02SameIDs(d.KILLC02RowIDs, support.KILLC02RowIDs) {
			return nil, nil, KILLC02ErrInvalid
		}
		delta := n*k*(k+1) + n*k + n
		if delta > KILLC02MaxWork-work {
			return nil, nil, KILLC02ErrInvalid
		}
		work += delta
		rowsTotal += n
		varied := false
		for j, row := range day.KILLC01Rows {
			if len(row) != k || !KILLC02Finite(day.KILLC01Target[j]) {
				return nil, nil, KILLC02ErrInvalid
			}
			if day.KILLC01Target[j] != day.KILLC01Target[0] {
				varied = true
			}
			for _, v := range row {
				if !KILLC02Finite(v) {
					return nil, nil, KILLC02ErrInvalid
				}
			}
		}
		if !varied {
			return nil, nil, KILLC02ErrUnknown
		}
	}
	raw := make([]KILLC01Day, t)
	counts := make([]int, t)
	for i, d := range days {
		raw[i] = d.KILLC02LC01Day
		counts[i] = len(raw[i].KILLC01Rows)
	}
	return raw, counts, nil
}

// Construct matrix receipt by reusing LC01, not a second Gram implementation.
// The separate digest binds raw normalized values, target, exact row/date
// identities, availability and frozen weighting/purpose, not merely C/r/q.
func KILLC02BuildMatrix(p KILLC02Plan, days []KILLC02Day) (KILLC02Matrix, error) {
	raw, _, err := KILLC02Prepare(p, days)
	if err != nil {
		return KILLC02Matrix{}, err
	}
	stats, err := KILLC01AggregateRows(p.KILLC02LC01Plan, raw)
	if err != nil {
		if errors.Is(err, KILLC01ErrUnknown) {
			return KILLC02Matrix{}, fmt.Errorf("%w: %v", KILLC02ErrUnknown, err)
		}
		return KILLC02Matrix{}, fmt.Errorf("%w: %v", KILLC02ErrInvalid, err)
	}
	if p.KILLC02RequireUnitTarget && !stats.KILLC01UnitTarget {
		return KILLC02Matrix{}, KILLC02ErrInvalid
	}
	if p.KILLC02LC01Plan.KILLC01WeightsMode == KILLC01WeightsDeclared {
		for i, v := range p.KILLC02LC01Plan.KILLC01DeclaredWeights {
			if v > 0 && stats.KILLC01Weights[i] == 0 {
				return KILLC02Matrix{}, KILLC02ErrInvalid
			}
		}
	}
	b, err := json.Marshal(struct {
		Domain string
		Plan   KILLC02Plan
		Days   []KILLC02Day
	}{
		"KILLC02/frozen-cohort/v1", p, days,
	})
	if err != nil || len(b) > KILLC02MaxManifestBytes {
		return KILLC02Matrix{}, KILLC02ErrInvalid
	}
	return KILLC02Matrix{KILLC02CohortDigest: sha256.Sum256(b), KILLC02LC01Stats: stats}, nil
}

func KILLC02SameStats(a, b KILLC01Result) bool {
	// DeepEqual checks all identities, support/dimensions, metadata, digest
	// and finite values; additionally pin IEEE-754 signed-zero representations.
	if !reflect.DeepEqual(a, b) {
		return false
	}
	if math.Float64bits(a.KILLC01Q) != math.Float64bits(b.KILLC01Q) {
		return false
	}
	for i, v := range a.KILLC01Weights {
		if math.Float64bits(v) != math.Float64bits(b.KILLC01Weights[i]) {
			return false
		}
	}
	for i, v := range a.KILLC01R {
		if math.Float64bits(v) != math.Float64bits(b.KILLC01R[i]) {
			return false
		}
	}
	for i, row := range a.KILLC01C {
		for j, v := range row {
			if math.Float64bits(v) != math.Float64bits(b.KILLC01C[i][j]) {
				return false
			}
		}
	}
	return true
}

// Exact rational quadratic evaluation of supplied binary64 coefficients.
// This handles cancellation without multiplying values into +/-Inf.
func KILLC02QuadraticRat(weights []float64, C [][]float64, r []float64, q float64) (*big.Rat, error) {
	k := len(weights)
	if k <= 0 || k > KILLC02MaxFactors || len(C) != k || len(r) != k || !KILLC02Finite(q) || q < 0 {
		return nil, KILLC02ErrInvalid
	}
	for i, row := range C {
		if len(row) != k || !KILLC02Finite(weights[i]) || !KILLC02Finite(r[i]) {
			return nil, KILLC02ErrInvalid
		}
		for _, v := range row {
			if !KILLC02Finite(v) {
				return nil, KILLC02ErrInvalid
			}
		}
	}
	for i := range C {
		for j := i + 1; j < k; j++ {
			if C[i][j] != C[j][i] {
				return nil, KILLC02ErrInvalid
			}
		}
	}
	w := make([]*big.Rat, k)
	for i, v := range weights {
		w[i] = KILLC02Rat(v)
	}
	loss := KILLC02Rat(q)
	for i := range w {
		for j := range w {
			term := new(big.Rat).Mul(w[i], KILLC02Rat(C[i][j]))
			term.Mul(term, w[j])
			loss.Add(loss, term)
		}
		term := new(big.Rat).Mul(w[i], KILLC02Rat(r[i]))
		term.Mul(term, big.NewRat(2, 1))
		loss.Sub(loss, term)
	}
	return loss, nil
}

// Compatibility wrapper: a matrix-only algebraic objective is NOT a
// cohort-verified prediction loss. No tolerance is admissible here because
// no independent row evidence exists. Negative output is invalid.
func KILLC02QuadraticLoss(weights []float64, C [][]float64, r []float64, q float64) (float64, error) {
	loss, err := KILLC02QuadraticRat(weights, C, r, q)
	if err != nil {
		return 0, err
	}
	if loss.Sign() < 0 {
		return 0, KILLC02ErrInvalid
	}
	return KILLC02Float(loss)
}

// Explicitly distinguished legacy normal-equation residual, not observation
// SSE: sum_i (Cw-r)_i^2. Retain old exported wrapper for source compatibility.
func KILLC02NormalEquationResidualSumSquared(weights []float64, C [][]float64, r []float64) (float64, error) {
	k := len(weights)
	if k <= 0 || k > KILLC02MaxFactors || len(C) != k || len(r) != k {
		return 0, KILLC02ErrInvalid
	}
	for i, row := range C {
		if len(row) != k || !KILLC02Finite(weights[i]) || !KILLC02Finite(r[i]) {
			return 0, KILLC02ErrInvalid
		}
		for _, v := range row {
			if !KILLC02Finite(v) {
				return 0, KILLC02ErrInvalid
			}
		}
	}
	total := new(big.Rat)
	for i, row := range C {
		res := new(big.Rat).Neg(KILLC02Rat(r[i]))
		for j, v := range row {
			res.Add(res, new(big.Rat).Mul(KILLC02Rat(v), KILLC02Rat(weights[j])))
		}
		total.Add(total, new(big.Rat).Mul(res, res))
	}
	return KILLC02Float(total)
}
func KILLC02ResidualSumSquared(weights []float64, C [][]float64, r []float64) (float64, error) {
	return KILLC02NormalEquationResidualSumSquared(weights, C, r)
}
func KILLC02RowWiseIdentity(n int) [][]float64 {
	if n <= 0 || n > KILLC02MaxFactors {
		return nil
	}
	mat := make([][]float64, n)
	for i := range mat {
		mat[i] = make([]float64, n)
		mat[i][i] = 1
	}
	return mat
}

func KILLC02Direct(days []KILLC02Day, dateWeights, weights []float64) *big.Rat {
	w := make([]*big.Rat, len(weights))
	for i, v := range weights {
		w[i] = KILLC02Rat(v)
	}
	total := new(big.Rat)
	for t, d := range days {
		sse := new(big.Rat)
		for i, row := range d.KILLC02LC01Day.KILLC01Rows {
			res := new(big.Rat).Neg(KILLC02Rat(d.KILLC02LC01Day.KILLC01Target[i]))
			for j, v := range row {
				res.Add(res, new(big.Rat).Mul(KILLC02Rat(v), w[j]))
			}
			sse.Add(sse, new(big.Rat).Mul(res, res))
		}
		total.Add(total, new(big.Rat).Mul(sse, KILLC02Rat(dateWeights[t])))
	}
	return total
}

// Reconcile fails closed with no partially valid result unless the supplied
// matrix is an exact LC01 receipt for this same independently supplied cohort.
// Tolerance is abs+rel*max(|direct|,|matrix|), deliberately NOT scaled by large
// cancelling operands: meaningful loss disagreement must not be hidden.
func KILLC02Reconcile(p KILLC02Plan, days []KILLC02Day, weights KILLC02Weights, m KILLC02Matrix, tol KILLC02Tolerance) (KILLC02Result, error) {
	ar, rr := tol.KILLC02Absolute, tol.KILLC02Relative
	if !KILLC02Finite(ar) || !KILLC02Finite(rr) || ar < 0 || rr < 0 || ar > KILLC02MaxTolerance || rr > KILLC02MaxTolerance ||
		len(weights.KILLC02FactorIDs) <= 0 || len(weights.KILLC02FactorIDs) > KILLC02MaxFactors ||
		!KILLC02IDs(weights.KILLC02FactorIDs, len(weights.KILLC02FactorIDs)) ||
		!KILLC02IDs(weights.KILLC02FactorValueIDs, len(weights.KILLC02FactorIDs)) ||
		!KILLC02ID(weights.KILLC02NormalizationID) || !KILLC02ID(weights.KILLC02TargetID) || !KILLC02ID(weights.KILLC02TargetNormalizationID) ||
		!KILLC02SameIDs(weights.KILLC02FactorIDs, p.KILLC02LC01Plan.KILLC01FactorIDs) ||
		!KILLC02SameIDs(weights.KILLC02FactorValueIDs, p.KILLC02FactorValueIDs) ||
		weights.KILLC02NormalizationID != p.KILLC02NormalizationID ||
		weights.KILLC02TargetID != p.KILLC02TargetID ||
		weights.KILLC02TargetNormalizationID != p.KILLC02TargetNormalizationID ||
		len(weights.KILLC02Values) != len(weights.KILLC02FactorIDs) {
		return KILLC02Result{}, KILLC02ErrInvalid
	}
	for _, v := range weights.KILLC02Values {
		if !KILLC02Finite(v) {
			return KILLC02Result{}, KILLC02ErrInvalid
		}
	}
	expected, err := KILLC02BuildMatrix(p, days)
	if err != nil {
		return KILLC02Result{}, err
	}
	if expected.KILLC02CohortDigest != m.KILLC02CohortDigest || !KILLC02SameStats(expected.KILLC02LC01Stats, m.KILLC02LC01Stats) {
		return KILLC02Result{}, KILLC02ErrMismatch
	}
	stats := expected.KILLC02LC01Stats
	direct, err := KILLC02Float(KILLC02Direct(days, stats.KILLC01Weights, weights.KILLC02Values))
	if err != nil {
		return KILLC02Result{}, err
	}
	matrixRat, err := KILLC02QuadraticRat(weights.KILLC02Values, stats.KILLC01C, stats.KILLC01R, stats.KILLC01Q)
	if err != nil {
		return KILLC02Result{}, err
	}
	matrix, err := KILLC02Float(matrixRat)
	if err != nil {
		return KILLC02Result{}, err
	}
	limit := ar + rr*math.Max(math.Abs(matrix), direct)
	delta := math.Abs(matrix - direct)
	if !KILLC02Finite(limit) || !KILLC02Finite(delta) || matrix < -limit || delta > limit {
		return KILLC02Result{}, fmt.Errorf("%w: direct=%g matrix=%g error=%g tolerance=%g", KILLC02ErrMismatch, direct, matrix, delta, limit)
	}
	// Copy the exact applied coefficient roster separately from the matrix
	// receipt because the same frozen matrix may be evaluated at many w.
	weights.KILLC02FactorIDs = append([]string(nil), weights.KILLC02FactorIDs...)
	weights.KILLC02FactorValueIDs = append([]string(nil), weights.KILLC02FactorValueIDs...)
	weights.KILLC02Values = append([]float64(nil), weights.KILLC02Values...)
	out := KILLC02Result{
		KILLC02CoefficientWeights: weights,
		KILLC02Scale:              KILLC02Scale, KILLC02CohortDigest: expected.KILLC02CohortDigest, KILLC02Purpose: stats.KILLC01Purpose,
		KILLC02DateCount: len(days), KILLC02DateWeights: append([]float64(nil), stats.KILLC01Weights...),
		KILLC02Q: stats.KILLC01Q, KILLC02UnitTarget: stats.KILLC01UnitTarget, KILLC02WeakCrossSection: stats.KILLC01WeakCrossSection,
		KILLC02DirectSSE: direct, KILLC02MatrixRaw: matrix, KILLC02MatrixSSE: matrix, KILLC02Error: delta, KILLC02Tolerance: limit,
	}
	if matrix < 0 {
		out.KILLC02TinyNegativeCancellation = true
		out.KILLC02MatrixSSE = 0
	}
	for _, d := range days {
		n := len(d.KILLC02LC01Day.KILLC01Rows)
		out.KILLC02RowsPerDate = append(out.KILLC02RowsPerDate, n)
		out.KILLC02TotalRows += n
	}
	return out, nil
}
