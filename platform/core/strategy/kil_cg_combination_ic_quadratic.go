// kil_cg_combination_ic_quadratic.go
//
// KILCG03: KIL-CG v0 CG03, normalized-factor combination IC evaluated with the
// quadratic form (w^T r) / sqrt(w^T C w) and verified against a directly
// recomputed combined-vector Pearson reference.
//
// Normalization contract
// ----------------------
// Every factor column and the target are caller-supplied centered unit-L2
// vectors on one identical complete row cohort:
//
//	mean(x) = (1/n) * sum_i x_i = 0
//	L2(x)   = sqrt(sum_i x_i^2) = 1
//
// This is NOT standardized-population-variance normalization (population
// variance one, hence L2 norm sqrt(n)). Only centered unit-L2 evidence is
// accepted; standardized declarations are rejected and the two conventions
// are never silently mixed or renormalized.
//
// With such columns, C_ij = dot(column_i, column_j), r_i = dot(column_i,
// target), and a normalized combination vector z = sum_i w_i column_i:
//
//	IC(w)       = (w^T r) / sqrt(w^T C w)
//	Pearson(z, target) = (z . target) / (L2(z) * L2(target)) = IC(w)
//
// To handle extreme finite weights without overflow, all weights are divided
// by max_i |w_i| before the quadratic form is evaluated; the scale cancels
// between numerator and denominator. A zero or near-degenerate combined norm
// returns an explicit UNKNOWN instead of dividing by zero.
//
// Supplied C and r are validated structurally (finite, diagonal, symmetry,
// bounds, positive semidefiniteness of C and of the augmented [C r; r^T 1]
// matrix) and against the raw centered columns/target. Material disagreement
// is rejected. Outputs are bounded; only a tiny rounding excursion outside
// [-1,1] is corrected under the fixed KILCG03BoundTol.
//
// Inputs are immutable, invalid input yields no partial numeric result, and
// no I/O, clock, network, randomness, or external state is used.
package strategy

import "math"

// KILCG03Normalization identifies the declared normalization convention.
type KILCG03Normalization string

const (
	// KILCG03NormalizationCenteredUnitL2 is the only accepted convention:
	// zero mean and unit Euclidean (L2) norm.
	KILCG03NormalizationCenteredUnitL2 KILCG03Normalization = "centered_unit_l2"
	// KILCG03NormalizationStandardizedPop is recognized but rejected because
	// standardized population variance one gives L2 norm sqrt(n), not one.
	KILCG03NormalizationStandardizedPop KILCG03Normalization = "standardized_population_variance"
)

// Fixed numerical and resource bounds for KILCG03.
const (
	KILCG03CenterTol    = 1e-12
	KILCG03L2Tol        = 1e-12
	KILCG03MatrixTol    = 1e-9
	KILCG03PSDTol       = 1e-9
	KILCG03BoundTol     = 1e-12
	KILCG03ReferenceTol = 1e-8
	KILCG03MinNormSq    = 1e-18
	KILCG03MinRows      = 2
	KILCG03MaxRows      = 1 << 16
	KILCG03MaxFactors   = 256
	KILCG03MaxWork      = 50000000
)

// KILCG03Status reports whether a result is known or explicitly unknown.
type KILCG03Status string

const (
	KILCG03StatusKnown   KILCG03Status = "known"
	KILCG03StatusUnknown KILCG03Status = "unknown"
)

// KILCG03Reason classifies why a result is unknown. KILCG03ReasonOK is used
// for known results.
type KILCG03Reason string

const (
	KILCG03ReasonOK                    KILCG03Reason = ""
	KILCG03ReasonNormalization         KILCG03Reason = "unsupported_normalization"
	KILCG03ReasonDimension             KILCG03Reason = "dimension_mismatch"
	KILCG03ReasonRowMismatch           KILCG03Reason = "row_mismatch"
	KILCG03ReasonIdentity              KILCG03Reason = "cohort_or_row_identity"
	KILCG03ReasonSupport               KILCG03Reason = "incomplete_support"
	KILCG03ReasonNonFinite             KILCG03Reason = "non_finite_evidence"
	KILCG03ReasonDegenerate            KILCG03Reason = "degenerate_support"
	KILCG03ReasonCentering             KILCG03Reason = "centering_tolerance"
	KILCG03ReasonL2Norm                KILCG03Reason = "l2_norm_tolerance"
	KILCG03ReasonMatrixInvalid         KILCG03Reason = "matrix_invalid"
	KILCG03ReasonNonPSD                KILCG03Reason = "matrix_not_psd"
	KILCG03ReasonInconsistent          KILCG03Reason = "matrix_inconsistent_with_evidence"
	KILCG03ReasonDegenerateCombination KILCG03Reason = "degenerate_combination"
	KILCG03ReasonBounds                KILCG03Reason = "combination_ic_bounds"
	KILCG03ReasonReference             KILCG03Reason = "reference_disagreement"
	KILCG03ReasonWorkCap               KILCG03Reason = "limit_or_work_cap"
	KILCG03ReasonInternalResult        KILCG03Reason = "internal_invalid_result"
)

// KILCG03Input is one immutable, caller-supplied synthetic cohort. Columns and
// Target are centered unit-L2 vectors in the exact order of RowIDs.
// Correlation is the supplied k-by-k Gram/correlation matrix in column order,
// CrossCorr is the supplied k-vector r, and Weights is the k-vector w.
type KILCG03Input struct {
	CohortID      string
	Normalization KILCG03Normalization
	RowIDs        []string
	Support       []bool
	Columns       [][]float64
	Target        []float64
	Correlation   [][]float64
	CrossCorr     []float64
	Weights       []float64
}

// KILCG03Result is the outcome of KILCG03CombinationIC. When Status is
// KILCG03StatusUnknown every numeric field is left at its zero value.
// ScaledNumerator, ScaledQuadratic, and ScaledNorm are evaluated with weights
// divided by WeightScale = max_i |w_i|.
type KILCG03Result struct {
	Status          KILCG03Status
	Reason          KILCG03Reason
	Factors         int
	Rows            int
	CombinedIC      float64
	DirectIC        float64
	ScaledNumerator float64
	ScaledQuadratic float64
	ScaledNorm      float64
	WeightScale     float64
	Clamped         bool
}

// KILCG03CombinationIC evaluates the normalized combination IC from supplied
// C, r, and weights and cross-checks it against direct combined-vector
// Pearson evidence computed from the supplied centered unit-L2 columns and
// target. It never mutates its input.
func KILCG03CombinationIC(in KILCG03Input) KILCG03Result {
	unknown := func(reason KILCG03Reason) KILCG03Result {
		return KILCG03Result{Status: KILCG03StatusUnknown, Reason: reason}
	}

	if in.Normalization != KILCG03NormalizationCenteredUnitL2 {
		return unknown(KILCG03ReasonNormalization)
	}

	k := len(in.Columns)
	if k < 1 {
		return unknown(KILCG03ReasonDimension)
	}
	if k > KILCG03MaxFactors {
		return unknown(KILCG03ReasonWorkCap)
	}
	n := len(in.Target)
	if n < KILCG03MinRows || n > KILCG03MaxRows {
		return unknown(KILCG03ReasonWorkCap)
	}
	if len(in.RowIDs) != n {
		return unknown(KILCG03ReasonRowMismatch)
	}
	for i := 0; i < k; i++ {
		if len(in.Columns[i]) != n {
			return unknown(KILCG03ReasonRowMismatch)
		}
	}
	if len(in.Correlation) != k {
		return unknown(KILCG03ReasonDimension)
	}
	for i := 0; i < k; i++ {
		if len(in.Correlation[i]) != k {
			return unknown(KILCG03ReasonDimension)
		}
	}
	if len(in.CrossCorr) != k || len(in.Weights) != k {
		return unknown(KILCG03ReasonDimension)
	}
	if in.CohortID == "" {
		return unknown(KILCG03ReasonIdentity)
	}
	if in.Support != nil && len(in.Support) != n {
		return unknown(KILCG03ReasonSupport)
	}
	if KILCG03workExceeds(n, k) {
		return unknown(KILCG03ReasonWorkCap)
	}

	seen := make(map[string]struct{}, n)
	for i, id := range in.RowIDs {
		if id == "" {
			return unknown(KILCG03ReasonIdentity)
		}
		if _, duplicate := seen[id]; duplicate {
			return unknown(KILCG03ReasonIdentity)
		}
		seen[id] = struct{}{}
		if in.Support != nil && !in.Support[i] {
			return unknown(KILCG03ReasonSupport)
		}
	}

	// Every supplied numeric value must be finite before any arithmetic.
	for _, v := range in.Target {
		if !KILCG03isFinite(v) {
			return unknown(KILCG03ReasonNonFinite)
		}
	}
	for i := 0; i < k; i++ {
		for _, v := range in.Columns[i] {
			if !KILCG03isFinite(v) {
				return unknown(KILCG03ReasonNonFinite)
			}
		}
		for j := 0; j < k; j++ {
			if !KILCG03isFinite(in.Correlation[i][j]) {
				return unknown(KILCG03ReasonNonFinite)
			}
		}
		if !KILCG03isFinite(in.CrossCorr[i]) || !KILCG03isFinite(in.Weights[i]) {
			return unknown(KILCG03ReasonNonFinite)
		}
	}

	// Validate centered unit-L2 evidence for every factor and the target.
	for i := 0; i < k; i++ {
		if reason := KILCG03unitVectorReason(in.Columns[i]); reason != KILCG03ReasonOK {
			return unknown(reason)
		}
	}
	if reason := KILCG03unitVectorReason(in.Target); reason != KILCG03ReasonOK {
		return unknown(reason)
	}

	// Structural validation of supplied C and r.
	for i := 0; i < k; i++ {
		if math.Abs(in.Correlation[i][i]-1) > KILCG03MatrixTol {
			return unknown(KILCG03ReasonMatrixInvalid)
		}
		if math.Abs(in.CrossCorr[i]) > 1+KILCG03BoundTol {
			return unknown(KILCG03ReasonMatrixInvalid)
		}
		for j := 0; j < k; j++ {
			c := in.Correlation[i][j]
			if c < -1-KILCG03BoundTol || c > 1+KILCG03BoundTol {
				return unknown(KILCG03ReasonMatrixInvalid)
			}
			if math.Abs(c-in.Correlation[j][i]) > KILCG03MatrixTol {
				return unknown(KILCG03ReasonMatrixInvalid)
			}
		}
	}

	// Positive semidefiniteness of supplied C, then of the augmented
	// correlation matrix [[C, r], [r^T, 1]] implied by unit columns/target.
	if !KILCG03isPSD(in.Correlation) {
		return unknown(KILCG03ReasonNonPSD)
	}
	augmented := make([][]float64, k+1)
	for i := 0; i < k; i++ {
		augmented[i] = make([]float64, k+1)
		copy(augmented[i], in.Correlation[i])
		augmented[i][k] = in.CrossCorr[i]
	}
	augmented[k] = make([]float64, k+1)
	copy(augmented[k], in.CrossCorr)
	augmented[k][k] = 1
	if !KILCG03isPSD(augmented) {
		return unknown(KILCG03ReasonNonPSD)
	}

	// Supplied C and r must match the raw centered unit columns and target.
	for i := 0; i < k; i++ {
		dot, ok := KILCG03compensatedDot(in.Columns[i], in.Target)
		if !ok {
			return unknown(KILCG03ReasonNonFinite)
		}
		if math.Abs(dot-in.CrossCorr[i]) > KILCG03MatrixTol {
			return unknown(KILCG03ReasonInconsistent)
		}
		for j := i; j < k; j++ {
			dot, ok = KILCG03compensatedDot(in.Columns[i], in.Columns[j])
			if !ok {
				return unknown(KILCG03ReasonNonFinite)
			}
			if math.Abs(dot-in.Correlation[i][j]) > KILCG03MatrixTol {
				return unknown(KILCG03ReasonInconsistent)
			}
		}
	}

	// Safe coefficient scaling: divide weights by max |w_i|. The positive
	// scale cancels between the numerator and the square-root denominator.
	weightScale := 0.0
	for _, w := range in.Weights {
		abs := math.Abs(w)
		if abs > weightScale {
			weightScale = abs
		}
	}
	if weightScale == 0 {
		return unknown(KILCG03ReasonDegenerateCombination)
	}
	scaledWeights := make([]float64, k)
	for i := 0; i < k; i++ {
		scaledWeights[i] = in.Weights[i] / weightScale
		if !KILCG03isFinite(scaledWeights[i]) {
			return unknown(KILCG03ReasonNonFinite)
		}
	}

	// u^T u bounds the scale of the scaled quadratic form.
	var weightNormSq, weightNormSqComp float64
	for i := 0; i < k; i++ {
		w := scaledWeights[i]
		weightNormSq, weightNormSqComp = KILCG03neumaierAdd(weightNormSq, weightNormSqComp, w*w)
	}
	weightNormSquared := weightNormSq + weightNormSqComp
	if !KILCG03isFinite(weightNormSquared) {
		return unknown(KILCG03ReasonNonFinite)
	}
	if weightNormSquared < 1 {
		// max_i |u_i| = 1, so u^T u is at least one in exact arithmetic.
		weightNormSquared = 1
	}

	// Scaled numerator u^T r and scaled quadratic form u^T C u.
	var numeratorSum, numeratorComp float64
	for i := 0; i < k; i++ {
		numeratorSum, numeratorComp = KILCG03neumaierAdd(numeratorSum, numeratorComp, scaledWeights[i]*in.CrossCorr[i])
	}
	scaledNumerator := numeratorSum + numeratorComp
	if !KILCG03isFinite(scaledNumerator) {
		return unknown(KILCG03ReasonNonFinite)
	}

	var quadraticSum, quadraticComp float64
	for i := 0; i < k; i++ {
		for j := 0; j < k; j++ {
			term := scaledWeights[i] * in.Correlation[i][j] * scaledWeights[j]
			quadraticSum, quadraticComp = KILCG03neumaierAdd(quadraticSum, quadraticComp, term)
		}
	}
	scaledQuadratic := quadraticSum + quadraticComp
	if !KILCG03isFinite(scaledQuadratic) {
		return unknown(KILCG03ReasonNonFinite)
	}
	degenerateThreshold := KILCG03MinNormSq * weightNormSquared
	if scaledQuadratic < -KILCG03PSDTol*weightNormSquared {
		return unknown(KILCG03ReasonNonPSD)
	}
	if scaledQuadratic <= degenerateThreshold {
		// No safe division: zero or near-degenerate combined norm.
		return unknown(KILCG03ReasonDegenerateCombination)
	}
	scaledNorm := math.Sqrt(scaledQuadratic)
	if !KILCG03isFinite(scaledNorm) || scaledNorm <= 0 {
		return unknown(KILCG03ReasonDegenerateCombination)
	}
	quadraticIC := scaledNumerator / scaledNorm
	if !KILCG03isFinite(quadraticIC) {
		return unknown(KILCG03ReasonNonFinite)
	}
	if quadraticIC > 1+KILCG03BoundTol || quadraticIC < -1-KILCG03BoundTol {
		return unknown(KILCG03ReasonBounds)
	}
	boundedQuadraticIC := quadraticIC
	if boundedQuadraticIC > 1 {
		boundedQuadraticIC = 1
	}
	if boundedQuadraticIC < -1 {
		boundedQuadraticIC = -1
	}
	clamped := boundedQuadraticIC != quadraticIC

	// Direct recomputation: form the combined vector z = sum_i u_i column_i
	// and compute its centered Pearson correlation with the target.
	combined := make([]float64, n)
	for row := 0; row < n; row++ {
		var sum, comp float64
		for i := 0; i < k; i++ {
			sum, comp = KILCG03neumaierAdd(sum, comp, scaledWeights[i]*in.Columns[i][row])
		}
		v := sum + comp
		if !KILCG03isFinite(v) {
			return unknown(KILCG03ReasonNonFinite)
		}
		combined[row] = v
	}

	var combinedMean, combinedMeanComp float64
	var targetMean, targetMeanComp float64
	for row := 0; row < n; row++ {
		combinedMean, combinedMeanComp = KILCG03neumaierAdd(combinedMean, combinedMeanComp, combined[row])
		targetMean, targetMeanComp = KILCG03neumaierAdd(targetMean, targetMeanComp, in.Target[row])
	}
	nf := float64(n)
	meanZ := (combinedMean + combinedMeanComp) / nf
	meanT := (targetMean + targetMeanComp) / nf
	if !KILCG03allFinite(meanZ, meanT) {
		return unknown(KILCG03ReasonNonFinite)
	}

	var sZZ, sZZComp, sTT, sTTComp, sZT, sZTComp float64
	for row := 0; row < n; row++ {
		dz := combined[row] - meanZ
		dt := in.Target[row] - meanT
		sZZ, sZZComp = KILCG03neumaierAdd(sZZ, sZZComp, dz*dz)
		sTT, sTTComp = KILCG03neumaierAdd(sTT, sTTComp, dt*dt)
		sZT, sZTComp = KILCG03neumaierAdd(sZT, sZTComp, dz*dt)
	}
	zz := sZZ + sZZComp
	tt := sTT + sTTComp
	zt := sZT + sZTComp
	if !KILCG03allFinite(zz, tt, zt) {
		return unknown(KILCG03ReasonNonFinite)
	}
	if zz <= degenerateThreshold || tt <= 0 {
		return unknown(KILCG03ReasonDegenerateCombination)
	}
	denominator := math.Sqrt(zz * tt)
	if !KILCG03isFinite(denominator) || denominator <= 0 {
		return unknown(KILCG03ReasonDegenerateCombination)
	}
	directIC := zt / denominator
	if !KILCG03isFinite(directIC) {
		return unknown(KILCG03ReasonNonFinite)
	}
	if directIC > 1+KILCG03BoundTol || directIC < -1-KILCG03BoundTol {
		return unknown(KILCG03ReasonBounds)
	}
	boundedDirectIC := directIC
	if boundedDirectIC > 1 {
		boundedDirectIC = 1
	}
	if boundedDirectIC < -1 {
		boundedDirectIC = -1
	}
	clamped = clamped || boundedDirectIC != directIC

	if math.Abs(boundedQuadraticIC-boundedDirectIC) > KILCG03ReferenceTol {
		return unknown(KILCG03ReasonReference)
	}

	result := KILCG03Result{
		Status:          KILCG03StatusKnown,
		Reason:          KILCG03ReasonOK,
		Factors:         k,
		Rows:            n,
		CombinedIC:      boundedQuadraticIC,
		DirectIC:        boundedDirectIC,
		ScaledNumerator: scaledNumerator,
		ScaledQuadratic: scaledQuadratic,
		ScaledNorm:      scaledNorm,
		WeightScale:     weightScale,
		Clamped:         clamped,
	}
	if !KILCG03resultFinite(result) {
		return unknown(KILCG03ReasonInternalResult)
	}
	return result
}

// KILCG03workExceeds checks the bounded work estimate for O(k^2*n) Gram
// validation, unit-vector validation, quadratic evaluation, and the direct
// combined-vector recomputation.
func KILCG03workExceeds(n, k int) bool {
	nn := int64(n)
	kk := int64(k)
	pairs := kk * (kk + 1) / 2
	work := pairs*nn + (2*kk+2)*nn + kk*kk
	return work < 0 || work > KILCG03MaxWork
}

// KILCG03unitVectorReason validates the centered unit-L2 contract for one
// vector and returns KILCG03ReasonOK when it holds.
func KILCG03unitVectorReason(values []float64) KILCG03Reason {
	nf := float64(len(values))
	var sum, sumComp, squares, squaresComp float64
	for _, v := range values {
		if !KILCG03isFinite(v) {
			return KILCG03ReasonNonFinite
		}
		sum, sumComp = KILCG03neumaierAdd(sum, sumComp, v)
		squares, squaresComp = KILCG03neumaierAdd(squares, squaresComp, v*v)
	}
	mean := (sum + sumComp) / nf
	norm := math.Sqrt(squares + squaresComp)
	if !KILCG03allFinite(mean, norm) {
		return KILCG03ReasonNonFinite
	}
	if norm <= KILCG03L2Tol {
		return KILCG03ReasonDegenerate
	}
	if math.Abs(mean) > KILCG03CenterTol {
		return KILCG03ReasonCentering
	}
	if math.Abs(norm-1) > KILCG03L2Tol {
		return KILCG03ReasonL2Norm
	}
	return KILCG03ReasonOK
}

// KILCG03compensatedDot returns the Neumaier-compensated dot product.
func KILCG03compensatedDot(a, b []float64) (float64, bool) {
	var sum, comp float64
	for i := range a {
		sum, comp = KILCG03neumaierAdd(sum, comp, a[i]*b[i])
	}
	total := sum + comp
	if !KILCG03isFinite(total) {
		return 0, false
	}
	return total, true
}

// KILCG03isPSD tests symmetric positive semidefiniteness with deterministic
// pivoted Cholesky on a copy of matrix. Negative pivots below tolerance are
// rejected; remaining numerically zero pivots are accepted, so singular
// positive semidefinite matrices are permitted.
func KILCG03isPSD(matrix [][]float64) bool {
	k := len(matrix)
	if k == 0 {
		return true
	}
	work := make([][]float64, k)
	scale := 0.0
	for i := 0; i < k; i++ {
		if len(matrix[i]) != k {
			return false
		}
		work[i] = append([]float64(nil), matrix[i]...)
		if abs := math.Abs(matrix[i][i]); abs > scale {
			scale = abs
		}
	}
	if scale == 0 {
		return true
	}
	tolerance := KILCG03PSDTol * scale

	for step := 0; step < k; step++ {
		pivotIndex := step
		pivot := work[step][step]
		for i := step + 1; i < k; i++ {
			if work[i][i] > pivot {
				pivot = work[i][i]
				pivotIndex = i
			}
		}
		if pivot < -tolerance {
			return false
		}
		if pivot <= tolerance {
			// Remaining Schur complement is numerically zero.
			return true
		}
		if pivotIndex != step {
			work[step], work[pivotIndex] = work[pivotIndex], work[step]
			for i := 0; i < k; i++ {
				work[i][step], work[i][pivotIndex] = work[i][pivotIndex], work[i][step]
			}
			pivot = work[step][step]
		}
		for i := step + 1; i < k; i++ {
			left := work[i][step]
			if left == 0 {
				continue
			}
			for j := step + 1; j < k; j++ {
				work[i][j] -= left * work[j][step] / pivot
			}
		}
	}
	return true
}

// KILCG03isFinite reports whether v is neither NaN nor an infinity.
func KILCG03isFinite(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}

// KILCG03allFinite reports whether every supplied value is finite.
func KILCG03allFinite(values ...float64) bool {
	for _, v := range values {
		if !KILCG03isFinite(v) {
			return false
		}
	}
	return true
}

// KILCG03neumaierAdd performs one Neumaier-compensated addition step.
func KILCG03neumaierAdd(sum, comp, value float64) (float64, float64) {
	next := sum + value
	if math.Abs(sum) >= math.Abs(value) {
		comp += (sum - next) + value
	} else {
		comp += (value - next) + sum
	}
	return next, comp
}

// KILCG03resultFinite validates every derived numeric field of a known result.
func KILCG03resultFinite(result KILCG03Result) bool {
	return KILCG03allFinite(
		result.CombinedIC,
		result.DirectIC,
		result.ScaledNumerator,
		result.ScaledQuadratic,
		result.ScaledNorm,
		result.WeightScale,
	) &&
		result.CombinedIC >= -1 && result.CombinedIC <= 1 &&
		result.DirectIC >= -1 && result.DirectIC <= 1 &&
		result.ScaledQuadratic > 0 && result.ScaledNorm > 0 && result.WeightScale > 0
}
