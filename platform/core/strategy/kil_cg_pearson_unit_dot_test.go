// kil_cg_pearson_unit_dot_test.go
package strategy

import (
	"fmt"
	"math"
	"reflect"
	"testing"
)

// KILCG02testRows returns n unique synthetic row identifiers.
func KILCG02testRows(n int) []string {
	rows := make([]string, n)
	for i := 0; i < n; i++ {
		rows[i] = fmt.Sprintf("row-%05d", i)
	}
	return rows
}

// KILCG02testCenteredUnit centers and normalizes a fresh copy of values to
// the centered unit-L2 convention used by KILCG02.
func KILCG02testCenteredUnit(values []float64) []float64 {
	out := append([]float64(nil), values...)
	n := float64(len(out))
	var sum float64
	for _, v := range out {
		sum += v
	}
	mean := sum / n
	for i := range out {
		out[i] -= mean
	}
	var squares float64
	for _, v := range out {
		squares += v * v
	}
	norm := math.Sqrt(squares)
	for i := range out {
		out[i] /= norm
	}
	return out
}

// KILCG02testCovarianceReference is an independent centered-covariance
// Pearson reference that does not assume or reuse the unit-dot formula.
func KILCG02testCovarianceReference(left, right []float64) float64 {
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

// KILCG02testInput builds a complete synthetic cohort input.
func KILCG02testInput(left, right []float64) KILCG02Input {
	return KILCG02Input{
		CohortID:      "synthetic-cohort",
		Normalization: KILCG02NormalizationCenteredUnitL2,
		RowIDs:        KILCG02testRows(len(left)),
		Left:          left,
		Right:         right,
	}
}

// KILCG02testNegate returns a fresh negated copy.
func KILCG02testNegate(values []float64) []float64 {
	out := make([]float64, len(values))
	for i, v := range values {
		out[i] = -v
	}
	return out
}

// KILCG02testScale returns a fresh scaled copy.
func KILCG02testScale(values []float64, factor float64) []float64 {
	out := make([]float64, len(values))
	for i, v := range values {
		out[i] = v * factor
	}
	return out
}

// TestKILCG02KnownCasesMatchCovarianceReference compares the primitive against
// an independent centered-covariance Pearson reference on finite synthetic
// cases: near +/-1, direct orthogonality, strong cancellation, and sign/scale
// variants.
func TestKILCG02KnownCasesMatchCovarianceReference(t *testing.T) {
	left := KILCG02testCenteredUnit([]float64{1, 2, 4, 7, 11, 16})
	perturbed := make([]float64, len(left))
	for i := range left {
		perturbed[i] = left[i] + 1e-7*float64(i-2)
	}
	rightNearPositive := KILCG02testCenteredUnit(perturbed)

	cases := []struct {
		name  string
		left  []float64
		right []float64
	}{
		{
			name:  "perfect_positive",
			left:  []float64{0.5, 0.5, -0.5, -0.5},
			right: []float64{0.5, 0.5, -0.5, -0.5},
		},
		{
			name:  "perfect_negative",
			left:  []float64{0.5, 0.5, -0.5, -0.5},
			right: []float64{-0.5, -0.5, 0.5, 0.5},
		},
		{
			name:  "near_positive",
			left:  left,
			right: KILCG02testCenteredUnit([]float64{1, 2.1, 4, 6.9, 11, 16}),
		},
		{
			name:  "near_one_tiny_perturbation",
			left:  left,
			right: rightNearPositive,
		},
		{
			name:  "near_negative",
			left:  left,
			right: KILCG02testCenteredUnit([]float64{-1, -2.1, -4, -6.9, -11, -16}),
		},
		{
			name:  "orthogonal",
			left:  []float64{0.5, -0.5, 0.5, -0.5},
			right: []float64{0.5, 0.5, -0.5, -0.5},
		},
		{
			name:  "strong_cancellation",
			left:  []float64{0.5, -0.5, 0.5, -0.5},
			right: []float64{0.5, -0.5, -0.5, 0.5},
		},
		{
			name:  "sign_flip_variant",
			left:  left,
			right: KILCG02testCenteredUnit([]float64{-2, 1, 5, 6, 13, 15}),
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := KILCG02PearsonUnitDot(KILCG02testInput(tc.left, tc.right))
			if got.Status != KILCG02StatusKnown {
				t.Fatalf("status=%q reason=%q, want known", got.Status, got.Reason)
			}
			if got.Rows != len(tc.left) {
				t.Fatalf("Rows=%d, want %d", got.Rows, len(tc.left))
			}
			want := KILCG02testCovarianceReference(tc.left, tc.right)
			if math.Abs(got.Correlation-want) > 1e-12 {
				t.Fatalf("Correlation=%v, independent reference=%v", got.Correlation, want)
			}
			if math.Abs(got.ReferenceCorrelation-want) > 1e-12 {
				t.Fatalf("ReferenceCorrelation=%v, independent reference=%v", got.ReferenceCorrelation, want)
			}
			if math.Abs(got.InnerProduct-want) > 1e-12 {
				t.Fatalf("InnerProduct=%v, independent reference=%v", got.InnerProduct, want)
			}
			if got.Correlation < -1 || got.Correlation > 1 {
				t.Fatalf("Correlation=%v outside [-1,1]", got.Correlation)
			}
			if math.Abs(got.LeftMean) > KILCG02CenterTol || math.Abs(got.RightMean) > KILCG02CenterTol {
				t.Fatalf("means left=%v right=%v exceed centering tolerance", got.LeftMean, got.RightMean)
			}
			if math.Abs(got.LeftL2Norm-1) > KILCG02L2Tol || math.Abs(got.RightL2Norm-1) > KILCG02L2Tol {
				t.Fatalf("L2 norms left=%v right=%v exceed unit tolerance", got.LeftL2Norm, got.RightL2Norm)
			}
		})
	}
}

// TestKILCG02SignAndScaleHandling verifies sign symmetry, rejection of silent
// scaling, and rejection of the standardized-population-variance convention.
func TestKILCG02SignAndScaleHandling(t *testing.T) {
	left := KILCG02testCenteredUnit([]float64{3, 1, 4, 1, 5, 9})
	right := KILCG02testCenteredUnit([]float64{2, 7, 1, 8, 2, 8})

	positive := KILCG02PearsonUnitDot(KILCG02testInput(left, right))
	negative := KILCG02PearsonUnitDot(KILCG02testInput(left, KILCG02testNegate(right)))
	if positive.Status != KILCG02StatusKnown || negative.Status != KILCG02StatusKnown {
		t.Fatalf("expected known results, got positive=%+v negative=%+v", positive.Status, negative.Status)
	}
	if math.Abs(positive.Correlation+negative.Correlation) > 1e-12 {
		t.Fatalf("sign flip: positive=%v negative=%v, want negated", positive.Correlation, negative.Correlation)
	}

	bothNegated := KILCG02PearsonUnitDot(KILCG02testInput(KILCG02testNegate(left), KILCG02testNegate(right)))
	if bothNegated.Status != KILCG02StatusKnown {
		t.Fatalf("both-negated status=%q reason=%q", bothNegated.Status, bothNegated.Reason)
	}
	if math.Abs(bothNegated.Correlation-positive.Correlation) > 1e-12 {
		t.Fatalf("double sign flip: got=%v want=%v", bothNegated.Correlation, positive.Correlation)
	}

	if got := KILCG02PearsonUnitDot(KILCG02testInput(KILCG02testScale(left, 2), right)); got.Status != KILCG02StatusUnknown || got.Reason != KILCG02ReasonL2Norm {
		t.Fatalf("scaled by 2: status=%q reason=%q, want unknown/%q", got.Status, got.Reason, KILCG02ReasonL2Norm)
	}
	if got := KILCG02PearsonUnitDot(KILCG02testInput(KILCG02testScale(left, 0.5), right)); got.Status != KILCG02StatusUnknown || got.Reason != KILCG02ReasonL2Norm {
		t.Fatalf("scaled by 0.5: status=%q reason=%q, want unknown/%q", got.Status, got.Reason, KILCG02ReasonL2Norm)
	}

	mixed := KILCG02testInput(left, right)
	mixed.Normalization = KILCG02NormalizationStandardizedPop
	if got := KILCG02PearsonUnitDot(mixed); got.Status != KILCG02StatusUnknown || got.Reason != KILCG02ReasonNormalization {
		t.Fatalf("standardized declaration: status=%q reason=%q, want unknown/%q", got.Status, got.Reason, KILCG02ReasonNormalization)
	}
}

// TestKILCG02InvalidInputsReturnUnknown exercises adversarial and degenerate
// cases. Every unknown result must carry no partial numeric data.
func TestKILCG02InvalidInputsReturnUnknown(t *testing.T) {
	left := KILCG02testCenteredUnit([]float64{1, 2, 3, 4})
	right := KILCG02testCenteredUnit([]float64{4, 3, 2, 1})
	valid := func() KILCG02Input {
		// Fresh copies prevent one case's mutation from corrupting another.
		in := KILCG02testInput(left, right)
		in.Left = append([]float64(nil), left...)
		in.Right = append([]float64(nil), right...)
		return in
	}

	cases := []struct {
		name   string
		mutate func(*KILCG02Input)
		reason KILCG02Reason
	}{
		{
			name:   "row_length_mismatch",
			mutate: func(in *KILCG02Input) { in.Right = in.Right[:2] },
			reason: KILCG02ReasonRowMismatch,
		},
		{
			name:   "row_id_length_mismatch",
			mutate: func(in *KILCG02Input) { in.RowIDs = in.RowIDs[:2] },
			reason: KILCG02ReasonRowMismatch,
		},
		{
			name: "too_few_rows",
			mutate: func(in *KILCG02Input) {
				in.Left = in.Left[:1]
				in.Right = in.Right[:1]
				in.RowIDs = in.RowIDs[:1]
			},
			reason: KILCG02ReasonRowMismatch,
		},
		{
			name:   "empty_cohort_id",
			mutate: func(in *KILCG02Input) { in.CohortID = "" },
			reason: KILCG02ReasonIdentity,
		},
		{
			name:   "duplicate_row_id",
			mutate: func(in *KILCG02Input) { in.RowIDs[1] = in.RowIDs[0] },
			reason: KILCG02ReasonIdentity,
		},
		{
			name:   "empty_row_id",
			mutate: func(in *KILCG02Input) { in.RowIDs[2] = "" },
			reason: KILCG02ReasonIdentity,
		},
		{
			name:   "unsupported_normalization",
			mutate: func(in *KILCG02Input) { in.Normalization = KILCG02NormalizationStandardizedPop },
			reason: KILCG02ReasonNormalization,
		},
		{
			name:   "incomplete_support",
			mutate: func(in *KILCG02Input) { in.Support = []bool{true, true, false, true} },
			reason: KILCG02ReasonSupport,
		},
		{
			name:   "all_support_false",
			mutate: func(in *KILCG02Input) { in.Support = []bool{false, false, false, false} },
			reason: KILCG02ReasonSupport,
		},
		{
			name:   "support_length_mismatch",
			mutate: func(in *KILCG02Input) { in.Support = []bool{true, true} },
			reason: KILCG02ReasonSupport,
		},
		{
			name:   "nan_left",
			mutate: func(in *KILCG02Input) { in.Left[1] = math.NaN() },
			reason: KILCG02ReasonNonFinite,
		},
		{
			name:   "inf_right",
			mutate: func(in *KILCG02Input) { in.Right[2] = math.Inf(1) },
			reason: KILCG02ReasonNonFinite,
		},
		{
			name:   "not_centered",
			mutate: func(in *KILCG02Input) { in.Left = []float64{0.75, 0.25, 0.25, -0.25} },
			reason: KILCG02ReasonCentering,
		},
		{
			name:   "constant_nonzero",
			mutate: func(in *KILCG02Input) { in.Left = []float64{1, 1, 1, 1} },
			reason: KILCG02ReasonCentering,
		},
		{
			name:   "wrong_l2_norm",
			mutate: func(in *KILCG02Input) { in.Left = KILCG02testScale(left, 1.5) },
			reason: KILCG02ReasonL2Norm,
		},
		{
			name:   "zero_vector",
			mutate: func(in *KILCG02Input) { in.Left = []float64{0, 0, 0, 0} },
			reason: KILCG02ReasonDegenerate,
		},
		{
			name: "work_cap",
			mutate: func(in *KILCG02Input) {
				n := KILCG02MaxRows + 1
				in.RowIDs = KILCG02testRows(n)
				in.Left = make([]float64, n)
				in.Right = make([]float64, n)
			},
			reason: KILCG02ReasonWorkCap,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			in := valid()
			tc.mutate(&in)
			got := KILCG02PearsonUnitDot(in)
			if got.Status != KILCG02StatusUnknown {
				t.Fatalf("status=%q reason=%q, want unknown", got.Status, got.Reason)
			}
			if got.Reason != tc.reason {
				t.Fatalf("reason=%q, want %q", got.Reason, tc.reason)
			}
			if got.Rows != 0 ||
				got.Correlation != 0 ||
				got.InnerProduct != 0 ||
				got.ReferenceCorrelation != 0 ||
				got.LeftMean != 0 ||
				got.RightMean != 0 ||
				got.LeftL2Norm != 0 ||
				got.RightL2Norm != 0 ||
				got.Clamped {
				t.Fatalf("unknown result carried partial data: %+v", got)
			}
		})
	}
}

// TestKILCG02NoCallerMutation verifies that the primitive does not modify any
// caller-supplied slice.
func TestKILCG02NoCallerMutation(t *testing.T) {
	in := KILCG02Input{
		CohortID:      "immutable-cohort",
		Normalization: KILCG02NormalizationCenteredUnitL2,
		RowIDs:        KILCG02testRows(6),
		Support:       []bool{true, true, true, true, true, true},
		Left:          KILCG02testCenteredUnit([]float64{1, 2, 3, 4, 5, 6}),
		Right:         KILCG02testCenteredUnit([]float64{6, 5, 4, 3, 2, 1}),
	}
	leftCopy := append([]float64(nil), in.Left...)
	rightCopy := append([]float64(nil), in.Right...)
	rowsCopy := append([]string(nil), in.RowIDs...)
	supportCopy := append([]bool(nil), in.Support...)

	got := KILCG02PearsonUnitDot(in)
	if got.Status != KILCG02StatusKnown {
		t.Fatalf("status=%q reason=%q, want known", got.Status, got.Reason)
	}
	if !reflect.DeepEqual(in.Left, leftCopy) {
		t.Fatalf("Left mutated: got %v want %v", in.Left, leftCopy)
	}
	if !reflect.DeepEqual(in.Right, rightCopy) {
		t.Fatalf("Right mutated: got %v want %v", in.Right, rightCopy)
	}
	if !reflect.DeepEqual(in.RowIDs, rowsCopy) {
		t.Fatalf("RowIDs mutated: got %v want %v", in.RowIDs, rowsCopy)
	}
	if !reflect.DeepEqual(in.Support, supportCopy) {
		t.Fatalf("Support mutated: got %v want %v", in.Support, supportCopy)
	}
}

// TestKILCG02GeneratedReferenceAgreement checks deterministic generated
// cohorts against the independent centered-covariance reference.
func TestKILCG02GeneratedReferenceAgreement(t *testing.T) {
	for _, n := range []int{4, 5, 8, 16, 31, 64, 257} {
		leftValues := make([]float64, n)
		rightValues := make([]float64, n)
		for i := 0; i < n; i++ {
			fi := float64(i + 1)
			leftValues[i] = math.Sin(fi*0.37) + 0.15*float64(i%3)
			rightValues[i] = math.Cos(fi*0.53) - 0.2*float64(i%5)
		}
		left := KILCG02testCenteredUnit(leftValues)
		right := KILCG02testCenteredUnit(rightValues)
		got := KILCG02PearsonUnitDot(KILCG02testInput(left, right))
		if got.Status != KILCG02StatusKnown {
			t.Fatalf("n=%d status=%q reason=%q, want known", n, got.Status, got.Reason)
		}
		want := KILCG02testCovarianceReference(left, right)
		if math.Abs(got.Correlation-want) > 1e-9 {
			t.Fatalf("n=%d Correlation=%v want reference=%v", n, got.Correlation, want)
		}
	}
}
