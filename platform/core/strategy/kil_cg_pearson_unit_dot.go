// kil_cg_pearson_unit_dot.go
//
// KILCG02: KIL-CG v0 CG02, Pearson correlation computed and independently
// verified as the inner product of two supplied centered unit-L2 vectors on
// one identical complete row cohort.
//
// Normalization contract
// ----------------------
// "Centered unit-L2" normalization of a vector x on n rows means:
//
//	mean(x) = (1/n) * sum_i x_i = 0
//	L2(x)   = sqrt(sum_i x_i^2) = 1
//
// This is deliberately NOT standardized-population-variance normalization,
// where variance(x) = (1/n) * sum_i (x_i - mean(x))^2 = 1 and therefore
// L2(x) = sqrt(n). KILCG02 accepts only vectors declared and validated as
// centered unit-L2. Standardized-population-variance declarations are
// rejected instead of silently converted, and a wrong L2 norm is rejected
// instead of silently renormalized; the two conventions are never mixed.
//
// For centered unit-L2 vectors x and y on the same exact row cohort:
//
//	Pearson(x, y) = sum_i x_i*y_i / (L2(x)*L2(y)) = dot(x, y)
//
// The primitive computes the dot product with Neumaier-compensated summation
// and cross-checks it against an independently recomputed centered-covariance
// Pearson reference. A tiny rounding excursion outside [-1,1] is corrected
// only under the fixed KILCG02BoundTol; a larger excursion is rejected.
//
// Inputs are treated as immutable, no results are produced for invalid input,
// and no I/O, clock, network, randomness, or external state is used.
package strategy

import "math"

// KILCG02Normalization identifies the declared normalization convention.
type KILCG02Normalization string

const (
	// KILCG02NormalizationCenteredUnitL2 is the only convention accepted by
	// this primitive: zero mean and unit Euclidean (L2) norm.
	KILCG02NormalizationCenteredUnitL2 KILCG02Normalization = "centered_unit_l2"
	// KILCG02NormalizationStandardizedPop is recognized but rejected. It has
	// population variance one and therefore L2 norm sqrt(n), not one.
	KILCG02NormalizationStandardizedPop KILCG02Normalization = "standardized_population_variance"
)

// Fixed numerical and resource bounds for KILCG02.
const (
	KILCG02CenterTol    = 1e-12
	KILCG02L2Tol        = 1e-12
	KILCG02BoundTol     = 1e-12
	KILCG02ReferenceTol = 1e-9
	KILCG02MinRows      = 2
	KILCG02MaxRows      = 1 << 16
)

// KILCG02Status reports whether a result is known or explicitly unknown.
type KILCG02Status string

const (
	KILCG02StatusKnown   KILCG02Status = "known"
	KILCG02StatusUnknown KILCG02Status = "unknown"
)

// KILCG02Reason classifies why a result is unknown. KILCG02ReasonOK is used
// for known results.
type KILCG02Reason string

const (
	KILCG02ReasonOK             KILCG02Reason = ""
	KILCG02ReasonNormalization  KILCG02Reason = "unsupported_normalization"
	KILCG02ReasonRowMismatch    KILCG02Reason = "row_mismatch"
	KILCG02ReasonIdentity       KILCG02Reason = "cohort_or_row_identity"
	KILCG02ReasonSupport        KILCG02Reason = "incomplete_support"
	KILCG02ReasonNonFinite      KILCG02Reason = "non_finite_evidence"
	KILCG02ReasonDegenerate     KILCG02Reason = "degenerate_support"
	KILCG02ReasonCentering      KILCG02Reason = "centering_tolerance"
	KILCG02ReasonL2Norm         KILCG02Reason = "l2_norm_tolerance"
	KILCG02ReasonBounds         KILCG02Reason = "correlation_bounds"
	KILCG02ReasonReference      KILCG02Reason = "reference_disagreement"
	KILCG02ReasonWorkCap        KILCG02Reason = "work_cap"
	KILCG02ReasonInternalResult KILCG02Reason = "internal_invalid_result"
)

// KILCG02Input is one immutable, caller-supplied synthetic cohort. Left and
// Right are centered unit-L2 vectors in the exact order given by RowIDs.
// Support, when non-nil, must mark every row as supported (complete cohort).
type KILCG02Input struct {
	CohortID      string
	Normalization KILCG02Normalization
	RowIDs        []string
	Support       []bool
	Left          []float64
	Right         []float64
}

// KILCG02Result is the outcome of KILCG02PearsonUnitDot. When Status is
// KILCG02StatusUnknown every numeric field is left at its zero value.
type KILCG02Result struct {
	Status               KILCG02Status
	Reason               KILCG02Reason
	Rows                 int
	Correlation          float64
	InnerProduct         float64
	ReferenceCorrelation float64
	LeftMean             float64
	RightMean            float64
	LeftL2Norm           float64
	RightL2Norm          float64
	Clamped              bool
}

// KILCG02PearsonUnitDot validates one complete synthetic cohort and returns
// the Pearson correlation as the inner product of the two supplied centered
// unit-L2 vectors, cross-checked against an independent centered-covariance
// reference. It never mutates its input.
func KILCG02PearsonUnitDot(in KILCG02Input) KILCG02Result {
	unknown := func(reason KILCG02Reason) KILCG02Result {
		return KILCG02Result{Status: KILCG02StatusUnknown, Reason: reason}
	}

	if in.Normalization != KILCG02NormalizationCenteredUnitL2 {
		return unknown(KILCG02ReasonNormalization)
	}

	n := len(in.Left)
	if n < KILCG02MinRows || len(in.Right) != n || len(in.RowIDs) != n {
		return unknown(KILCG02ReasonRowMismatch)
	}
	if n > KILCG02MaxRows {
		return unknown(KILCG02ReasonWorkCap)
	}
	if in.CohortID == "" {
		return unknown(KILCG02ReasonIdentity)
	}
	if in.Support != nil && len(in.Support) != n {
		return unknown(KILCG02ReasonSupport)
	}

	seen := make(map[string]struct{}, n)
	for i, id := range in.RowIDs {
		if id == "" {
			return unknown(KILCG02ReasonIdentity)
		}
		if _, duplicate := seen[id]; duplicate {
			return unknown(KILCG02ReasonIdentity)
		}
		seen[id] = struct{}{}
		if in.Support != nil && !in.Support[i] {
			return unknown(KILCG02ReasonSupport)
		}
		if !KILCG02isFinite(in.Left[i]) || !KILCG02isFinite(in.Right[i]) {
			return unknown(KILCG02ReasonNonFinite)
		}
	}

	nf := float64(n)

	// Validate centering and unit L2 norm with compensated summation.
	var leftSum, leftComp, rightSum, rightComp float64
	var leftSq, leftSqComp, rightSq, rightSqComp float64
	for i := 0; i < n; i++ {
		x, y := in.Left[i], in.Right[i]
		leftSum, leftComp = KILCG02neumaierAdd(leftSum, leftComp, x)
		rightSum, rightComp = KILCG02neumaierAdd(rightSum, rightComp, y)
		leftSq, leftSqComp = KILCG02neumaierAdd(leftSq, leftSqComp, x*x)
		rightSq, rightSqComp = KILCG02neumaierAdd(rightSq, rightSqComp, y*y)
	}
	leftMean := (leftSum + leftComp) / nf
	rightMean := (rightSum + rightComp) / nf
	leftNorm := math.Sqrt(leftSq + leftSqComp)
	rightNorm := math.Sqrt(rightSq + rightSqComp)
	if !KILCG02allFinite(leftMean, rightMean, leftNorm, rightNorm) {
		return unknown(KILCG02ReasonNonFinite)
	}
	if leftNorm <= KILCG02L2Tol || rightNorm <= KILCG02L2Tol {
		// Zero or constant-at-zero support has no unit direction.
		return unknown(KILCG02ReasonDegenerate)
	}
	if math.Abs(leftMean) > KILCG02CenterTol || math.Abs(rightMean) > KILCG02CenterTol {
		return unknown(KILCG02ReasonCentering)
	}
	if math.Abs(leftNorm-1) > KILCG02L2Tol || math.Abs(rightNorm-1) > KILCG02L2Tol {
		return unknown(KILCG02ReasonL2Norm)
	}

	// Compensated bounded dot product of the two centered unit vectors.
	var dotSum, dotComp float64
	for i := 0; i < n; i++ {
		dotSum, dotComp = KILCG02neumaierAdd(dotSum, dotComp, in.Left[i]*in.Right[i])
	}
	rawDot := dotSum + dotComp
	if !KILCG02isFinite(rawDot) {
		return unknown(KILCG02ReasonNonFinite)
	}

	// Independent centered-covariance Pearson reference. Means are recomputed
	// from the caller data, then centered sums of squares/cross-products are
	// accumulated separately from the dot product above.
	var refLeftSum, refLeftComp, refRightSum, refRightComp float64
	for i := 0; i < n; i++ {
		refLeftSum, refLeftComp = KILCG02neumaierAdd(refLeftSum, refLeftComp, in.Left[i])
		refRightSum, refRightComp = KILCG02neumaierAdd(refRightSum, refRightComp, in.Right[i])
	}
	refLeftMean := (refLeftSum + refLeftComp) / nf
	refRightMean := (refRightSum + refRightComp) / nf
	if !KILCG02allFinite(refLeftMean, refRightMean) {
		return unknown(KILCG02ReasonNonFinite)
	}
	var refXX, refXXComp, refYY, refYYComp, refXY, refXYComp float64
	for i := 0; i < n; i++ {
		dx := in.Left[i] - refLeftMean
		dy := in.Right[i] - refRightMean
		refXX, refXXComp = KILCG02neumaierAdd(refXX, refXXComp, dx*dx)
		refYY, refYYComp = KILCG02neumaierAdd(refYY, refYYComp, dy*dy)
		refXY, refXYComp = KILCG02neumaierAdd(refXY, refXYComp, dx*dy)
	}
	sxx := refXX + refXXComp
	syy := refYY + refYYComp
	sxy := refXY + refXYComp
	if !KILCG02allFinite(sxx, syy, sxy) {
		return unknown(KILCG02ReasonNonFinite)
	}
	if sxx <= 0 || syy <= 0 {
		return unknown(KILCG02ReasonDegenerate)
	}
	refDenominator := math.Sqrt(sxx * syy)
	if !KILCG02isFinite(refDenominator) || refDenominator <= 0 {
		return unknown(KILCG02ReasonDegenerate)
	}
	rawReference := sxy / refDenominator
	if !KILCG02isFinite(rawReference) {
		return unknown(KILCG02ReasonNonFinite)
	}

	// Bounds: only tiny rounding excursions are corrected; material
	// out-of-range values are rejected, never clipped.
	if rawDot > 1+KILCG02BoundTol || rawDot < -1-KILCG02BoundTol {
		return unknown(KILCG02ReasonBounds)
	}
	if rawReference > 1+KILCG02BoundTol || rawReference < -1-KILCG02BoundTol {
		return unknown(KILCG02ReasonBounds)
	}
	boundedDot := rawDot
	if boundedDot > 1 {
		boundedDot = 1
	}
	if boundedDot < -1 {
		boundedDot = -1
	}
	boundedReference := rawReference
	if boundedReference > 1 {
		boundedReference = 1
	}
	if boundedReference < -1 {
		boundedReference = -1
	}
	clamped := rawDot != boundedDot || rawReference != boundedReference

	if math.Abs(boundedDot-boundedReference) > KILCG02ReferenceTol {
		return unknown(KILCG02ReasonReference)
	}

	result := KILCG02Result{
		Status:               KILCG02StatusKnown,
		Reason:               KILCG02ReasonOK,
		Rows:                 n,
		Correlation:          boundedDot,
		InnerProduct:         rawDot,
		ReferenceCorrelation: boundedReference,
		LeftMean:             leftMean,
		RightMean:            rightMean,
		LeftL2Norm:           leftNorm,
		RightL2Norm:          rightNorm,
		Clamped:              clamped,
	}
	if !KILCG02resultFinite(result) {
		return unknown(KILCG02ReasonInternalResult)
	}
	return result
}

// KILCG02isFinite reports whether v is neither NaN nor an infinity.
func KILCG02isFinite(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}

// KILCG02allFinite reports whether every supplied value is finite.
func KILCG02allFinite(values ...float64) bool {
	for _, v := range values {
		if !KILCG02isFinite(v) {
			return false
		}
	}
	return true
}

// KILCG02neumaierAdd performs one Neumaier-compensated addition step and
// returns the updated sum and compensation terms. The compensated total is
// always sum+comp.
func KILCG02neumaierAdd(sum, comp, value float64) (float64, float64) {
	next := sum + value
	if math.Abs(sum) >= math.Abs(value) {
		comp += (sum - next) + value
	} else {
		comp += (value - next) + sum
	}
	return next, comp
}

// KILCG02resultFinite validates every derived numeric field of a known result.
func KILCG02resultFinite(result KILCG02Result) bool {
	return KILCG02allFinite(
		result.Correlation,
		result.InnerProduct,
		result.ReferenceCorrelation,
		result.LeftMean,
		result.RightMean,
		result.LeftL2Norm,
		result.RightL2Norm,
	) &&
		result.Correlation >= -1 && result.Correlation <= 1 &&
		result.ReferenceCorrelation >= -1 && result.ReferenceCorrelation <= 1
}
