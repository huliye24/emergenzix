package strategy

import (
	"math"
	"reflect"
	"strings"
	"testing"
	"time"
)

// KILNE18 focused tests for the incremental ridge primitive. All fixtures are
// synthetic, caller-supplied and frozen; no clock, network or filesystem access.

func KILNE18kilne18TestLimits() KILNE18Limits {
	return KILNE18Limits{
		MaxRows:      256,
		MaxFeatures:  32,
		MaxWork:      1_000_000,
		MaxCondition: 1e12,
	}
}

func KILNE18kilne18TestUTC() time.Time {
	return time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
}

func KILNE18kilne18TestMatrix(rows [][]float64, y []float64, features, rowIDs []string) KILNE18Matrix {
	return KILNE18Matrix{
		RowIDs:         rowIDs,
		Features:       features,
		Rows:           rows,
		Targets:        y,
		Source:         "synthetic-kline18-fixture",
		AvailableAtUTC: KILNE18kilne18TestUTC(),
	}
}

func KILNE18kilne18CopyTestMatrix(m KILNE18Matrix) KILNE18Matrix {
	out := m
	out.RowIDs = append([]string(nil), m.RowIDs...)
	out.Features = append([]string(nil), m.Features...)
	out.Targets = append([]float64(nil), m.Targets...)
	out.Rows = make([][]float64, len(m.Rows))
	for i := range m.Rows {
		out.Rows[i] = append([]float64(nil), m.Rows[i]...)
	}
	return out
}

// kilne18SyntheticMatrix builds a deterministic frozen fixture with an exact
// linear target plus tiny deterministic perturbation.
func KILNE18kilne18SyntheticMatrix(rows, feats int, seed uint64) KILNE18Matrix {
	state := seed
	next := func() float64 {
		state = state*6364136223846793005 + 1442695040888963407
		return (float64(state>>11)/float64(uint64(1)<<53))*2 - 1
	}
	features := make([]string, feats)
	for j := 0; j < feats; j++ {
		features[j] = "f" + KILNE18kilne18FormatFloat(float64(j))
	}
	matrixRows := make([][]float64, rows)
	targets := make([]float64, rows)
	rowIDs := make([]string, rows)
	for r := 0; r < rows; r++ {
		row := make([]float64, feats)
		y := 0.0
		for j := 0; j < feats; j++ {
			v := next()
			row[j] = v
			y += float64(j+1) * v
		}
		y += 0.05 * next()
		matrixRows[r] = row
		targets[r] = y
		rowIDs[r] = "r" + KILNE18kilne18FormatFloat(float64(r))
	}
	return KILNE18kilne18TestMatrix(matrixRows, targets, features, rowIDs)
}

func TestKILNE18AnalyticRidge(t *testing.T) {
	base := KILNE18kilne18TestMatrix(
		[][]float64{{1, 0}, {0, 1}, {1, 1}},
		[]float64{1, 2, 3},
		[]string{"f0", "f1"},
		[]string{"r0", "r1", "r2"},
	)
	limits := KILNE18kilne18TestLimits()

	direct, status, reason := KILNE18FitDirect(base, 1.0, limits)
	if status != KILNE18StatusOK {
		t.Fatalf("direct fit failed: %s: %s", status, reason)
	}
	want := []float64{0.875, 1.375}
	if !KILNE18WithinTolerance(direct.Beta, want, KILNE18CompareTolerance) {
		t.Fatalf("analytic ridge beta = %v, want %v", direct.Beta, want)
	}
	if math.IsNaN(direct.ConditionEstimate) || math.IsInf(direct.ConditionEstimate, 0) || direct.ConditionEstimate <= 0 {
		t.Fatalf("condition estimate must be finite positive, got %v", direct.ConditionEstimate)
	}

	// Incremental path: build sufficient statistics from the one-feature base,
	// then add the second feature.
	base1 := KILNE18kilne18TestMatrix(
		[][]float64{{1}, {0}, {1}},
		[]float64{1, 2, 3},
		[]string{"f0"},
		[]string{"r0", "r1", "r2"},
	)
	gram, status, reason := KILNE18BuildGram(base1, limits)
	if status != KILNE18StatusOK {
		t.Fatalf("base gram failed: %s: %s", status, reason)
	}
	aug, status, reason := KILNE18ExtendMatrix(base1, "f1", []float64{0, 1, 1})
	if status != KILNE18StatusOK {
		t.Fatalf("extend failed: %s: %s", status, reason)
	}
	extended, status, reason := KILNE18AddFeature(gram, aug, limits)
	if status != KILNE18StatusOK {
		t.Fatalf("incremental add failed: %s: %s", status, reason)
	}
	incremental, status, reason := KILNE18SolveGram(extended, 1.0, limits)
	if status != KILNE18StatusOK {
		t.Fatalf("incremental solve failed: %s: %s", status, reason)
	}
	if !KILNE18WithinTolerance(incremental.Beta, direct.Beta, KILNE18CompareTolerance) {
		t.Fatalf("incremental beta = %v, direct = %v", incremental.Beta, direct.Beta)
	}
	directGram, status, reason := KILNE18BuildGram(base, limits)
	if status != KILNE18StatusOK {
		t.Fatalf("direct gram failed: %s: %s", status, reason)
	}
	if extended.MatrixDigest != directGram.MatrixDigest {
		t.Fatalf("incremental matrix digest does not match from-scratch digest")
	}
}

func TestKILNE18DuplicateFactorPositiveRegularization(t *testing.T) {
	limits := KILNE18kilne18TestLimits()
	full := KILNE18kilne18TestMatrix(
		[][]float64{{1, 1}, {2, 2}, {3, 3}, {4, 4}},
		[]float64{1, 2, 3, 4},
		[]string{"f0", "f0_duplicate"},
		[]string{"r0", "r1", "r2", "r3"},
	)
	direct, status, reason := KILNE18FitDirect(full, 1.0, limits)
	if status != KILNE18StatusOK {
		t.Fatalf("duplicate-factor direct fit failed: %s: %s", status, reason)
	}
	want := 30.0 / 61.0
	if !KILNE18WithinTolerance(direct.Beta, []float64{want, want}, KILNE18CompareTolerance) {
		t.Fatalf("duplicate-factor beta = %v, want [%v %v]", direct.Beta, want, want)
	}
	if math.IsNaN(direct.Beta[0]) || math.IsInf(direct.Beta[0], 0) || math.IsNaN(direct.Beta[1]) || math.IsInf(direct.Beta[1], 0) {
		t.Fatalf("duplicate-factor beta must be finite: %v", direct.Beta)
	}

	base := KILNE18kilne18TestMatrix(
		[][]float64{{1}, {2}, {3}, {4}},
		[]float64{1, 2, 3, 4},
		[]string{"f0"},
		[]string{"r0", "r1", "r2", "r3"},
	)
	gram, status, reason := KILNE18BuildGram(base, limits)
	if status != KILNE18StatusOK {
		t.Fatalf("base gram failed: %s: %s", status, reason)
	}
	aug, status, reason := KILNE18ExtendMatrix(base, "f0_duplicate", []float64{1, 2, 3, 4})
	if status != KILNE18StatusOK {
		t.Fatalf("extend failed: %s: %s", status, reason)
	}
	extended, status, reason := KILNE18AddFeature(gram, aug, limits)
	if status != KILNE18StatusOK {
		t.Fatalf("duplicate incremental add failed: %s: %s", status, reason)
	}
	incremental, status, reason := KILNE18SolveGram(extended, 1.0, limits)
	if status != KILNE18StatusOK {
		t.Fatalf("duplicate incremental solve failed: %s: %s", status, reason)
	}
	if !KILNE18WithinTolerance(incremental.Beta, direct.Beta, KILNE18CompareTolerance) {
		t.Fatalf("duplicate incremental beta = %v, direct = %v", incremental.Beta, direct.Beta)
	}
}

func TestKILNE18WrongRowSetRejected(t *testing.T) {
	limits := KILNE18kilne18TestLimits()
	base := KILNE18kilne18TestMatrix(
		[][]float64{{1}, {2}, {3}, {4}},
		[]float64{1, 2, 3, 4},
		[]string{"f0"},
		[]string{"r0", "r1", "r2", "r3"},
	)
	gram, status, reason := KILNE18BuildGram(base, limits)
	if status != KILNE18StatusOK {
		t.Fatalf("base gram failed: %s: %s", status, reason)
	}

	cases := []struct {
		name string
		aug  KILNE18Matrix
	}{
		{
			name: "reordered rows",
			aug: KILNE18kilne18TestMatrix(
				[][]float64{{2, 2}, {1, 1}, {3, 3}, {4, 4}},
				[]float64{2, 1, 3, 4},
				[]string{"f0", "f1"},
				[]string{"r0", "r1", "r2", "r3"},
			),
		},
		{
			name: "scaled base value",
			aug: KILNE18kilne18TestMatrix(
				[][]float64{{10, 1}, {2, 2}, {3, 3}, {4, 4}},
				[]float64{1, 2, 3, 4},
				[]string{"f0", "f1"},
				[]string{"r0", "r1", "r2", "r3"},
			),
		},
		{
			name: "swapped row identity",
			aug: KILNE18kilne18TestMatrix(
				[][]float64{{1, 1}, {2, 2}, {3, 3}, {4, 4}},
				[]float64{1, 2, 3, 4},
				[]string{"f0", "f1"},
				[]string{"r1", "r0", "r2", "r3"},
			),
		},
		{
			name: "changed target",
			aug: KILNE18kilne18TestMatrix(
				[][]float64{{1, 1}, {2, 2}, {3, 3}, {4, 4}},
				[]float64{1, 9, 3, 4},
				[]string{"f0", "f1"},
				[]string{"r0", "r1", "r2", "r3"},
			),
		},
		{
			name: "wrong base feature name/order",
			aug: KILNE18kilne18TestMatrix(
				[][]float64{{10, 1}, {20, 2}, {30, 3}, {40, 4}},
				[]float64{1, 2, 3, 4},
				[]string{"f_other", "f1"},
				[]string{"r0", "r1", "r2", "r3"},
			),
		},
	}
	for _, tc := range cases {
		_, gotStatus, gotReason := KILNE18AddFeature(gram, tc.aug, limits)
		if gotStatus != KILNE18StatusInvalid {
			t.Fatalf("%s: status = %s, want INVALID (reason %q)", tc.name, gotStatus, gotReason)
		}
		if !strings.Contains(gotReason, "row/identity/order/scale mismatch") {
			t.Fatalf("%s: reason = %q, want mismatch reason", tc.name, gotReason)
		}
	}
}

func TestKILNE18NearCollinearRejected(t *testing.T) {
	const n = 32
	rows := make([][]float64, n)
	y := make([]float64, n)
	rowIDs := make([]string, n)
	for i := 0; i < n; i++ {
		x1 := float64(i + 1)
		alt := 1.0
		if i%2 == 0 {
			alt = -1.0
		}
		x2 := x1 + 1e-6*alt
		rows[i] = []float64{x1, x2}
		y[i] = 0.5*x1 - 0.25*x2 + 0.01*alt
		rowIDs[i] = "r" + KILNE18kilne18FormatFloat(float64(i))
	}
	matrix := KILNE18kilne18TestMatrix(rows, y, []string{"f0", "f1"}, rowIDs)
	limits := KILNE18kilne18TestLimits()

	// Small but positive lambda keeps the matrix mathematically SPD, while the
	// near-collinear columns push the condition estimate beyond the cap.
	_, status, _ := KILNE18FitDirect(matrix, 1e-12, limits)
	if status != KILNE18StatusIllConditioned && status != KILNE18StatusRankDeficient {
		t.Fatalf("near-collinear fit status = %s, want ILL_CONDITIONED or RANK_DEFICIENT", status)
	}
	if status == KILNE18StatusOK {
		t.Fatalf("near-collinear fit must not report OK")
	}

	// With an explicit conditioning cap the same fixture is accepted.
	relaxed := limits
	relaxed.MaxCondition = 1e18
	if _, s, r := KILNE18FitDirect(matrix, 1e-12, relaxed); s != KILNE18StatusOK {
		t.Fatalf("relaxed condition cap should solve: %s: %s", s, r)
	}
}

func TestKILNE18RejectsBadInputs(t *testing.T) {
	limits := KILNE18kilne18TestLimits()
	good := KILNE18kilne18TestMatrix(
		[][]float64{{1, 2}, {3, 4}},
		[]float64{1, 2},
		[]string{"f0", "f1"},
		[]string{"r0", "r1"},
	)

	// lambda must be finite and strictly positive.
	for _, lambda := range []float64{0, -1, math.NaN(), math.Inf(1), math.Inf(-1)} {
		if _, status, _ := KILNE18FitDirect(good, lambda, limits); status != KILNE18StatusInvalid {
			t.Fatalf("lambda %v: status = %s, want INVALID", lambda, status)
		}
	}

	// Non-finite feature and target values.
	nanMatrix := KILNE18kilne18CopyTestMatrix(good)
	nanMatrix.Rows[0][1] = math.NaN()
	if _, status, _ := KILNE18BuildGram(nanMatrix, limits); status != KILNE18StatusInvalid {
		t.Fatalf("NaN feature: status = %s, want INVALID", status)
	}
	infTarget := KILNE18kilne18CopyTestMatrix(good)
	infTarget.Targets[1] = math.Inf(1)
	if _, status, _ := KILNE18BuildGram(infTarget, limits); status != KILNE18StatusInvalid {
		t.Fatalf("Inf target: status = %s, want INVALID", status)
	}

	// Finite inputs whose products overflow must be reported as OVERFLOW.
	overflow := KILNE18kilne18TestMatrix(
		[][]float64{{1e200, 1}, {1e200, 2}},
		[]float64{1, 2},
		[]string{"f0", "f1"},
		[]string{"r0", "r1"},
	)
	if _, status, _ := KILNE18BuildGram(overflow, limits); status != KILNE18StatusOverflow {
		t.Fatalf("overflow matrix: status = %s, want OVERFLOW", status)
	}

	// Explicit caps.
	rowCaps := KILNE18kilne18TestLimits()
	rowCaps.MaxRows = 1
	if _, status, _ := KILNE18BuildGram(good, rowCaps); status != KILNE18StatusLimitExceeded {
		t.Fatalf("row cap: status = %s, want LIMIT_EXCEEDED", status)
	}
	featureCaps := KILNE18kilne18TestLimits()
	featureCaps.MaxFeatures = 1
	if _, status, _ := KILNE18BuildGram(good, featureCaps); status != KILNE18StatusLimitExceeded {
		t.Fatalf("feature cap: status = %s, want LIMIT_EXCEEDED", status)
	}
	workCaps := KILNE18kilne18TestLimits()
	workCaps.MaxWork = 3
	if _, status, _ := KILNE18BuildGram(good, workCaps); status != KILNE18StatusLimitExceeded {
		t.Fatalf("work cap: status = %s, want LIMIT_EXCEEDED", status)
	}
	if _, status, _ := KILNE18BuildGram(good, KILNE18Limits{}); status != KILNE18StatusInvalid {
		t.Fatalf("zero limits: status = %s, want INVALID", status)
	}

	// Provenance must be explicit UTC.
	badTime := KILNE18kilne18CopyTestMatrix(good)
	badTime.AvailableAtUTC = time.Date(2026, 1, 2, 3, 4, 5, 0, time.FixedZone("X", 3600))
	if _, status, _ := KILNE18BuildGram(badTime, limits); status != KILNE18StatusInvalid {
		t.Fatalf("non-UTC availability: status = %s, want INVALID", status)
	}
	zeroTime := KILNE18kilne18CopyTestMatrix(good)
	zeroTime.AvailableAtUTC = time.Time{}
	if _, status, _ := KILNE18BuildGram(zeroTime, limits); status != KILNE18StatusInvalid {
		t.Fatalf("zero availability: status = %s, want INVALID", status)
	}

	// Identity/cardinality conflicts.
	dupID := KILNE18kilne18CopyTestMatrix(good)
	dupID.RowIDs = []string{"r0", "r0"}
	if _, status, _ := KILNE18BuildGram(dupID, limits); status != KILNE18StatusInvalid {
		t.Fatalf("duplicate row ID: status = %s, want INVALID", status)
	}
	badWidth := KILNE18kilne18CopyTestMatrix(good)
	badWidth.Rows[0] = []float64{1, 2, 3}
	if _, status, _ := KILNE18BuildGram(badWidth, limits); status != KILNE18StatusInvalid {
		t.Fatalf("row width: status = %s, want INVALID", status)
	}
}

func TestKILNE18PermutationInvariance(t *testing.T) {
	full := KILNE18kilne18SyntheticMatrix(24, 4, 42)
	limits := KILNE18kilne18TestLimits()
	perm := []int{11, 0, 23, 5, 17, 2, 8, 19, 1, 14, 22, 6, 3, 16, 9, 20, 4, 13, 21, 7, 15, 10, 18, 12}

	permuted := KILNE18kilne18CopyTestMatrix(full)
	for i, src := range perm {
		permuted.Rows[i] = append([]float64(nil), full.Rows[src]...)
		permuted.Targets[i] = full.Targets[src]
		permuted.RowIDs[i] = full.RowIDs[src]
	}

	directA, status, reason := KILNE18FitDirect(full, 0.5, limits)
	if status != KILNE18StatusOK {
		t.Fatalf("direct A failed: %s: %s", status, reason)
	}
	directB, status, reason := KILNE18FitDirect(permuted, 0.5, limits)
	if status != KILNE18StatusOK {
		t.Fatalf("direct B failed: %s: %s", status, reason)
	}
	if !KILNE18WithinTolerance(directA.Beta, directB.Beta, KILNE18CompareTolerance) {
		t.Fatalf("permutation changed beta: %v vs %v", directA.Beta, directB.Beta)
	}

	// Deterministic fixture does not mutate inputs.
	fullCopy := KILNE18kilne18CopyTestMatrix(full)
	permCopy := KILNE18kilne18CopyTestMatrix(permuted)
	_, _, _ = KILNE18FitDirect(full, 0.5, limits)
	_, _, _ = KILNE18FitDirect(permuted, 0.5, limits)
	if !reflect.DeepEqual(full, fullCopy) || !reflect.DeepEqual(permuted, permCopy) {
		t.Fatalf("fit mutated caller-supplied matrices")
	}
}

func TestKILNE18IncrementalFeatureEquivalence(t *testing.T) {
	full := KILNE18kilne18SyntheticMatrix(20, 6, 7)
	limits := KILNE18kilne18TestLimits()

	// Base matrix with the first three features.
	base := KILNE18kilne18CopyTestMatrix(full)
	base.Features = append([]string(nil), full.Features[:3]...)
	for r := range base.Rows {
		base.Rows[r] = append([]float64(nil), full.Rows[r][:3]...)
	}
	gram, status, reason := KILNE18BuildGram(base, limits)
	if status != KILNE18StatusOK {
		t.Fatalf("base gram failed: %s: %s", status, reason)
	}
	current := base
	for j := 3; j < 6; j++ {
		column := make([]float64, len(full.Rows))
		for r := range full.Rows {
			column[r] = full.Rows[r][j]
		}
		aug, st, rsn := KILNE18ExtendMatrix(current, full.Features[j], column)
		if st != KILNE18StatusOK {
			t.Fatalf("extend %d failed: %s: %s", j, st, rsn)
		}
		next, st, rsn := KILNE18AddFeature(gram, aug, limits)
		if st != KILNE18StatusOK {
			t.Fatalf("add feature %d failed: %s: %s", j, st, rsn)
		}
		gram = next
		current = aug
	}

	direct, status, reason := KILNE18FitDirect(full, 0.25, limits)
	if status != KILNE18StatusOK {
		t.Fatalf("direct failed: %s: %s", status, reason)
	}
	incremental, status, reason := KILNE18SolveGram(gram, 0.25, limits)
	if status != KILNE18StatusOK {
		t.Fatalf("incremental solve failed: %s: %s", status, reason)
	}
	if !KILNE18WithinTolerance(incremental.Beta, direct.Beta, KILNE18CompareTolerance) {
		t.Fatalf("incremental beta %v differs from direct %v", incremental.Beta, direct.Beta)
	}
	if gram.MatrixDigest != [32]byte{} {
		// Digest must be bound and equal to the from-scratch matrix digest.
	}
	directGram, status, reason := KILNE18BuildGram(full, limits)
	if status != KILNE18StatusOK {
		t.Fatalf("direct gram failed: %s: %s", status, reason)
	}
	if gram.MatrixDigest != directGram.MatrixDigest {
		t.Fatalf("incremental Gram digest does not equal from-scratch digest")
	}
	if len(gram.Features) != 6 || len(gram.Gram) != 36 || len(gram.Cross) != 6 {
		t.Fatalf("unexpected Gram shape: features=%d gram=%d cross=%d", len(gram.Features), len(gram.Gram), len(gram.Cross))
	}
}

func TestKILNE18ExactReplay(t *testing.T) {
	full := KILNE18kilne18SyntheticMatrix(12, 4, 99)
	limits := KILNE18kilne18TestLimits()

	run := func() (KILNE18Gram, KILNE18Solution) {
		base := KILNE18kilne18CopyTestMatrix(full)
		base.Features = append([]string(nil), full.Features[:2]...)
		for r := range base.Rows {
			base.Rows[r] = append([]float64(nil), full.Rows[r][:2]...)
		}
		gram, st, rsn := KILNE18BuildGram(base, limits)
		if st != KILNE18StatusOK {
			t.Fatalf("gram failed: %s: %s", st, rsn)
		}
		column := make([]float64, len(full.Rows))
		for r := range full.Rows {
			column[r] = full.Rows[r][2]
		}
		aug, st, rsn := KILNE18ExtendMatrix(base, full.Features[2], column)
		if st != KILNE18StatusOK {
			t.Fatalf("extend failed: %s: %s", st, rsn)
		}
		gram, st, rsn = KILNE18AddFeature(gram, aug, limits)
		if st != KILNE18StatusOK {
			t.Fatalf("add failed: %s: %s", st, rsn)
		}
		sol, st, rsn := KILNE18SolveGram(gram, 0.75, limits)
		if st != KILNE18StatusOK {
			t.Fatalf("solve failed: %s: %s", st, rsn)
		}
		return gram, sol
	}

	before := KILNE18kilne18CopyTestMatrix(full)
	g1, s1 := run()
	g2, s2 := run()
	if !reflect.DeepEqual(g1, g2) {
		t.Fatalf("replay produced different Gram statistics")
	}
	if !reflect.DeepEqual(s1, s2) {
		t.Fatalf("replay produced different solutions")
	}
	if !reflect.DeepEqual(full, before) {
		t.Fatalf("replay mutated the frozen fixture")
	}
}

func KILNE18kilne18BenchMatrix(rows, feats int) KILNE18Matrix {
	return KILNE18kilne18SyntheticMatrix(rows, feats, 20260101)
}

func KILNE18BenchmarkKILNE18FitDirect(b *testing.B) {
	const rows, feats = 64, 8
	matrix := KILNE18kilne18BenchMatrix(rows, feats)
	limits := KILNE18Limits{MaxRows: rows, MaxFeatures: feats, MaxWork: 1_000_000, MaxCondition: 1e12}
	if _, status, reason := KILNE18FitDirect(matrix, 1.0, limits); status != KILNE18StatusOK {
		b.Fatalf("fixture invalid: %s: %s", status, reason)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, status, reason := KILNE18FitDirect(matrix, 1.0, limits); status != KILNE18StatusOK {
			b.Fatalf("fit failed: %s: %s", status, reason)
		}
	}
}

func KILNE18BenchmarkKILNE18AddFeatureSolve(b *testing.B) {
	const rows, feats = 64, 8
	full := KILNE18kilne18BenchMatrix(rows, feats)
	limits := KILNE18Limits{MaxRows: rows, MaxFeatures: feats, MaxWork: 1_000_000, MaxCondition: 1e12}

	base := KILNE18kilne18CopyTestMatrix(full)
	base.Features = append([]string(nil), full.Features[:feats-1]...)
	for r := range base.Rows {
		base.Rows[r] = append([]float64(nil), full.Rows[r][:feats-1]...)
	}
	gram, status, reason := KILNE18BuildGram(base, limits)
	if status != KILNE18StatusOK {
		b.Fatalf("fixture invalid: %s: %s", status, reason)
	}
	column := make([]float64, rows)
	for r := 0; r < rows; r++ {
		column[r] = full.Rows[r][feats-1]
	}
	aug, status, reason := KILNE18ExtendMatrix(base, full.Features[feats-1], column)
	if status != KILNE18StatusOK {
		b.Fatalf("fixture extend invalid: %s: %s", status, reason)
	}
	// Correctness equivalence at the benchmark fixture.
	direct, status, reason := KILNE18FitDirect(full, 1.0, limits)
	if status != KILNE18StatusOK {
		b.Fatalf("direct reference invalid: %s: %s", status, reason)
	}
	probe, status, reason := KILNE18AddFeature(gram, aug, limits)
	if status != KILNE18StatusOK {
		b.Fatalf("incremental fixture invalid: %s: %s", status, reason)
	}
	probeSol, status, reason := KILNE18SolveGram(probe, 1.0, limits)
	if status != KILNE18StatusOK {
		b.Fatalf("incremental solve invalid: %s: %s", status, reason)
	}
	if !KILNE18WithinTolerance(probeSol.Beta, direct.Beta, KILNE18CompareTolerance) {
		b.Fatalf("incremental solution differs from direct reference")
	}

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		extended, st, rsn := KILNE18AddFeature(gram, aug, limits)
		if st != KILNE18StatusOK {
			b.Fatalf("add failed: %s: %s", st, rsn)
		}
		if _, st, rsn := KILNE18SolveGram(extended, 1.0, limits); st != KILNE18StatusOK {
			b.Fatalf("solve failed: %s: %s", st, rsn)
		}
	}
}
