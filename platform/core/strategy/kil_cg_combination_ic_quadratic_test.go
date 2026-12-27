// kil_cg_combination_ic_quadratic_test.go
package strategy

import (
	"fmt"
	"math"
	"reflect"
	"testing"
)

// KILCG03testRows returns n unique synthetic row identifiers.
func KILCG03testRows(n int) []string {
	rows := make([]string, n)
	for i := 0; i < n; i++ {
		rows[i] = fmt.Sprintf("row-%05d", i)
	}
	return rows
}

// KILCG03testBasis returns three centered unit-L2 vectors on four rows that
// are mutually orthogonal (an orthonormal basis of the centered subspace).
func KILCG03testBasis() ([]float64, []float64, []float64) {
	return []float64{0.5, 0.5, -0.5, -0.5},
		[]float64{0.5, -0.5, 0.5, -0.5},
		[]float64{0.5, -0.5, -0.5, 0.5}
}

// KILCG03testTarget builds a centered unit-L2 target whose correlation with
// c0 is a and with c1 is b, using the third orthogonal basis vector for the
// remaining unit length.
func KILCG03testTarget(c0, c1, c2 []float64, a, b float64) []float64 {
	remainder := 1 - a*a - b*b
	if remainder < 0 {
		remainder = 0
	}
	c := math.Sqrt(remainder)
	out := make([]float64, len(c0))
	for i := range out {
		out[i] = a*c0[i] + b*c1[i] + c*c2[i]
	}
	return out
}

// KILCG03testIdentity returns a k-by-k identity correlation matrix.
func KILCG03testIdentity(k int) [][]float64 {
	out := make([][]float64, k)
	for i := 0; i < k; i++ {
		out[i] = make([]float64, k)
		out[i][i] = 1
	}
	return out
}

// KILCG03testInput builds one complete synthetic cohort input.
func KILCG03testInput(columns [][]float64, target []float64, corr [][]float64, cross []float64, weights []float64) KILCG03Input {
	return KILCG03Input{
		CohortID:      "synthetic-cohort",
		Normalization: KILCG03NormalizationCenteredUnitL2,
		RowIDs:        KILCG03testRows(len(target)),
		Columns:       columns,
		Target:        target,
		Correlation:   corr,
		CrossCorr:     cross,
		Weights:       weights,
	}
}

// KILCG03testCovarianceCorrelation is an independent centered-covariance
// Pearson reference.
func KILCG03testCovarianceCorrelation(left, right []float64) float64 {
	n := float64(len(left))
	var meanLeft, meanRight float64
	for i := range left {
		meanLeft += left[i]
		meanRight += right[i]
	}
	meanLeft /= n
	meanRight /= n
	var sxx, syy, sxy float64
	for i := range left {
		dx := left[i] - meanLeft
		dy := right[i] - meanRight
		sxx += dx * dx
		syy += dy * dy
		sxy += dx * dy
	}
	return sxy / math.Sqrt(sxx*syy)
}

// KILCG03testDirectPearson forms the combined vector directly and computes
// its centered Pearson correlation with the target.
func KILCG03testDirectPearson(columns [][]float64, target []float64, weights []float64) float64 {
	n := len(target)
	combined := make([]float64, n)
	for i := range columns {
		for row := 0; row < n; row++ {
			combined[row] += weights[i] * columns[i][row]
		}
	}
	return KILCG03testCovarianceCorrelation(combined, target)
}

// KILCG03testDeepCopyColumns copies a [][]float64 without aliasing.
func KILCG03testDeepCopyColumns(columns [][]float64) [][]float64 {
	out := make([][]float64, len(columns))
	for i := range columns {
		out[i] = append([]float64(nil), columns[i]...)
	}
	return out
}

// TestKILCG03QuadraticMatchesDirectReference checks the quadratic combination
// IC against an independent direct combined-vector Pearson recomputation.
func TestKILCG03QuadraticMatchesDirectReference(t *testing.T) {
	c0, c1, c2 := KILCG03testBasis()

	twoColumnTarget := KILCG03testTarget(c0, c1, c2, 0.8, 0.2)
	threeColumnTarget := KILCG03testTarget(c0, c1, c2, 0.5, 0.5)
	singleTarget := KILCG03testTarget(c0, c1, c2, 0.8, 0.0)

	cases := []struct {
		name    string
		columns [][]float64
		target  []float64
		corr    [][]float64
		cross   []float64
		weights []float64
	}{
		{
			name:    "two_columns_positive_weights",
			columns: [][]float64{c0, c1},
			target:  twoColumnTarget,
			corr:    KILCG03testIdentity(2),
			cross:   []float64{0.8, 0.2},
			weights: []float64{1, 1},
		},
		{
			name:    "two_columns_negative_weight",
			columns: [][]float64{c0, c1},
			target:  twoColumnTarget,
			corr:    KILCG03testIdentity(2),
			cross:   []float64{0.8, 0.2},
			weights: []float64{1, -1},
		},
		{
			name:    "three_columns_mixed_weights",
			columns: [][]float64{c0, c1, c2},
			target:  threeColumnTarget,
			corr:    KILCG03testIdentity(3),
			cross:   []float64{0.5, 0.5, math.Sqrt(0.5)},
			weights: []float64{1, 2, -1},
		},
		{
			name:    "single_column_negative_weight",
			columns: [][]float64{c0},
			target:  singleTarget,
			corr:    [][]float64{{1}},
			cross:   []float64{0.8},
			weights: []float64{-1},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := KILCG03CombinationIC(KILCG03testInput(tc.columns, tc.target, tc.corr, tc.cross, tc.weights))
			if got.Status != KILCG03StatusKnown {
				t.Fatalf("status=%q reason=%q, want known", got.Status, got.Reason)
			}
			want := KILCG03testDirectPearson(tc.columns, tc.target, tc.weights)
			if math.Abs(got.CombinedIC-want) > 1e-12 {
				t.Fatalf("CombinedIC=%v, independent direct reference=%v", got.CombinedIC, want)
			}
			if math.Abs(got.DirectIC-want) > 1e-12 {
				t.Fatalf("DirectIC=%v, independent direct reference=%v", got.DirectIC, want)
			}
			if got.CombinedIC < -1 || got.CombinedIC > 1 {
				t.Fatalf("CombinedIC=%v outside [-1,1]", got.CombinedIC)
			}
			if got.Factors != len(tc.columns) || got.Rows != len(tc.target) {
				t.Fatalf("Factors=%d Rows=%d, want %d/%d", got.Factors, got.Rows, len(tc.columns), len(tc.target))
			}
			expectedScale := 0.0
			for _, w := range tc.weights {
				if abs := math.Abs(w); abs > expectedScale {
					expectedScale = abs
				}
			}
			if math.Abs(got.WeightScale-expectedScale) > 1e-12 {
				t.Fatalf("WeightScale=%v, want %v", got.WeightScale, expectedScale)
			}
		})
	}
}

// TestKILCG03DuplicateColumnsAndSingularMatrix covers duplicate columns with
// canceling weights (explicit UNKNOWN) and singular C with a valid
// combination (known result).
func TestKILCG03DuplicateColumnsAndSingularMatrix(t *testing.T) {
	c0, c1, c2 := KILCG03testBasis()
	target := KILCG03testTarget(c0, c1, c2, 0.8, 0.0)
	corr := [][]float64{{1, 1}, {1, 1}}
	cross := []float64{0.8, 0.8}

	valid := KILCG03CombinationIC(KILCG03testInput(
		[][]float64{c0, c0}, target, corr, cross, []float64{1, 1}))
	if valid.Status != KILCG03StatusKnown {
		t.Fatalf("singular matrix valid combination: status=%q reason=%q", valid.Status, valid.Reason)
	}
	want := KILCG03testDirectPearson([][]float64{c0, c0}, target, []float64{1, 1})
	if math.Abs(valid.CombinedIC-want) > 1e-12 {
		t.Fatalf("singular matrix CombinedIC=%v, want %v", valid.CombinedIC, want)
	}
	if math.Abs(valid.CombinedIC-0.8) > 1e-12 {
		t.Fatalf("duplicate columns valid IC=%v, want 0.8", valid.CombinedIC)
	}

	cancelled := KILCG03CombinationIC(KILCG03testInput(
		[][]float64{c0, c0}, target, corr, cross, []float64{1, -1}))
	if cancelled.Status != KILCG03StatusUnknown || cancelled.Reason != KILCG03ReasonDegenerateCombination {
		t.Fatalf("canceling weights: status=%q reason=%q, want unknown/%q",
			cancelled.Status, cancelled.Reason, KILCG03ReasonDegenerateCombination)
	}
	if cancelled.CombinedIC != 0 || cancelled.DirectIC != 0 || cancelled.ScaledNorm != 0 {
		t.Fatalf("canceling weights produced partial data: %+v", cancelled)
	}

	zeroWeights := KILCG03CombinationIC(KILCG03testInput(
		[][]float64{c0, c0}, target, corr, cross, []float64{0, 0}))
	if zeroWeights.Status != KILCG03StatusUnknown || zeroWeights.Reason != KILCG03ReasonDegenerateCombination {
		t.Fatalf("zero weights: status=%q reason=%q, want unknown/%q",
			zeroWeights.Status, zeroWeights.Reason, KILCG03ReasonDegenerateCombination)
	}
}

// TestKILCG03NegativeAndScaleInvariance verifies negative weights, sign
// invariance, and positive scaling invariance including extreme finite scales.
func TestKILCG03NegativeAndScaleInvariance(t *testing.T) {
	c0, c1, c2 := KILCG03testBasis()
	target := KILCG03testTarget(c0, c1, c2, 0.8, 0.2)
	columns := [][]float64{c0, c1}
	corr := KILCG03testIdentity(2)
	cross := []float64{0.8, 0.2}

	base := KILCG03CombinationIC(KILCG03testInput(columns, target, corr, cross, []float64{1, 2}))
	if base.Status != KILCG03StatusKnown {
		t.Fatalf("base: status=%q reason=%q", base.Status, base.Reason)
	}

	negated := KILCG03CombinationIC(KILCG03testInput(columns, target, corr, cross, []float64{-1, -2}))
	if negated.Status != KILCG03StatusKnown {
		t.Fatalf("negated: status=%q reason=%q", negated.Status, negated.Reason)
	}
	if math.Abs(negated.CombinedIC+base.CombinedIC) > 1e-12 {
		t.Fatalf("sign flip: base=%v negated=%v, want negated result", base.CombinedIC, negated.CombinedIC)
	}

	for _, tc := range []struct {
		name    string
		weights []float64
		negate  bool
	}{
		{name: "tiny_scale", weights: []float64{1e-300, 2e-300}},
		{name: "huge_scale", weights: []float64{1e300, 2e300}},
		{name: "huge_negative_scale", weights: []float64{-1e300, -2e300}, negate: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := KILCG03CombinationIC(KILCG03testInput(columns, target, corr, cross, tc.weights))
			if got.Status != KILCG03StatusKnown {
				t.Fatalf("status=%q reason=%q, want known", got.Status, got.Reason)
			}
			want := base.CombinedIC
			if tc.negate {
				want = -want
			}
			if math.Abs(got.CombinedIC-want) > 1e-12 {
				t.Fatalf("CombinedIC=%v, want scale-invariant %v", got.CombinedIC, want)
			}
			if got.Clamped {
				t.Fatalf("unexpected clamp on scale-invariant fixture: %+v", got)
			}
		})
	}
}

// TestKILCG03RejectsInvalidInputs exercises dimension, identity, support,
// non-finite, normalization, matrix, non-PSD, inconsistency, and work-cap
// failures. Unknown results must carry no partial numeric data.
func TestKILCG03RejectsInvalidInputs(t *testing.T) {
	c0, c1, c2 := KILCG03testBasis()
	target := KILCG03testTarget(c0, c1, c2, 0.8, 0.2)
	valid := func() KILCG03Input {
		// Fresh copies prevent one case's mutation from corrupting another.
		return KILCG03testInput(
			KILCG03testDeepCopyColumns([][]float64{c0, c1}),
			append([]float64(nil), target...),
			KILCG03testIdentity(2),
			[]float64{0.8, 0.2},
			[]float64{1, 1},
		)
	}

	// A valid three-column fixture for non-PSD and inconsistency cases.
	threeColumn := func() KILCG03Input {
		return KILCG03testInput(
			KILCG03testDeepCopyColumns([][]float64{c0, c1, c2}),
			append([]float64(nil), c0...),
			KILCG03testIdentity(3),
			[]float64{1, 0, 0},
			[]float64{1, 1, 1},
		)
	}

	cases := []struct {
		name   string
		mutate func(*KILCG03Input)
		reason KILCG03Reason
	}{
		{
			name:   "unsupported_normalization",
			mutate: func(in *KILCG03Input) { in.Normalization = KILCG03NormalizationStandardizedPop },
			reason: KILCG03ReasonNormalization,
		},
		{
			name:   "zero_factors",
			mutate: func(in *KILCG03Input) { in.Columns = nil },
			reason: KILCG03ReasonDimension,
		},
		{
			name:   "target_row_mismatch",
			mutate: func(in *KILCG03Input) { in.Target = in.Target[:2] },
			reason: KILCG03ReasonRowMismatch,
		},
		{
			name:   "column_row_mismatch",
			mutate: func(in *KILCG03Input) { in.Columns[0] = in.Columns[0][:2] },
			reason: KILCG03ReasonRowMismatch,
		},
		{
			name:   "row_id_mismatch",
			mutate: func(in *KILCG03Input) { in.RowIDs = in.RowIDs[:2] },
			reason: KILCG03ReasonRowMismatch,
		},
		{
			name:   "corr_outer_dimension_mismatch",
			mutate: func(in *KILCG03Input) { in.Correlation = in.Correlation[:1] },
			reason: KILCG03ReasonDimension,
		},
		{
			name:   "corr_inner_dimension_mismatch",
			mutate: func(in *KILCG03Input) { in.Correlation[0] = in.Correlation[0][:1] },
			reason: KILCG03ReasonDimension,
		},
		{
			name:   "cross_dimension_mismatch",
			mutate: func(in *KILCG03Input) { in.CrossCorr = in.CrossCorr[:1] },
			reason: KILCG03ReasonDimension,
		},
		{
			name:   "weights_dimension_mismatch",
			mutate: func(in *KILCG03Input) { in.Weights = in.Weights[:1] },
			reason: KILCG03ReasonDimension,
		},
		{
			name:   "empty_cohort_id",
			mutate: func(in *KILCG03Input) { in.CohortID = "" },
			reason: KILCG03ReasonIdentity,
		},
		{
			name:   "duplicate_row_id",
			mutate: func(in *KILCG03Input) { in.RowIDs[1] = in.RowIDs[0] },
			reason: KILCG03ReasonIdentity,
		},
		{
			name:   "empty_row_id",
			mutate: func(in *KILCG03Input) { in.RowIDs[2] = "" },
			reason: KILCG03ReasonIdentity,
		},
		{
			name:   "incomplete_support",
			mutate: func(in *KILCG03Input) { in.Support = []bool{true, false, true, true} },
			reason: KILCG03ReasonSupport,
		},
		{
			name:   "support_length_mismatch",
			mutate: func(in *KILCG03Input) { in.Support = []bool{true} },
			reason: KILCG03ReasonSupport,
		},
		{
			name:   "nan_target",
			mutate: func(in *KILCG03Input) { in.Target[1] = math.NaN() },
			reason: KILCG03ReasonNonFinite,
		},
		{
			name:   "inf_column",
			mutate: func(in *KILCG03Input) { in.Columns[0][2] = math.Inf(-1) },
			reason: KILCG03ReasonNonFinite,
		},
		{
			name:   "nan_correlation",
			mutate: func(in *KILCG03Input) { in.Correlation[0][1] = math.NaN() },
			reason: KILCG03ReasonNonFinite,
		},
		{
			name:   "inf_cross",
			mutate: func(in *KILCG03Input) { in.CrossCorr[1] = math.Inf(1) },
			reason: KILCG03ReasonNonFinite,
		},
		{
			name:   "nan_weight",
			mutate: func(in *KILCG03Input) { in.Weights[1] = math.NaN() },
			reason: KILCG03ReasonNonFinite,
		},
		{
			name:   "non_centered_column",
			mutate: func(in *KILCG03Input) { in.Columns[0] = []float64{0.75, 0.25, 0.25, -0.25} },
			reason: KILCG03ReasonCentering,
		},
		{
			name:   "scaled_column_wrong_l2",
			mutate: func(in *KILCG03Input) { in.Columns[0] = []float64{1, 1, -1, -1} },
			reason: KILCG03ReasonL2Norm,
		},
		{
			name:   "zero_target",
			mutate: func(in *KILCG03Input) { in.Target = []float64{0, 0, 0, 0} },
			reason: KILCG03ReasonDegenerate,
		},
		{
			name:   "zero_column",
			mutate: func(in *KILCG03Input) { in.Columns[0] = []float64{0, 0, 0, 0} },
			reason: KILCG03ReasonDegenerate,
		},
		{
			name:   "corr_diagonal_not_one",
			mutate: func(in *KILCG03Input) { in.Correlation[0][0] = 0.9 },
			reason: KILCG03ReasonMatrixInvalid,
		},
		{
			name:   "corr_asymmetric",
			mutate: func(in *KILCG03Input) { in.Correlation[0][1] = 0.5; in.Correlation[1][0] = -0.5 },
			reason: KILCG03ReasonMatrixInvalid,
		},
		{
			name: "corr_out_of_bounds",
			mutate: func(in *KILCG03Input) {
				in.Correlation[0][1] = 1.1
				in.Correlation[1][0] = 1.1
			},
			reason: KILCG03ReasonMatrixInvalid,
		},
		{
			name:   "cross_out_of_bounds",
			mutate: func(in *KILCG03Input) { in.CrossCorr[0] = 1.5 },
			reason: KILCG03ReasonMatrixInvalid,
		},
		{
			name: "non_psd_correlation",
			mutate: func(in *KILCG03Input) {
				*in = threeColumn()
				in.Correlation = [][]float64{
					{1, 0.9, 0.9},
					{0.9, 1, -0.9},
					{0.9, -0.9, 1},
				}
			},
			reason: KILCG03ReasonNonPSD,
		},
		{
			name: "augmented_matrix_not_psd",
			mutate: func(in *KILCG03Input) {
				in.CrossCorr = []float64{1, 1}
			},
			reason: KILCG03ReasonNonPSD,
		},
		{
			name:   "cross_inconsistent_with_raw",
			mutate: func(in *KILCG03Input) { in.CrossCorr = []float64{0.4, 0.6} },
			reason: KILCG03ReasonInconsistent,
		},
		{
			name: "correlation_inconsistent_with_raw",
			mutate: func(in *KILCG03Input) {
				in.Correlation[0][1] = 0.3
				in.Correlation[1][0] = 0.3
			},
			reason: KILCG03ReasonInconsistent,
		},
		{
			name:   "all_weights_zero",
			mutate: func(in *KILCG03Input) { in.Weights = []float64{0, 0} },
			reason: KILCG03ReasonDegenerateCombination,
		},
		{
			name: "work_cap",
			mutate: func(in *KILCG03Input) {
				k := KILCG03MaxFactors
				n := 2000
				columns := make([][]float64, k)
				for i := 0; i < k; i++ {
					columns[i] = make([]float64, n)
				}
				*in = KILCG03Input{
					CohortID:      "over-cap",
					Normalization: KILCG03NormalizationCenteredUnitL2,
					RowIDs:        KILCG03testRows(n),
					Columns:       columns,
					Target:        make([]float64, n),
					Correlation:   KILCG03testIdentity(k),
					CrossCorr:     make([]float64, k),
					Weights:       make([]float64, k),
				}
			},
			reason: KILCG03ReasonWorkCap,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			in := valid()
			tc.mutate(&in)
			got := KILCG03CombinationIC(in)
			if got.Status != KILCG03StatusUnknown {
				t.Fatalf("status=%q reason=%q, want unknown", got.Status, got.Reason)
			}
			if got.Reason != tc.reason {
				t.Fatalf("reason=%q, want %q", got.Reason, tc.reason)
			}
			if got.Factors != 0 ||
				got.Rows != 0 ||
				got.CombinedIC != 0 ||
				got.DirectIC != 0 ||
				got.ScaledNumerator != 0 ||
				got.ScaledQuadratic != 0 ||
				got.ScaledNorm != 0 ||
				got.WeightScale != 0 ||
				got.Clamped {
				t.Fatalf("unknown result carried partial data: %+v", got)
			}
		})
	}
}

// TestKILCG03NoCallerMutation verifies that no caller-supplied slice is
// modified.
func TestKILCG03NoCallerMutation(t *testing.T) {
	c0, c1, c2 := KILCG03testBasis()
	target := KILCG03testTarget(c0, c1, c2, 0.8, 0.2)
	in := KILCG03Input{
		CohortID:      "immutable-cohort",
		Normalization: KILCG03NormalizationCenteredUnitL2,
		RowIDs:        KILCG03testRows(len(target)),
		Support:       []bool{true, true, true, true},
		Columns:       [][]float64{append([]float64(nil), c0...), append([]float64(nil), c1...)},
		Target:        append([]float64(nil), target...),
		Correlation:   KILCG03testIdentity(2),
		CrossCorr:     []float64{0.8, 0.2},
		Weights:       []float64{1, -2},
	}

	columnsCopy := KILCG03testDeepCopyColumns(in.Columns)
	targetCopy := append([]float64(nil), in.Target...)
	corrCopy := KILCG03testDeepCopyColumns(in.Correlation)
	crossCopy := append([]float64(nil), in.CrossCorr...)
	weightsCopy := append([]float64(nil), in.Weights...)
	rowsCopy := append([]string(nil), in.RowIDs...)
	supportCopy := append([]bool(nil), in.Support...)

	got := KILCG03CombinationIC(in)
	if got.Status != KILCG03StatusKnown {
		t.Fatalf("status=%q reason=%q, want known", got.Status, got.Reason)
	}
	if !reflect.DeepEqual(in.Columns, columnsCopy) {
		t.Fatalf("Columns mutated")
	}
	if !reflect.DeepEqual(in.Target, targetCopy) {
		t.Fatalf("Target mutated")
	}
	if !reflect.DeepEqual(in.Correlation, corrCopy) {
		t.Fatalf("Correlation mutated")
	}
	if !reflect.DeepEqual(in.CrossCorr, crossCopy) {
		t.Fatalf("CrossCorr mutated")
	}
	if !reflect.DeepEqual(in.Weights, weightsCopy) {
		t.Fatalf("Weights mutated")
	}
	if !reflect.DeepEqual(in.RowIDs, rowsCopy) {
		t.Fatalf("RowIDs mutated")
	}
	if !reflect.DeepEqual(in.Support, supportCopy) {
		t.Fatalf("Support mutated")
	}
}

// TestKILCG03DeterministicGrid checks deterministic repeated evaluation and
// direct-reference agreement over a grid of targets and weight patterns.
func TestKILCG03DeterministicGrid(t *testing.T) {
	c0, c1, c2 := KILCG03testBasis()
	columns := [][]float64{c0, c1}
	corr := KILCG03testIdentity(2)
	weightPatterns := [][]float64{
		{1, 1},
		{2, -3},
		{-0.5, 4},
		{0, 1},
	}
	aValues := []float64{0.0, 0.2, 0.5, 0.6, 0.8}
	bValues := []float64{-0.4, 0.0, 0.3, 0.6, 0.7}

	for _, a := range aValues {
		for _, b := range bValues {
			if a*a+b*b > 1 {
				continue
			}
			target := KILCG03testTarget(c0, c1, c2, a, b)
			cross := []float64{a, b}
			for _, weights := range weightPatterns {
				in := KILCG03testInput(columns, target, corr, cross, weights)
				first := KILCG03CombinationIC(in)
				if first.Status != KILCG03StatusKnown {
					t.Fatalf("a=%v b=%v weights=%v: status=%q reason=%q",
						a, b, weights, first.Status, first.Reason)
				}
				want := KILCG03testDirectPearson(columns, target, weights)
				if math.Abs(first.CombinedIC-want) > 1e-12 {
					t.Fatalf("a=%v b=%v weights=%v: CombinedIC=%v want %v",
						a, b, weights, first.CombinedIC, want)
				}
				second := KILCG03CombinationIC(in)
				if !reflect.DeepEqual(first, second) {
					t.Fatalf("a=%v b=%v weights=%v: non-deterministic result %+v vs %+v",
						a, b, weights, first, second)
				}
			}
		}
	}
}
