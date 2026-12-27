// KILLC01 aggregates per-date normalized factor-pool sufficient statistics into
// the KIL-POOL quadratic objective nL(w) = w^T C w - 2 r^T w + q. It is an
// offline KIL research primitive and performs no filesystem, network, clock,
// market, account, model or command access.
//
// For one date t with N_t matched assets and K normalized L2 factor columns
// X_t, and target y_t:
//
//	C_t = X_t^T X_t, r_t = X_t^T y_t, q_t = y_t^T y_t
//
// Equal-date weighting is a_t = 1/T; declared nonnegative date weights are
// normalized to sum to 1. The aggregate is
//
//	C = sum_t a_t C_t, r = sum_t a_t r_t, q = sum_t a_t q_t
//
// so dates are weighted by date weight, never by N_t. q is 1 only when every
// date's target is verified unit L2 norm; q is never forced or clamped to 1.
// Cross-sections with one asset are UNKNOWN/degenerate, and any date with two
// assets is reported through KILLC01WeakCrossSection.
package strategy

import (
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"strings"
)

const (
	// KILLC01MaxDates, KILLC01MaxFactors and KILLC01MaxAssetsPerDate bound
	// dimensions before any allocation or reduction.
	KILLC01MaxDates         = 4096
	KILLC01MaxFactors       = 512
	KILLC01MaxAssetsPerDate = 200000

	// KILLC01MaxWork bounds the estimated arithmetic work (per-date C/r/q
	// products plus aggregation) for one call.
	KILLC01MaxWork = 1 << 26

	// KILLC01Tolerance is the absolute tolerance used for unit L2 factor
	// columns, unit target verification, symmetry and Cauchy checks.
	KILLC01Tolerance = 1e-9
)

var (
	KILLC01ErrInvalid   = errors.New("KILLC01: INVALID evidence")
	KILLC01ErrUnknown   = errors.New("KILLC01: UNKNOWN degenerate evidence")
	KILLC01ErrCoverage  = errors.New("KILLC01: missing or extra eligible date")
	KILLC01ErrLookahead = errors.New("KILLC01: look-ahead date")
	KILLC01ErrCohort    = errors.New("KILLC01: stale or mismatched cohort")
	KILLC01ErrSupport   = errors.New("KILLC01: differing factor support")
	KILLC01ErrCap       = errors.New("KILLC01: dimensional or work cap exceeded")
)

// KILLC01Purpose declares whether the aggregation supports fitting or a frozen
// evaluation. It is recorded in the result and digest; evaluation statistics
// are never silently reused as fit evidence.
type KILLC01Purpose uint8

const (
	KILLC01PurposeUnspecified KILLC01Purpose = iota
	KILLC01PurposeFit
	KILLC01PurposeEvaluation
)

// KILLC01PurposeValid reports whether p is a supported purpose.
func KILLC01PurposeValid(p KILLC01Purpose) bool {
	return p == KILLC01PurposeFit || p == KILLC01PurposeEvaluation
}

// KILLC01WeightsMode selects fixed equal-date weights or caller-declared
// nonnegative date weights.
type KILLC01WeightsMode uint8

const (
	KILLC01WeightsUnspecified KILLC01WeightsMode = iota
	KILLC01WeightsEqualDate
	KILLC01WeightsDeclared
)

// KILLC01Plan is the explicit caller contract for date coverage, cohort,
// factor support, availability cutoff and date weighting. Slices are copied
// and never retained or mutated.
type KILLC01Plan struct {
	KILLC01CohortID        string
	KILLC01FactorIDs       []string
	KILLC01EligibleDates   []int64
	KILLC01AsOfDate        int64
	KILLC01Purpose         KILLC01Purpose
	KILLC01WeightsMode     KILLC01WeightsMode
	KILLC01DeclaredWeights []float64
}

// KILLC01Day is one date of complete matched-cohort raw evidence. Rows is
// N assets x K normalized L2 factor columns; Target is the N target values.
type KILLC01Day struct {
	KILLC01CohortID  string
	KILLC01Date      int64
	KILLC01FactorIDs []string
	KILLC01Rows      [][]float64
	KILLC01Target    []float64
}

// KILLC01SummaryDay is one date of caller-supplied, validated sufficient
// statistics. Assets records the matched cross-section size so n=1/n=2 rules
// apply identically to the summary path.
type KILLC01SummaryDay struct {
	KILLC01CohortID  string
	KILLC01Date      int64
	KILLC01FactorIDs []string
	KILLC01Assets    int
	KILLC01C         [][]float64
	KILLC01R         []float64
	KILLC01Q         float64
}

// KILLC01Result is the aggregated sufficient-statistic objective. All slices
// are fresh copies owned by the result.
type KILLC01Result struct {
	KILLC01C                [][]float64
	KILLC01R                []float64
	KILLC01Q                float64
	KILLC01Dates            int
	KILLC01Factors          int
	KILLC01Purpose          KILLC01Purpose
	KILLC01CohortID         string
	KILLC01FactorIDs        []string
	KILLC01Weights          []float64
	KILLC01MinAssets        int
	KILLC01MaxAssets        int
	KILLC01WeakCrossSection bool
	KILLC01UnitTarget       bool
	KILLC01Digest           [32]byte
}

// KILLC01Add performs one Neumaier compensated-summation step.
func KILLC01Add(sum, comp, value float64) (float64, float64) {
	t := sum + value
	if math.Abs(sum) >= math.Abs(value) {
		comp += (sum - t) + value
	} else {
		comp += (value - t) + sum
	}
	return t, comp
}

// KILLC01WriteString writes a canonical length-prefixed string.
func KILLC01WriteString(h interface{ Write([]byte) (int, error) }, s string) {
	var buf [8]byte
	binary.LittleEndian.PutUint64(buf[:], uint64(len(s)))
	_, _ = h.Write(buf[:])
	_, _ = h.Write([]byte(s))
}

// KILLC01WriteFloat writes IEEE-754 bits in little-endian order.
func KILLC01WriteFloat(h interface{ Write([]byte) (int, error) }, v float64) {
	var buf [8]byte
	binary.LittleEndian.PutUint64(buf[:], math.Float64bits(v))
	_, _ = h.Write(buf[:])
}

func KILLC01killc01Finite(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}

func KILLC01killc01FactorsEqual(a, b []string) bool {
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

// killc01Prepare validates the plan and returns copied factor IDs, dates and
// effective normalized date weights (summing to 1).
func KILLC01killc01Prepare(plan KILLC01Plan) (factorIDs []string, dates []int64, weights []float64, err error) {
	if strings.TrimSpace(plan.KILLC01CohortID) == "" {
		return nil, nil, nil, fmt.Errorf("%w: empty cohort identity", KILLC01ErrInvalid)
	}
	if !KILLC01PurposeValid(plan.KILLC01Purpose) {
		return nil, nil, nil, fmt.Errorf("%w: purpose", KILLC01ErrInvalid)
	}
	k := len(plan.KILLC01FactorIDs)
	if k <= 0 {
		return nil, nil, nil, fmt.Errorf("%w: no factors", KILLC01ErrInvalid)
	}
	if k > KILLC01MaxFactors {
		return nil, nil, nil, fmt.Errorf("%w: factors=%d cap=%d", KILLC01ErrCap, k, KILLC01MaxFactors)
	}
	seen := make(map[string]struct{}, k)
	factorIDs = make([]string, k)
	for i, id := range plan.KILLC01FactorIDs {
		if strings.TrimSpace(id) == "" {
			return nil, nil, nil, fmt.Errorf("%w: empty factor id at %d", KILLC01ErrInvalid, i)
		}
		if _, dup := seen[id]; dup {
			return nil, nil, nil, fmt.Errorf("%w: duplicate factor id %q", KILLC01ErrInvalid, id)
		}
		seen[id] = struct{}{}
		factorIDs[i] = id
	}
	t := len(plan.KILLC01EligibleDates)
	if t <= 0 {
		return nil, nil, nil, fmt.Errorf("%w: no eligible dates", KILLC01ErrCoverage)
	}
	if t > KILLC01MaxDates {
		return nil, nil, nil, fmt.Errorf("%w: dates=%d cap=%d", KILLC01ErrCap, t, KILLC01MaxDates)
	}
	dates = make([]int64, t)
	for i, d := range plan.KILLC01EligibleDates {
		if i > 0 && d <= plan.KILLC01EligibleDates[i-1] {
			return nil, nil, nil, fmt.Errorf("%w: eligible dates must be strictly increasing", KILLC01ErrInvalid)
		}
		if d > plan.KILLC01AsOfDate {
			return nil, nil, nil, fmt.Errorf("%w: eligible date %d exceeds as-of %d", KILLC01ErrLookahead, d, plan.KILLC01AsOfDate)
		}
		dates[i] = d
	}
	if int64(t)*int64(k)*int64(k) > KILLC01MaxWork {
		return nil, nil, nil, fmt.Errorf("%w: summary work exceeds cap", KILLC01ErrCap)
	}
	weights = make([]float64, t)
	switch plan.KILLC01WeightsMode {
	case KILLC01WeightsEqualDate:
		if len(plan.KILLC01DeclaredWeights) != 0 {
			return nil, nil, nil, fmt.Errorf("%w: declared weights supplied in equal-date mode", KILLC01ErrInvalid)
		}
		for i := range weights {
			weights[i] = 1 / float64(t)
		}
	case KILLC01WeightsDeclared:
		if len(plan.KILLC01DeclaredWeights) != t {
			return nil, nil, nil, fmt.Errorf("%w: declared weights len=%d want %d", KILLC01ErrInvalid, len(plan.KILLC01DeclaredWeights), t)
		}
		sum, comp := 0.0, 0.0
		for i, w := range plan.KILLC01DeclaredWeights {
			if !KILLC01killc01Finite(w) || w < 0 {
				return nil, nil, nil, fmt.Errorf("%w: weight[%d]=%g must be finite and nonnegative", KILLC01ErrInvalid, i, w)
			}
			sum, comp = KILLC01Add(sum, comp, w)
		}
		sum += comp
		if !(sum > 0) || !KILLC01killc01Finite(sum) {
			return nil, nil, nil, fmt.Errorf("%w: declared weights sum must be positive and finite", KILLC01ErrInvalid)
		}
		normSum, normComp := 0.0, 0.0
		for i, w := range plan.KILLC01DeclaredWeights {
			a := w / sum
			if !KILLC01killc01Finite(a) {
				return nil, nil, nil, fmt.Errorf("%w: normalized weight[%d]", KILLC01ErrInvalid, i)
			}
			weights[i] = a
			normSum, normComp = KILLC01Add(normSum, normComp, a)
		}
		normSum += normComp
		if math.Abs(normSum-1) > 1e-12 {
			return nil, nil, nil, fmt.Errorf("%w: normalized weights sum=%g", KILLC01ErrInvalid, normSum)
		}
	default:
		return nil, nil, nil, fmt.Errorf("%w: weights mode", KILLC01ErrInvalid)
	}
	return factorIDs, dates, weights, nil
}

// killc01AllocMatrix returns a fresh K x K matrix.
func KILLC01killc01AllocMatrix(k int) [][]float64 {
	m := make([][]float64, k)
	for i := range m {
		m[i] = make([]float64, k)
	}
	return m
}

func KILLC01killc01ValidateDayHeader(plan KILLC01Plan, factorIDs []string, date int64, cohort string, dayFactorIDs []string) error {
	if cohort != plan.KILLC01CohortID {
		return fmt.Errorf("%w: day cohort %q want %q", KILLC01ErrCohort, cohort, plan.KILLC01CohortID)
	}
	if date > plan.KILLC01AsOfDate {
		return fmt.Errorf("%w: day date %d exceeds as-of %d", KILLC01ErrLookahead, date, plan.KILLC01AsOfDate)
	}
	if !KILLC01killc01FactorsEqual(dayFactorIDs, factorIDs) {
		return fmt.Errorf("%w: day factor support differs", KILLC01ErrSupport)
	}
	return nil
}

// killc01Digest computes the stable digest of the plan identity, effective
// weights and aggregated result.
func KILLC01killc01Digest(plan KILLC01Plan, dates []int64, weights []float64, res *KILLC01Result) [32]byte {
	h := sha256.New()
	_, _ = h.Write([]byte("KILLC01\x00v1\x00"))
	KILLC01WriteString(h, plan.KILLC01CohortID)
	_, _ = h.Write([]byte{byte(plan.KILLC01Purpose)})
	_, _ = h.Write([]byte{byte(plan.KILLC01WeightsMode)})
	for _, id := range res.KILLC01FactorIDs {
		KILLC01WriteString(h, id)
	}
	var buf [8]byte
	binary.LittleEndian.PutUint64(buf[:], uint64(len(dates)))
	_, _ = h.Write(buf[:])
	for i, d := range dates {
		binary.LittleEndian.PutUint64(buf[:], uint64(d))
		_, _ = h.Write(buf[:])
		KILLC01WriteFloat(h, weights[i])
	}
	KILLC01WriteFloat(h, res.KILLC01Q)
	for i := range res.KILLC01C {
		for j := range res.KILLC01C[i] {
			KILLC01WriteFloat(h, res.KILLC01C[i][j])
		}
	}
	for _, v := range res.KILLC01R {
		KILLC01WriteFloat(h, v)
	}
	if res.KILLC01WeakCrossSection {
		_, _ = h.Write([]byte{1})
	} else {
		_, _ = h.Write([]byte{0})
	}
	if res.KILLC01UnitTarget {
		_, _ = h.Write([]byte{1})
	} else {
		_, _ = h.Write([]byte{0})
	}
	binary.LittleEndian.PutUint64(buf[:], uint64(res.KILLC01MinAssets))
	_, _ = h.Write(buf[:])
	binary.LittleEndian.PutUint64(buf[:], uint64(res.KILLC01MaxAssets))
	_, _ = h.Write(buf[:])
	var out [32]byte
	copy(out[:], h.Sum(nil))
	return out
}

// killc01Accumulate adds a_t * (cT,rT,qT) into the compensated accumulators.
func KILLC01killc01Accumulate(a float64, cT [][]float64, rT []float64, qT float64, cAcc, cComp [][]float64, rAcc, rComp []float64, qAcc, qComp float64) (float64, float64, error) {
	k := len(rT)
	for i := 0; i < k; i++ {
		term := a * rT[i]
		if !KILLC01killc01Finite(term) {
			return 0, 0, fmt.Errorf("%w: weighted r term", KILLC01ErrInvalid)
		}
		rAcc[i], rComp[i] = KILLC01Add(rAcc[i], rComp[i], term)
		for j := 0; j < k; j++ {
			term := a * cT[i][j]
			if !KILLC01killc01Finite(term) {
				return 0, 0, fmt.Errorf("%w: weighted C term", KILLC01ErrInvalid)
			}
			cAcc[i][j], cComp[i][j] = KILLC01Add(cAcc[i][j], cComp[i][j], term)
		}
	}
	term := a * qT
	if !KILLC01killc01Finite(term) {
		return 0, 0, fmt.Errorf("%w: weighted q term", KILLC01ErrInvalid)
	}
	qAcc, qComp = KILLC01Add(qAcc, qComp, term)
	return qAcc, qComp, nil
}

func KILLC01killc01Finalize(plan KILLC01Plan, dates []int64, weights []float64, cAcc, cComp [][]float64, rAcc, rComp []float64, qAcc, qComp float64, minAssets, maxAssets int, weak, unit bool) (KILLC01Result, error) {
	k := len(rAcc)
	res := KILLC01Result{
		KILLC01C:                KILLC01killc01AllocMatrix(k),
		KILLC01R:                make([]float64, k),
		KILLC01Dates:            len(dates),
		KILLC01Factors:          k,
		KILLC01Purpose:          plan.KILLC01Purpose,
		KILLC01CohortID:         plan.KILLC01CohortID,
		KILLC01FactorIDs:        append([]string(nil), plan.KILLC01FactorIDs...),
		KILLC01Weights:          append([]float64(nil), weights...),
		KILLC01MinAssets:        minAssets,
		KILLC01MaxAssets:        maxAssets,
		KILLC01WeakCrossSection: weak,
	}
	res.KILLC01Q = qAcc + qComp
	if !KILLC01killc01Finite(res.KILLC01Q) || res.KILLC01Q <= 0 {
		return KILLC01Result{}, fmt.Errorf("%w: aggregate q=%g", KILLC01ErrInvalid, res.KILLC01Q)
	}
	if unit {
		if math.Abs(res.KILLC01Q-1) > 10*KILLC01Tolerance {
			return KILLC01Result{}, fmt.Errorf("%w: unit-target dates produced q=%g", KILLC01ErrInvalid, res.KILLC01Q)
		}
		res.KILLC01UnitTarget = true
	}
	for i := 0; i < k; i++ {
		res.KILLC01R[i] = rAcc[i] + rComp[i]
		if !KILLC01killc01Finite(res.KILLC01R[i]) {
			return KILLC01Result{}, fmt.Errorf("%w: aggregate r[%d] not finite", KILLC01ErrInvalid, i)
		}
		for j := 0; j < k; j++ {
			res.KILLC01C[i][j] = cAcc[i][j] + cComp[i][j]
			if !KILLC01killc01Finite(res.KILLC01C[i][j]) {
				return KILLC01Result{}, fmt.Errorf("%w: aggregate C[%d][%d] not finite", KILLC01ErrInvalid, i, j)
			}
		}
	}
	for i := 0; i < k; i++ {
		if math.Abs(res.KILLC01C[i][i]-1) > 10*KILLC01Tolerance {
			return KILLC01Result{}, fmt.Errorf("%w: aggregate C diagonal[%d]=%g", KILLC01ErrInvalid, i, res.KILLC01C[i][i])
		}
		for j := i + 1; j < k; j++ {
			if math.Abs(res.KILLC01C[i][j]-res.KILLC01C[j][i]) > KILLC01Tolerance {
				return KILLC01Result{}, fmt.Errorf("%w: aggregate C asymmetric", KILLC01ErrInvalid)
			}
			if math.Abs(res.KILLC01C[i][j]) > 1+KILLC01Tolerance {
				return KILLC01Result{}, fmt.Errorf("%w: aggregate C[%d][%d] outside correlation range", KILLC01ErrInvalid, i, j)
			}
		}
	}
	res.KILLC01Digest = KILLC01killc01Digest(plan, dates, weights, &res)
	return res, nil
}

// KILLC01AggregateRows validates complete per-date matched cohorts, builds the
// normalized L2 per-date sufficient statistics and aggregates them with the
// plan's date weights.
func KILLC01AggregateRows(plan KILLC01Plan, days []KILLC01Day) (KILLC01Result, error) {
	factorIDs, dates, weights, err := KILLC01killc01Prepare(plan)
	if err != nil {
		return KILLC01Result{}, err
	}
	k := len(factorIDs)
	if len(days) != len(dates) {
		return KILLC01Result{}, fmt.Errorf("%w: days=%d eligible=%d", KILLC01ErrCoverage, len(days), len(dates))
	}
	cAcc := KILLC01killc01AllocMatrix(k)
	cComp := KILLC01killc01AllocMatrix(k)
	rAcc := make([]float64, k)
	rComp := make([]float64, k)
	qAcc, qComp := 0.0, 0.0
	work := int64(len(dates)) * int64(k) * int64(k)
	minAssets, maxAssets := 0, 0
	weak, unit := false, true
	for t := range days {
		day := days[t]
		if err := KILLC01killc01ValidateDayHeader(plan, factorIDs, day.KILLC01Date, day.KILLC01CohortID, day.KILLC01FactorIDs); err != nil {
			return KILLC01Result{}, err
		}
		if day.KILLC01Date != dates[t] {
			return KILLC01Result{}, fmt.Errorf("%w: day date %d want %d", KILLC01ErrCoverage, day.KILLC01Date, dates[t])
		}
		n := len(day.KILLC01Rows)
		if n <= 0 {
			return KILLC01Result{}, fmt.Errorf("%w: date %d has no assets", KILLC01ErrInvalid, day.KILLC01Date)
		}
		if n > KILLC01MaxAssetsPerDate {
			return KILLC01Result{}, fmt.Errorf("%w: assets=%d cap=%d", KILLC01ErrCap, n, KILLC01MaxAssetsPerDate)
		}
		if n == 1 {
			return KILLC01Result{}, fmt.Errorf("%w: cross-section n=1 at date %d", KILLC01ErrUnknown, day.KILLC01Date)
		}
		if n == 2 {
			weak = true
		}
		if len(day.KILLC01Target) != n {
			return KILLC01Result{}, fmt.Errorf("%w: target len=%d assets=%d at date %d", KILLC01ErrInvalid, len(day.KILLC01Target), n, day.KILLC01Date)
		}
		delta := int64(n)*int64(k)*(int64(k)+1) + int64(k)*int64(k)
		if delta > KILLC01MaxWork-work {
			return KILLC01Result{}, fmt.Errorf("%w: work cap", KILLC01ErrCap)
		}
		work += delta
		for i := 0; i < n; i++ {
			if len(day.KILLC01Rows[i]) != k {
				return KILLC01Result{}, fmt.Errorf("%w: asset %d rows has %d factors want %d", KILLC01ErrSupport, i, len(day.KILLC01Rows[i]), k)
			}
			for f := 0; f < k; f++ {
				if !KILLC01killc01Finite(day.KILLC01Rows[i][f]) {
					return KILLC01Result{}, fmt.Errorf("%w: non-finite factor value at date %d asset %d factor %d", KILLC01ErrInvalid, day.KILLC01Date, i, f)
				}
			}
			if !KILLC01killc01Finite(day.KILLC01Target[i]) {
				return KILLC01Result{}, fmt.Errorf("%w: non-finite target at date %d asset %d", KILLC01ErrInvalid, day.KILLC01Date, i)
			}
		}
		cT := KILLC01killc01AllocMatrix(k)
		for a := 0; a < k; a++ {
			for b := a; b < k; b++ {
				sum, comp := 0.0, 0.0
				for i := 0; i < n; i++ {
					term := day.KILLC01Rows[i][a] * day.KILLC01Rows[i][b]
					if !KILLC01killc01Finite(term) {
						return KILLC01Result{}, fmt.Errorf("%w: factor product overflow at date %d", KILLC01ErrInvalid, day.KILLC01Date)
					}
					sum, comp = KILLC01Add(sum, comp, term)
				}
				v := sum + comp
				if !KILLC01killc01Finite(v) {
					return KILLC01Result{}, fmt.Errorf("%w: C_t overflow at date %d", KILLC01ErrInvalid, day.KILLC01Date)
				}
				cT[a][b] = v
				cT[b][a] = v
			}
		}
		for a := 0; a < k; a++ {
			if math.Abs(cT[a][a]-1) > KILLC01Tolerance {
				return KILLC01Result{}, fmt.Errorf("%w: factor column %d is not unit L2 at date %d (norm^2=%g)", KILLC01ErrInvalid, a, day.KILLC01Date, cT[a][a])
			}
		}
		rT := make([]float64, k)
		for a := 0; a < k; a++ {
			sum, comp := 0.0, 0.0
			for i := 0; i < n; i++ {
				term := day.KILLC01Rows[i][a] * day.KILLC01Target[i]
				if !KILLC01killc01Finite(term) {
					return KILLC01Result{}, fmt.Errorf("%w: r product overflow at date %d", KILLC01ErrInvalid, day.KILLC01Date)
				}
				sum, comp = KILLC01Add(sum, comp, term)
			}
			rT[a] = sum + comp
			if !KILLC01killc01Finite(rT[a]) {
				return KILLC01Result{}, fmt.Errorf("%w: r_t overflow at date %d", KILLC01ErrInvalid, day.KILLC01Date)
			}
		}
		qT, qCompT := 0.0, 0.0
		for i := 0; i < n; i++ {
			term := day.KILLC01Target[i] * day.KILLC01Target[i]
			if !KILLC01killc01Finite(term) {
				return KILLC01Result{}, fmt.Errorf("%w: target square overflow at date %d", KILLC01ErrInvalid, day.KILLC01Date)
			}
			qT, qCompT = KILLC01Add(qT, qCompT, term)
		}
		qT += qCompT
		if !KILLC01killc01Finite(qT) {
			return KILLC01Result{}, fmt.Errorf("%w: q_t overflow at date %d", KILLC01ErrInvalid, day.KILLC01Date)
		}
		if qT <= 0 {
			return KILLC01Result{}, fmt.Errorf("%w: degenerate zero target at date %d", KILLC01ErrUnknown, day.KILLC01Date)
		}
		rootQ := math.Sqrt(qT)
		for a := 0; a < k; a++ {
			if math.Abs(rT[a]) > rootQ+KILLC01Tolerance*(1+rootQ) {
				return KILLC01Result{}, fmt.Errorf("%w: r_t[%d] violates Cauchy bound at date %d", KILLC01ErrInvalid, a, day.KILLC01Date)
			}
		}
		if math.Abs(qT-1) > KILLC01Tolerance {
			unit = false
		}
		qAcc, qComp, err = KILLC01killc01Accumulate(weights[t], cT, rT, qT, cAcc, cComp, rAcc, rComp, qAcc, qComp)
		if err != nil {
			return KILLC01Result{}, err
		}
		if minAssets == 0 || n < minAssets {
			minAssets = n
		}
		if n > maxAssets {
			maxAssets = n
		}
	}
	return KILLC01killc01Finalize(plan, dates, weights, cAcc, cComp, rAcc, rComp, qAcc, qComp, minAssets, maxAssets, weak, unit)
}

// KILLC01AggregateSummaries aggregates caller-supplied per-date sufficient
// statistics after validating their shape, symmetry, unit factor diagonal,
// correlation range, nonnegative nondegenerate q and Cauchy bounds.
func KILLC01AggregateSummaries(plan KILLC01Plan, days []KILLC01SummaryDay) (KILLC01Result, error) {
	factorIDs, dates, weights, err := KILLC01killc01Prepare(plan)
	if err != nil {
		return KILLC01Result{}, err
	}
	k := len(factorIDs)
	if len(days) != len(dates) {
		return KILLC01Result{}, fmt.Errorf("%w: days=%d eligible=%d", KILLC01ErrCoverage, len(days), len(dates))
	}
	cAcc := KILLC01killc01AllocMatrix(k)
	cComp := KILLC01killc01AllocMatrix(k)
	rAcc := make([]float64, k)
	rComp := make([]float64, k)
	qAcc, qComp := 0.0, 0.0
	work := int64(len(dates)) * int64(k) * int64(k)
	minAssets, maxAssets := 0, 0
	weak, unit := false, true
	for t := range days {
		day := days[t]
		if err := KILLC01killc01ValidateDayHeader(plan, factorIDs, day.KILLC01Date, day.KILLC01CohortID, day.KILLC01FactorIDs); err != nil {
			return KILLC01Result{}, err
		}
		if day.KILLC01Date != dates[t] {
			return KILLC01Result{}, fmt.Errorf("%w: day date %d want %d", KILLC01ErrCoverage, day.KILLC01Date, dates[t])
		}
		n := day.KILLC01Assets
		if n <= 0 {
			return KILLC01Result{}, fmt.Errorf("%w: assets must be positive at date %d", KILLC01ErrInvalid, day.KILLC01Date)
		}
		if n > KILLC01MaxAssetsPerDate {
			return KILLC01Result{}, fmt.Errorf("%w: assets=%d cap=%d", KILLC01ErrCap, n, KILLC01MaxAssetsPerDate)
		}
		if n == 1 {
			return KILLC01Result{}, fmt.Errorf("%w: cross-section n=1 at date %d", KILLC01ErrUnknown, day.KILLC01Date)
		}
		if n == 2 {
			weak = true
		}
		if len(day.KILLC01C) != k {
			return KILLC01Result{}, fmt.Errorf("%w: C rows=%d want %d at date %d", KILLC01ErrInvalid, len(day.KILLC01C), k, day.KILLC01Date)
		}
		if len(day.KILLC01R) != k {
			return KILLC01Result{}, fmt.Errorf("%w: r len=%d want %d at date %d", KILLC01ErrInvalid, len(day.KILLC01R), k, day.KILLC01Date)
		}
		if !KILLC01killc01Finite(day.KILLC01Q) {
			return KILLC01Result{}, fmt.Errorf("%w: q not finite at date %d", KILLC01ErrInvalid, day.KILLC01Date)
		}
		if day.KILLC01Q < 0 {
			return KILLC01Result{}, fmt.Errorf("%w: negative q at date %d", KILLC01ErrInvalid, day.KILLC01Date)
		}
		if day.KILLC01Q == 0 {
			return KILLC01Result{}, fmt.Errorf("%w: degenerate zero target at date %d", KILLC01ErrUnknown, day.KILLC01Date)
		}
		rootQ := math.Sqrt(day.KILLC01Q)
		for a := 0; a < k; a++ {
			if len(day.KILLC01C[a]) != k {
				return KILLC01Result{}, fmt.Errorf("%w: C row %d len=%d want %d at date %d", KILLC01ErrInvalid, a, len(day.KILLC01C[a]), k, day.KILLC01Date)
			}
			if !KILLC01killc01Finite(day.KILLC01R[a]) {
				return KILLC01Result{}, fmt.Errorf("%w: r[%d] not finite at date %d", KILLC01ErrInvalid, a, day.KILLC01Date)
			}
			if math.Abs(day.KILLC01R[a]) > rootQ+KILLC01Tolerance*(1+rootQ) {
				return KILLC01Result{}, fmt.Errorf("%w: r[%d] violates Cauchy bound at date %d", KILLC01ErrInvalid, a, day.KILLC01Date)
			}
			for b := 0; b < k; b++ {
				if !KILLC01killc01Finite(day.KILLC01C[a][b]) {
					return KILLC01Result{}, fmt.Errorf("%w: C[%d][%d] not finite at date %d", KILLC01ErrInvalid, a, b, day.KILLC01Date)
				}
			}
			if math.Abs(day.KILLC01C[a][a]-1) > KILLC01Tolerance {
				return KILLC01Result{}, fmt.Errorf("%w: C diagonal[%d]=%g at date %d", KILLC01ErrInvalid, a, day.KILLC01C[a][a], day.KILLC01Date)
			}
			for b := a + 1; b < k; b++ {
				if math.Abs(day.KILLC01C[a][b]-day.KILLC01C[b][a]) > KILLC01Tolerance {
					return KILLC01Result{}, fmt.Errorf("%w: C asymmetric at date %d (%d,%d)", KILLC01ErrInvalid, day.KILLC01Date, a, b)
				}
				if math.Abs(day.KILLC01C[a][b]) > 1+KILLC01Tolerance {
					return KILLC01Result{}, fmt.Errorf("%w: C[%d][%d] outside correlation range at date %d", KILLC01ErrInvalid, a, b, day.KILLC01Date)
				}
			}
		}
		if delta := int64(k) * int64(k); delta > KILLC01MaxWork-work {
			return KILLC01Result{}, fmt.Errorf("%w: work cap", KILLC01ErrCap)
		}
		if math.Abs(day.KILLC01Q-1) > KILLC01Tolerance {
			unit = false
		}
		qAcc, qComp, err = KILLC01killc01Accumulate(weights[t], day.KILLC01C, day.KILLC01R, day.KILLC01Q, cAcc, cComp, rAcc, rComp, qAcc, qComp)
		if err != nil {
			return KILLC01Result{}, err
		}
		if minAssets == 0 || n < minAssets {
			minAssets = n
		}
		if n > maxAssets {
			maxAssets = n
		}
	}
	return KILLC01killc01Finalize(plan, dates, weights, cAcc, cComp, rAcc, rComp, qAcc, qComp, minAssets, maxAssets, weak, unit)
}
