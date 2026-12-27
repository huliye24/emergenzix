package strategy

import (
	"errors"
	"math"
	"testing"
)

func KILLC01killc01TestFactorIDs(k int) []string {
	ids := make([]string, k)
	for i := range ids {
		ids[i] = string(rune('f' + i))
	}
	return ids
}

func KILLC01killc01TestNormalizeColumns(raw [][]float64) [][]float64 {
	n := len(raw)
	k := len(raw[0])
	out := make([][]float64, n)
	for i := range out {
		out[i] = make([]float64, k)
	}
	for f := 0; f < k; f++ {
		sum := 0.0
		for i := 0; i < n; i++ {
			sum += raw[i][f] * raw[i][f]
		}
		norm := math.Sqrt(sum)
		for i := 0; i < n; i++ {
			out[i][f] = raw[i][f] / norm
		}
	}
	return out
}

func KILLC01killc01TestUnitVector(values []float64) []float64 {
	sum := 0.0
	for _, v := range values {
		sum += v * v
	}
	norm := math.Sqrt(sum)
	out := make([]float64, len(values))
	for i, v := range values {
		out[i] = v / norm
	}
	return out
}

// killc01TestDay builds a deterministic matched cohort with unit-L2 factor
// columns. If unitTarget is true the target is also verified unit L2.
func KILLC01killc01TestDay(cohort string, date int64, n, k, seed int, factorIDs []string, unitTarget bool) KILLC01Day {
	raw := make([][]float64, n)
	for i := 0; i < n; i++ {
		raw[i] = make([]float64, k)
		for f := 0; f < k; f++ {
			x := float64((i+1)*(f+2)) + float64(seed)*1.7
			raw[i][f] = math.Sin(x*0.31) + 0.4*math.Cos(x*0.17+float64(f)*0.9)
		}
	}
	rows := KILLC01killc01TestNormalizeColumns(raw)
	target := make([]float64, n)
	for i := 0; i < n; i++ {
		x := float64(i+1) + float64(seed)*0.8 + float64(date)*0.1
		target[i] = 1 + 0.5*math.Sin(x*0.73) + 0.2*math.Cos(x*1.21)
	}
	if unitTarget {
		target = KILLC01killc01TestUnitVector(target)
	}
	return KILLC01Day{
		KILLC01CohortID:  cohort,
		KILLC01Date:      date,
		KILLC01FactorIDs: append([]string(nil), factorIDs...),
		KILLC01Rows:      rows,
		KILLC01Target:    target,
	}
}

func KILLC01killc01TestDayStats(rows [][]float64, target []float64) (C [][]float64, r []float64, q float64) {
	n := len(rows)
	k := len(rows[0])
	C = make([][]float64, k)
	for i := range C {
		C[i] = make([]float64, k)
	}
	for a := 0; a < k; a++ {
		for b := 0; b < k; b++ {
			sum := 0.0
			for i := 0; i < n; i++ {
				sum += rows[i][a] * rows[i][b]
			}
			C[a][b] = sum
		}
	}
	r = make([]float64, k)
	for a := 0; a < k; a++ {
		sum := 0.0
		for i := 0; i < n; i++ {
			sum += rows[i][a] * target[i]
		}
		r[a] = sum
	}
	for i := 0; i < n; i++ {
		q += target[i] * target[i]
	}
	return C, r, q
}

// killc01TestAggregate is an independent direct reference for C/r/q with the
// supplied date weights.
func KILLC01killc01TestAggregate(days []KILLC01Day, weights []float64) (C [][]float64, r []float64, q float64) {
	k := len(days[0].KILLC01Rows[0])
	C = make([][]float64, k)
	for i := range C {
		C[i] = make([]float64, k)
	}
	r = make([]float64, k)
	for t, day := range days {
		cT, rT, qT := KILLC01killc01TestDayStats(day.KILLC01Rows, day.KILLC01Target)
		a := weights[t]
		for i := 0; i < k; i++ {
			r[i] += a * rT[i]
			for j := 0; j < k; j++ {
				C[i][j] += a * cT[i][j]
			}
		}
		q += a * qT
	}
	return C, r, q
}

func KILLC01killc01TestSummaryDay(day KILLC01Day) KILLC01SummaryDay {
	c, r, q := KILLC01killc01TestDayStats(day.KILLC01Rows, day.KILLC01Target)
	return KILLC01SummaryDay{
		KILLC01CohortID:  day.KILLC01CohortID,
		KILLC01Date:      day.KILLC01Date,
		KILLC01FactorIDs: append([]string(nil), day.KILLC01FactorIDs...),
		KILLC01Assets:    len(day.KILLC01Rows),
		KILLC01C:         c,
		KILLC01R:         r,
		KILLC01Q:         q,
	}
}

func KILLC01killc01TestPlan(ids []string, dates []int64, asOf int64, mode KILLC01WeightsMode, declared []float64) KILLC01Plan {
	return KILLC01Plan{
		KILLC01CohortID:        "cohort-A",
		KILLC01FactorIDs:       append([]string(nil), ids...),
		KILLC01EligibleDates:   append([]int64(nil), dates...),
		KILLC01AsOfDate:        asOf,
		KILLC01Purpose:         KILLC01PurposeFit,
		KILLC01WeightsMode:     mode,
		KILLC01DeclaredWeights: append([]float64(nil), declared...),
	}
}

func KILLC01killc01TestClose(got, want, tol float64) bool {
	scale := math.Max(1, math.Max(math.Abs(got), math.Abs(want)))
	return math.Abs(got-want) <= tol*scale
}

func KILLC01killc01TestResultMatches(t *testing.T, res KILLC01Result, days []KILLC01Day, weights []float64) {
	t.Helper()
	wantC, wantR, wantQ := KILLC01killc01TestAggregate(days, weights)
	k := len(wantR)
	if len(res.KILLC01C) != k || len(res.KILLC01R) != k {
		t.Fatalf("result shape C=%d R=%d want %d", len(res.KILLC01C), len(res.KILLC01R), k)
	}
	for i := 0; i < k; i++ {
		if !KILLC01killc01TestClose(res.KILLC01R[i], wantR[i], 1e-9) {
			t.Fatalf("r[%d]=%g want %g", i, res.KILLC01R[i], wantR[i])
		}
		for j := 0; j < k; j++ {
			if !KILLC01killc01TestClose(res.KILLC01C[i][j], wantC[i][j], 1e-9) {
				t.Fatalf("C[%d][%d]=%g want %g", i, j, res.KILLC01C[i][j], wantC[i][j])
			}
		}
	}
	if !KILLC01killc01TestClose(res.KILLC01Q, wantQ, 1e-9) {
		t.Fatalf("q=%g want %g", res.KILLC01Q, wantQ)
	}
}

func TestKILLC01EqualDateWithUnequalAssets(t *testing.T) {
	k := 3
	ids := KILLC01killc01TestFactorIDs(k)
	dates := []int64{10, 11, 12}
	days := []KILLC01Day{
		KILLC01killc01TestDay("cohort-A", 10, 3, k, 1, ids, true),
		KILLC01killc01TestDay("cohort-A", 11, 6, k, 2, ids, true),
		KILLC01killc01TestDay("cohort-A", 12, 4, k, 3, ids, true),
	}
	plan := KILLC01killc01TestPlan(ids, dates, 12, KILLC01WeightsEqualDate, nil)
	res, err := KILLC01AggregateRows(plan, days)
	if err != nil {
		t.Fatal(err)
	}
	if res.KILLC01Dates != 3 || res.KILLC01Factors != k {
		t.Fatalf("shape dates=%d factors=%d", res.KILLC01Dates, res.KILLC01Factors)
	}
	if res.KILLC01Purpose != KILLC01PurposeFit || res.KILLC01CohortID != "cohort-A" {
		t.Fatalf("identity mismatch")
	}
	if res.KILLC01MinAssets != 3 || res.KILLC01MaxAssets != 6 {
		t.Fatalf("assets min=%d max=%d", res.KILLC01MinAssets, res.KILLC01MaxAssets)
	}
	if res.KILLC01WeakCrossSection {
		t.Fatalf("n>=3 cross-sections must not be weak")
	}
	if !res.KILLC01UnitTarget {
		t.Fatalf("verified unit targets must set UnitTarget")
	}
	if !KILLC01killc01TestClose(res.KILLC01Q, 1, 1e-9) {
		t.Fatalf("unit targets must give q=1, got %g", res.KILLC01Q)
	}
	wantWeights := []float64{1.0 / 3, 1.0 / 3, 1.0 / 3}
	for i, w := range res.KILLC01Weights {
		if !KILLC01killc01TestClose(w, wantWeights[i], 1e-12) {
			t.Fatalf("weight[%d]=%g want %g", i, w, wantWeights[i])
		}
	}
	KILLC01killc01TestResultMatches(t, res, days, wantWeights)

	// Exactly equal-date weighting, not weighting by the number of assets.
	totalAssets := 3 + 6 + 4
	rowWeights := []float64{3.0 / float64(totalAssets), 6.0 / float64(totalAssets), 4.0 / float64(totalAssets)}
	rowC, rowR, _ := KILLC01killc01TestAggregate(days, rowWeights)
	diff := 0.0
	for i := 0; i < k; i++ {
		diff = math.Max(diff, math.Abs(res.KILLC01R[i]-rowR[i]))
		for j := 0; j < k; j++ {
			diff = math.Max(diff, math.Abs(res.KILLC01C[i][j]-rowC[i][j]))
		}
	}
	if diff <= 1e-4 {
		t.Fatalf("equal-date and row-weighted aggregates unexpectedly coincide (diff=%g)", diff)
	}

	// Determinism and input immutability.
	before := append([]KILLC01Day(nil), days...)
	resAgain, err := KILLC01AggregateRows(plan, days)
	if err != nil {
		t.Fatal(err)
	}
	if res.KILLC01Digest != resAgain.KILLC01Digest {
		t.Fatalf("digest is not deterministic")
	}
	if res.KILLC01Q != resAgain.KILLC01Q {
		t.Fatalf("q is not deterministic")
	}
	for i := range before {
		if len(before[i].KILLC01Rows) != len(days[i].KILLC01Rows) {
			t.Fatalf("input rows mutated")
		}
		for r := range before[i].KILLC01Rows {
			for f := range before[i].KILLC01Rows[r] {
				if before[i].KILLC01Rows[r][f] != days[i].KILLC01Rows[r][f] {
					t.Fatalf("input value mutated")
				}
			}
		}
	}
}

func TestKILLC01DeclaredWeightsNormalizeAndSummaryMatchesRows(t *testing.T) {
	k := 2
	ids := KILLC01killc01TestFactorIDs(k)
	dates := []int64{1, 2, 3}
	days := []KILLC01Day{
		KILLC01killc01TestDay("cohort-A", 1, 4, k, 4, ids, true),
		KILLC01killc01TestDay("cohort-A", 2, 5, k, 5, ids, true),
		KILLC01killc01TestDay("cohort-A", 3, 7, k, 6, ids, true),
	}
	plan := KILLC01killc01TestPlan(ids, dates, 3, KILLC01WeightsDeclared, []float64{2, 1, 1})
	res, err := KILLC01AggregateRows(plan, days)
	if err != nil {
		t.Fatal(err)
	}
	wantWeights := []float64{0.5, 0.25, 0.25}
	for i, w := range res.KILLC01Weights {
		if !KILLC01killc01TestClose(w, wantWeights[i], 1e-12) {
			t.Fatalf("normalized weight[%d]=%g want %g", i, w, wantWeights[i])
		}
	}
	KILLC01killc01TestResultMatches(t, res, days, wantWeights)

	// Summary path must agree with the row path for the same evidence.
	summaries := make([]KILLC01SummaryDay, len(days))
	for i, day := range days {
		summaries[i] = KILLC01killc01TestSummaryDay(day)
	}
	sumRes, err := KILLC01AggregateSummaries(plan, summaries)
	if err != nil {
		t.Fatal(err)
	}
	KILLC01killc01TestResultMatches(t, sumRes, days, wantWeights)
	if sumRes.KILLC01MinAssets != res.KILLC01MinAssets || sumRes.KILLC01MaxAssets != res.KILLC01MaxAssets ||
		sumRes.KILLC01UnitTarget != res.KILLC01UnitTarget || sumRes.KILLC01WeakCrossSection != res.KILLC01WeakCrossSection {
		t.Fatalf("summary flags/shape disagree with row path")
	}
}

func TestKILLC01WeakCrossSectionAndUnknownDegenerate(t *testing.T) {
	k := 2
	ids := KILLC01killc01TestFactorIDs(k)
	// n=2 on one date is valid but flagged weak.
	days := []KILLC01Day{
		KILLC01killc01TestDay("cohort-A", 1, 3, k, 7, ids, true),
		KILLC01killc01TestDay("cohort-A", 2, 2, k, 8, ids, true),
	}
	plan := KILLC01killc01TestPlan(ids, []int64{1, 2}, 2, KILLC01WeightsEqualDate, nil)
	res, err := KILLC01AggregateRows(plan, days)
	if err != nil {
		t.Fatal(err)
	}
	if !res.KILLC01WeakCrossSection {
		t.Fatalf("n=2 date must set WeakCrossSection")
	}
	if res.KILLC01MinAssets != 2 || res.KILLC01MaxAssets != 3 {
		t.Fatalf("assets min/max=%d/%d", res.KILLC01MinAssets, res.KILLC01MaxAssets)
	}

	// n=1 is UNKNOWN.
	one := []KILLC01Day{
		KILLC01killc01TestDay("cohort-A", 1, 1, k, 9, ids, true),
	}
	if _, err := KILLC01AggregateRows(KILLC01killc01TestPlan(ids, []int64{1}, 1, KILLC01WeightsEqualDate, nil), one); !errors.Is(err, KILLC01ErrUnknown) {
		t.Fatalf("n=1 error=%v want ErrUnknown", err)
	}

	// Degenerate zero target is UNKNOWN.
	zero := []KILLC01Day{
		KILLC01killc01TestDay("cohort-A", 1, 3, k, 10, ids, false),
	}
	zero[0].KILLC01Target = make([]float64, 3)
	if _, err := KILLC01AggregateRows(KILLC01killc01TestPlan(ids, []int64{1}, 1, KILLC01WeightsEqualDate, nil), zero); !errors.Is(err, KILLC01ErrUnknown) {
		t.Fatalf("zero target error=%v want ErrUnknown", err)
	}

	// Summary path applies the same n=1 and q=0 rules.
	s := KILLC01killc01TestSummaryDay(KILLC01killc01TestDay("cohort-A", 1, 3, k, 11, ids, true))
	s.KILLC01Assets = 1
	if _, err := KILLC01AggregateSummaries(KILLC01killc01TestPlan(ids, []int64{1}, 1, KILLC01WeightsEqualDate, nil), []KILLC01SummaryDay{s}); !errors.Is(err, KILLC01ErrUnknown) {
		t.Fatalf("summary n=1 error=%v want ErrUnknown", err)
	}
	s = KILLC01killc01TestSummaryDay(KILLC01killc01TestDay("cohort-A", 1, 3, k, 11, ids, true))
	s.KILLC01Q = 0
	if _, err := KILLC01AggregateSummaries(KILLC01killc01TestPlan(ids, []int64{1}, 1, KILLC01WeightsEqualDate, nil), []KILLC01SummaryDay{s}); !errors.Is(err, KILLC01ErrUnknown) {
		t.Fatalf("summary zero q error=%v want ErrUnknown", err)
	}
}

func TestKILLC01UnitTargetVerification(t *testing.T) {
	k := 2
	ids := KILLC01killc01TestFactorIDs(k)
	plan := KILLC01killc01TestPlan(ids, []int64{1}, 1, KILLC01WeightsEqualDate, nil)

	unitDay := KILLC01killc01TestDay("cohort-A", 1, 4, k, 12, ids, true)
	res, err := KILLC01AggregateRows(plan, []KILLC01Day{unitDay})
	if err != nil {
		t.Fatal(err)
	}
	if !res.KILLC01UnitTarget || math.Abs(res.KILLC01Q-1) > 1e-9 {
		t.Fatalf("verified unit target: UnitTarget=%v q=%g", res.KILLC01UnitTarget, res.KILLC01Q)
	}

	nonUnit := KILLC01killc01TestDay("cohort-A", 1, 4, k, 12, ids, false)
	nonUnit.KILLC01Target = []float64{1, 2, 3, 4}
	res, err = KILLC01AggregateRows(plan, []KILLC01Day{nonUnit})
	if err != nil {
		t.Fatal(err)
	}
	if res.KILLC01UnitTarget {
		t.Fatalf("non-unit target must not set UnitTarget")
	}
	// q must be the computed 30, not forced to 1.
	if !KILLC01killc01TestClose(res.KILLC01Q, 30, 1e-9) {
		t.Fatalf("non-unit q=%g want 30", res.KILLC01Q)
	}
}

func TestKILLC01RejectsBadInputs(t *testing.T) {
	k := 2
	ids := KILLC01killc01TestFactorIDs(k)
	dates := []int64{1, 2}
	goodDays := func() []KILLC01Day {
		return []KILLC01Day{
			KILLC01killc01TestDay("cohort-A", 1, 3, k, 13, ids, true),
			KILLC01killc01TestDay("cohort-A", 2, 4, k, 14, ids, true),
		}
	}
	plan := func() KILLC01Plan {
		return KILLC01killc01TestPlan(ids, dates, 2, KILLC01WeightsEqualDate, nil)
	}

	tests := []struct {
		name string
		run  func() error
		want error
	}{
		{
			name: "missing eligible date",
			run: func() error {
				d := goodDays()
				_, err := KILLC01AggregateRows(plan(), d[:1])
				return err
			},
			want: KILLC01ErrCoverage,
		},
		{
			name: "day date out of order",
			run: func() error {
				d := goodDays()
				d[0].KILLC01Date, d[1].KILLC01Date = 2, 1
				_, err := KILLC01AggregateRows(plan(), d)
				return err
			},
			want: KILLC01ErrCoverage,
		},
		{
			name: "look-ahead eligible date",
			run: func() error {
				p := plan()
				p.KILLC01AsOfDate = 1
				_, err := KILLC01AggregateRows(p, goodDays())
				return err
			},
			want: KILLC01ErrLookahead,
		},
		{
			name: "stale cohort",
			run: func() error {
				d := goodDays()
				d[1].KILLC01CohortID = "old-cohort"
				_, err := KILLC01AggregateRows(plan(), d)
				return err
			},
			want: KILLC01ErrCohort,
		},
		{
			name: "factor support differs within date",
			run: func() error {
				d := goodDays()
				d[0].KILLC01FactorIDs = []string{"f0", "other"}
				_, err := KILLC01AggregateRows(plan(), d)
				return err
			},
			want: KILLC01ErrSupport,
		},
		{
			name: "ragged factor rows within date",
			run: func() error {
				d := goodDays()
				d[1].KILLC01Rows[2] = d[1].KILLC01Rows[2][:1]
				_, err := KILLC01AggregateRows(plan(), d)
				return err
			},
			want: KILLC01ErrSupport,
		},
		{
			name: "factor column not unit L2",
			run: func() error {
				d := goodDays()
				for i := range d[0].KILLC01Rows {
					d[0].KILLC01Rows[i][0] *= 2
				}
				_, err := KILLC01AggregateRows(plan(), d)
				return err
			},
			want: KILLC01ErrInvalid,
		},
		{
			name: "non-finite target",
			run: func() error {
				d := goodDays()
				d[0].KILLC01Target[1] = math.NaN()
				_, err := KILLC01AggregateRows(plan(), d)
				return err
			},
			want: KILLC01ErrInvalid,
		},
		{
			name: "non-finite factor",
			run: func() error {
				d := goodDays()
				d[1].KILLC01Rows[0][0] = math.Inf(1)
				_, err := KILLC01AggregateRows(plan(), d)
				return err
			},
			want: KILLC01ErrInvalid,
		},
		{
			name: "negative declared weight",
			run: func() error {
				p := KILLC01killc01TestPlan(ids, dates, 2, KILLC01WeightsDeclared, []float64{1.5, -0.5})
				_, err := KILLC01AggregateRows(p, goodDays())
				return err
			},
			want: KILLC01ErrInvalid,
		},
		{
			name: "nan declared weight",
			run: func() error {
				p := KILLC01killc01TestPlan(ids, dates, 2, KILLC01WeightsDeclared, []float64{math.NaN(), 1})
				_, err := KILLC01AggregateRows(p, goodDays())
				return err
			},
			want: KILLC01ErrInvalid,
		},
		{
			name: "all-zero declared weights",
			run: func() error {
				p := KILLC01killc01TestPlan(ids, dates, 2, KILLC01WeightsDeclared, []float64{0, 0})
				_, err := KILLC01AggregateRows(p, goodDays())
				return err
			},
			want: KILLC01ErrInvalid,
		},
		{
			name: "declared weight length mismatch",
			run: func() error {
				p := KILLC01killc01TestPlan(ids, dates, 2, KILLC01WeightsDeclared, []float64{1})
				_, err := KILLC01AggregateRows(p, goodDays())
				return err
			},
			want: KILLC01ErrInvalid,
		},
		{
			name: "unspecified weights mode",
			run: func() error {
				p := KILLC01killc01TestPlan(ids, dates, 2, KILLC01WeightsUnspecified, nil)
				_, err := KILLC01AggregateRows(p, goodDays())
				return err
			},
			want: KILLC01ErrInvalid,
		},
		{
			name: "unspecified purpose",
			run: func() error {
				p := plan()
				p.KILLC01Purpose = KILLC01PurposeUnspecified
				_, err := KILLC01AggregateRows(p, goodDays())
				return err
			},
			want: KILLC01ErrInvalid,
		},
		{
			name: "duplicate factor ids",
			run: func() error {
				p := plan()
				p.KILLC01FactorIDs = []string{"f", "f"}
				_, err := KILLC01AggregateRows(p, goodDays())
				return err
			},
			want: KILLC01ErrInvalid,
		},
		{
			name: "factor cap",
			run: func() error {
				p := plan()
				p.KILLC01FactorIDs = make([]string, KILLC01MaxFactors+1)
				for i := range p.KILLC01FactorIDs {
					p.KILLC01FactorIDs[i] = string(rune('a'+i%26)) + string(rune('a'+i/26%26)) + string(rune('0'+i%10))
				}
				_, err := KILLC01AggregateRows(p, goodDays())
				return err
			},
			want: KILLC01ErrCap,
		},
		{
			name: "summary asymmetric C",
			run: func() error {
				d := goodDays()
				s := KILLC01killc01TestSummaryDay(d[0])
				s.KILLC01C[0][1] += 0.1
				_, err := KILLC01AggregateSummaries(KILLC01killc01TestPlan(ids, []int64{1}, 1, KILLC01WeightsEqualDate, nil), []KILLC01SummaryDay{s})
				return err
			},
			want: KILLC01ErrInvalid,
		},
		{
			name: "summary diagonal not unit",
			run: func() error {
				d := goodDays()
				s := KILLC01killc01TestSummaryDay(d[0])
				s.KILLC01C[0][0] = 0.5
				_, err := KILLC01AggregateSummaries(KILLC01killc01TestPlan(ids, []int64{1}, 1, KILLC01WeightsEqualDate, nil), []KILLC01SummaryDay{s})
				return err
			},
			want: KILLC01ErrInvalid,
		},
		{
			name: "summary r violates Cauchy bound",
			run: func() error {
				d := goodDays()
				s := KILLC01killc01TestSummaryDay(d[0])
				s.KILLC01R[0] = math.Sqrt(s.KILLC01Q) + 1
				_, err := KILLC01AggregateSummaries(KILLC01killc01TestPlan(ids, []int64{1}, 1, KILLC01WeightsEqualDate, nil), []KILLC01SummaryDay{s})
				return err
			},
			want: KILLC01ErrInvalid,
		},
		{
			name: "summary negative q",
			run: func() error {
				d := goodDays()
				s := KILLC01killc01TestSummaryDay(d[0])
				s.KILLC01Q = -1
				_, err := KILLC01AggregateSummaries(KILLC01killc01TestPlan(ids, []int64{1}, 1, KILLC01WeightsEqualDate, nil), []KILLC01SummaryDay{s})
				return err
			},
			want: KILLC01ErrInvalid,
		},
		{
			name: "summary ragged C",
			run: func() error {
				d := goodDays()
				s := KILLC01killc01TestSummaryDay(d[0])
				s.KILLC01C[1] = s.KILLC01C[1][:1]
				_, err := KILLC01AggregateSummaries(KILLC01killc01TestPlan(ids, []int64{1}, 1, KILLC01WeightsEqualDate, nil), []KILLC01SummaryDay{s})
				return err
			},
			want: KILLC01ErrInvalid,
		},
		{
			name: "summary assets over cap",
			run: func() error {
				d := goodDays()
				s := KILLC01killc01TestSummaryDay(d[0])
				s.KILLC01Assets = KILLC01MaxAssetsPerDate + 1
				_, err := KILLC01AggregateSummaries(KILLC01killc01TestPlan(ids, []int64{1}, 1, KILLC01WeightsEqualDate, nil), []KILLC01SummaryDay{s})
				return err
			},
			want: KILLC01ErrCap,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if err := tc.run(); !errors.Is(err, tc.want) {
				t.Fatalf("error=%v want %v", err, tc.want)
			}
		})
	}
}
