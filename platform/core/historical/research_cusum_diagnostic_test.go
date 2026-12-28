package historical

import (
	"math"
	"math/big"
	"reflect"
	"testing"
)

func TestT900x169CUSUMNoCrossingAndShifts(t *testing.T) {
	none, err := T900x169CUSUMDetect([]float64{0, 0, 0}, 0, 1, 5)
	if err != nil || none.Crossing || none.Index != -1 {
		t.Fatalf("no crossing wrong: %+v err=%v", none, err)
	}
	pos, err := T900x169CUSUMDetect([]float64{3, 3, 3}, 0, 0, 5)
	if err != nil || !pos.Crossing || pos.Index != 1 || pos.Direction != 1 || pos.CPlus != 6 {
		t.Fatalf("positive shift wrong: %+v err=%v", pos, err)
	}
	neg, err := T900x169CUSUMDetect([]float64{-3, -3, -3}, 0, 0, 5)
	if err != nil || !neg.Crossing || neg.Index != 1 || neg.Direction != -1 || neg.CMinus != 6 {
		t.Fatalf("negative shift wrong: %+v err=%v", neg, err)
	}
}

func TestT900x169CUSUMEqualityResetAndEarlyStop(t *testing.T) {
	eq, err := T900x169CUSUMDetect([]float64{5}, 0, 0, 5)
	if err != nil || !eq.Crossing || eq.Direction != 1 || eq.Index != 0 {
		t.Fatalf("equality boundary wrong: %+v err=%v", eq, err)
	}
	alt, err := T900x169CUSUMDetect([]float64{4, -4, 4, -4}, 0, 0, 5)
	if err != nil || alt.Crossing {
		t.Fatalf("alternating reset wrong: %+v err=%v", alt, err)
	}
	early, err := T900x169CUSUMDetect([]float64{6, 100, 100}, 0, 0, 5)
	if err != nil || !early.Crossing || early.Index != 0 || len(early.Scores) != 2 {
		t.Fatalf("early crossing must stop: %+v err=%v", early, err)
	}
}

func TestT900x169CUSUMInvalidAndNoMutation(t *testing.T) {
	obs := []float64{1, 2, 3}
	before := append([]float64(nil), obs...)
	if _, err := T900x169CUSUMDetect(obs, 0, 0, 5); err != nil {
		t.Fatal(err)
	}
	for i := range obs {
		if obs[i] != before[i] {
			t.Fatal("input mutated")
		}
	}
	bad := []struct {
		o        []float64
		mu, k, h float64
	}{
		{nil, 0, 0, 5},
		{[]float64{math.NaN()}, 0, 0, 5},
		{[]float64{1}, math.Inf(1), 0, 5},
		{[]float64{1}, 0, -1, 5},
		{[]float64{1}, 0, 0, 0},
	}
	for i, b := range bad {
		if _, err := T900x169CUSUMDetect(b.o, b.mu, b.k, b.h); err == nil {
			t.Fatalf("bad case %d should reject", i)
		}
	}
}

func TestT900x169CUSUMNumericalRegressions(t *testing.T) {
	t.Run("large_center_small_accumulated_score", func(t *testing.T) {
		mu := math.Ldexp(1, 53)
		got, err := T900x169CUSUMDetect([]float64{mu + 2, mu + 2}, mu, 1, 3)
		if err != nil || got.Crossing || got.Index != -1 || got.CPlus != 2 || got.CMinus != 0 {
			t.Fatalf("false crossing or wrong centered score: %+v err=%v", got, err)
		}
	})
	t.Run("negative_intermediate_overflow_not_clipped", func(t *testing.T) {
		got, err := T900x169CUSUMDetect([]float64{-math.MaxFloat64}, 0, math.MaxFloat64, 1)
		if err == nil {
			t.Fatalf("overflow was hidden by clipping: %+v", got)
		}
	})
}

func TestT900x169CUSUMExtendedHandCases(t *testing.T) {
	for _, tc := range []struct {
		name     string
		x        []float64
		mu, k, h float64
		want     T900x169CUSUMResult
	}{
		{"fixed_center", []float64{7, 7, 7, 7}, 7, .5, 1, T900x169CUSUMResult{Index: -1, Scores: []float64{0, 0, 0, 0, 0, 0, 0, 0}}},
		{"alternating_reset", []float64{2, -2, 2, -2}, 0, 1, 2, T900x169CUSUMResult{Index: -1, CMinus: 1, Scores: []float64{1, 0, 0, 1, 1, 0, 0, 1}}},
		{"hand_positive", []float64{11, 9, 13, 12}, 10, .5, 3, T900x169CUSUMResult{Crossing: true, Index: 3, Direction: 1, CPlus: 4, Scores: []float64{.5, 0, 0, .5, 2.5, 0, 4, 0}}},
		{"hand_negative", []float64{9, 11, 7, 8}, 10, .5, 3, T900x169CUSUMResult{Crossing: true, Index: 3, Direction: -1, CMinus: 4, Scores: []float64{0, .5, .5, 0, 0, 2.5, 0, 4}}},
		{"negative_boundary", []float64{-2}, 0, 1, 1, T900x169CUSUMResult{Crossing: true, Index: 0, Direction: -1, CMinus: 1, Scores: []float64{0, 1}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			before := append([]float64(nil), tc.x...)
			got, err := T900x169CUSUMDetect(tc.x, tc.mu, tc.k, tc.h)
			if err != nil || !reflect.DeepEqual(got, tc.want) {
				t.Fatal(got, err, tc.want)
			}
			again, err := T900x169CUSUMDetect(tc.x, tc.mu, tc.k, tc.h)
			if err != nil || !reflect.DeepEqual(again, got) || !reflect.DeepEqual(tc.x, before) {
				t.Fatal("mutation/drift", again, err)
			}
		})
	}
	x := make([]float64, 1000000)
	got, err := T900x169CUSUMDetect(x, 0, 0, 1)
	if err != nil || got.Crossing || got.Index != -1 || got.CPlus != 0 || got.CMinus != 0 || len(got.Scores) != 2*len(x) {
		t.Fatal("bounded long center", err)
	}
	if _, err = T900x169CUSUMDetect(make([]float64, 1000001), 0, 0, 1); err == nil {
		t.Fatal("oversized sample")
	}
}

func TestT900x169CUSUMExtendedValidation(t *testing.T) {
	for _, p := range [][3]float64{{math.NaN(), 0, 5}, {math.Inf(-1), 0, 5}, {0, math.NaN(), 5}, {0, math.Inf(1), 5}, {0, 0, math.NaN()}, {0, 0, math.Inf(1)}, {0, 0, -1}} {
		if _, err := T900x169CUSUMDetect([]float64{1}, p[0], p[1], p[2]); err == nil {
			t.Fatal("parameter accepted", p)
		}
	}
	for _, x := range [][]float64{{1, math.NaN()}, {1, math.Inf(1)}, {1, math.Inf(-1)}} {
		if _, err := T900x169CUSUMDetect(x, 0, 0, 5); err == nil {
			t.Fatal("consumed nonfinite", x)
		}
	}
	max := math.MaxFloat64
	for _, tc := range []struct {
		x  []float64
		mu float64
	}{
		{[]float64{max}, -max},
		{[]float64{.75 * max, .75 * max}, 0},
		{[]float64{-.75 * max, -.75 * max}, 0},
	} {
		if _, err := T900x169CUSUMDetect(tc.x, tc.mu, 0, max); err == nil {
			t.Fatal("overflow accepted", tc)
		}
	}
}

func TestT900x169CUSUMTimedAndPrefix(t *testing.T) {
	timed := []T900x169CUSUMSample{{100, 2}, {103, 2}, {106, 1}}
	before := append([]T900x169CUSUMSample(nil), timed...)
	want, err := T900x169CUSUMDetect([]float64{2, 2}, 0, 1, 2)
	if err != nil {
		t.Fatal(err)
	}
	got, err := T900x169CUSUMDetectTimed(timed, 0, 1, 2)
	if err != nil || !reflect.DeepEqual(got, want) || !reflect.DeepEqual(timed, before) {
		t.Fatal(got, err, want)
	}
	// A malformed unconsumed row must not veto a previously determined crossing.
	timed[2] = T900x169CUSUMSample{At: 102, Value: math.NaN()}
	got, err = T900x169CUSUMDetectTimed(timed, 0, 1, 2)
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatal(got, err)
	}
	got, err = T900x169CUSUMDetect([]float64{2, 2, math.NaN()}, 0, 1, 2)
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatal(got, err)
	}
	for _, rows := range [][]T900x169CUSUMSample{
		nil, {{-1, 0}}, {{1, 0}, {1, 0}}, {{2, 0}, {1, 0}}, {{1, 0}, {3, 0}, {4, 0}},
		{{1, 0}, {2, math.NaN()}}, {{1, 0}, {2, math.Inf(1)}},
	} {
		if _, err := T900x169CUSUMDetectTimed(rows, 0, 0, 5); err == nil {
			t.Fatal("invalid timestamp/value", rows)
		}
	}
	// Extreme nonnegative timestamps have safe adjacent differences.
	got, err = T900x169CUSUMDetectTimed([]T900x169CUSUMSample{{math.MaxInt64 - 2, 0}, {math.MaxInt64 - 1, 0}, {math.MaxInt64, 0}}, 0, 0, 1)
	if err != nil || got.Crossing || len(got.Scores) != 6 {
		t.Fatal(got, err)
	}
}

// t900x169SuffixReference computes each tabular score by independently
// maximizing all contiguous suffix sums. All operands in the enumeration
// below are integers or halves, making the sums exact in binary64.
func t900x169SuffixReference(values []float64, mu, k, h float64) T900x169CUSUMResult {
	out := T900x169CUSUMResult{Index: -1}
	for end := range values {
		var p, m float64
		for begin := 0; begin <= end; begin++ {
			var ps, ms float64
			for j := begin; j <= end; j++ {
				ps += values[j] - mu - k
				ms += mu - values[j] - k
			}
			p, m = math.Max(p, ps), math.Max(m, ms)
		}
		out.CPlus, out.CMinus = p, m
		out.Scores = append(out.Scores, p, m)
		if p >= h || m >= h {
			out.Crossing = true
			out.Index = end
			out.Direction = 1
			if p < h || (m >= h && m > p) {
				out.Direction = -1
			}
			return out
		}
	}
	return out
}

func TestT900x169CUSUMIndependentReference(t *testing.T) {
	alphabet := []float64{-2, 0, 2}
	for mask := 0; mask < 729; mask++ {
		var values [6]float64
		var timed [6]T900x169CUSUMSample
		n := mask
		for i := range values {
			values[i] = alphabet[n%3]
			timed[i] = T900x169CUSUMSample{At: int64(100 + 3*i), Value: values[i]}
			n /= 3
		}
		before, timedBefore := values, timed
		for _, p := range [][3]float64{{0, 1, 2}, {.5, .5, 3}, {-.5, 0, 4}, {0, 2, 5}} {
			want := t900x169SuffixReference(values[:], p[0], p[1], p[2])
			got, err := T900x169CUSUMDetect(values[:], p[0], p[1], p[2])
			timedGot, timedErr := T900x169CUSUMDetectTimed(timed[:], p[0], p[1], p[2])
			if err != nil || timedErr != nil || !reflect.DeepEqual(got, want) || !reflect.DeepEqual(timedGot, want) || before != values || timedBefore != timed {
				t.Fatalf("path=%v params=%v got=%+v err=%v timed=%+v err=%v want=%+v", values, p, got, err, timedGot, timedErr, want)
			}
		}
	}
}

func TestT900x169CUSUMAllowanceBeforeAccumulation(t *testing.T) {
	m := math.Ldexp(1, 53)
	for _, tc := range []struct {
		name string
		x    []float64
		want T900x169CUSUMResult
	}{
		{"positive", []float64{m, m}, T900x169CUSUMResult{Crossing: true, Index: 1, Direction: 1, CPlus: 2, Scores: []float64{1, 0, 2, 0}}},
		{"negative", []float64{-m, -m}, T900x169CUSUMResult{Crossing: true, Index: 1, Direction: -1, CMinus: 2, Scores: []float64{0, 1, 0, 2}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := T900x169CUSUMDetect(tc.x, 0, m-1, 2)
			if err != nil || !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("lost accumulated score: got %+v err=%v want %+v", got, err, tc.want)
			}
		})
	}
}

// t900x169ExactSuffixReference evaluates the maximum contiguous suffix sums
// directly using exact rationals of the binary64 inputs, not the recurrence or
// rounded intermediate increments. Test configurations keep the nonnegative
// scores representable while exercising large offsetting terms.
func t900x169ExactSuffixReference(values []float64, mu, k, h float64) T900x169CUSUMResult {
	out := T900x169CUSUMResult{Index: -1}
	muRat, kRat, hRat := new(big.Rat).SetFloat64(mu), new(big.Rat).SetFloat64(k), new(big.Rat).SetFloat64(h)
	for end := range values {
		var maxP, maxM big.Rat
		for start := 0; start <= end; start++ {
			var p, m big.Rat
			for j := start; j <= end; j++ {
				d := new(big.Rat).Sub(new(big.Rat).SetFloat64(values[j]), muRat)
				p.Add(&p, new(big.Rat).Sub(d, kRat))
				m.Add(&m, new(big.Rat).Sub(new(big.Rat).Neg(d), kRat))
			}
			if p.Cmp(&maxP) > 0 {
				maxP.Set(&p)
			}
			if m.Cmp(&maxM) > 0 {
				maxM.Set(&m)
			}
		}
		out.CPlus, _ = maxP.Float64()
		out.CMinus, _ = maxM.Float64()
		out.Scores = append(out.Scores, out.CPlus, out.CMinus)
		if maxP.Cmp(hRat) >= 0 || maxM.Cmp(hRat) >= 0 {
			out.Crossing = true
			out.Index = end
			out.Direction = 1
			if maxP.Cmp(hRat) < 0 || (maxM.Cmp(hRat) >= 0 && maxM.Cmp(&maxP) > 0) {
				out.Direction = -1
			}
			return out
		}
	}
	return out
}

func TestT900x169CUSUMExactLargeOffsetReference(t *testing.T) {
	m := math.Ldexp(1, 53)
	for _, tc := range []struct {
		name     string
		alphabet [5]float64
		mu, k, h float64
	}{
		{"large_allowance", [5]float64{-m, -(m - 1), 0, m - 1, m}, 0, m - 1, 3},
		{"large_positive_center", [5]float64{m - 2, m - 1, m, m + 2, m + 4}, m, .5, 4},
		{"large_negative_center", [5]float64{-m - 4, -m - 2, -m, -m + 1, -m + 2}, -m, .5, 4},
	} {
		t.Run(tc.name, func(t *testing.T) {
			// Exhaust every 4-row path over five values: 625 paths/config.
			for code := 0; code < 625; code++ {
				var x [4]float64
				var timed [4]T900x169CUSUMSample
				n := code
				for i := range x {
					x[i] = tc.alphabet[n%5]
					timed[i] = T900x169CUSUMSample{At: int64(100 + 3*i), Value: x[i]}
					n /= 5
				}
				want := t900x169ExactSuffixReference(x[:], tc.mu, tc.k, tc.h)
				old, oldTimed := x, timed
				got, err := T900x169CUSUMDetect(x[:], tc.mu, tc.k, tc.h)
				timedGot, timedErr := T900x169CUSUMDetectTimed(timed[:], tc.mu, tc.k, tc.h)
				if err != nil || timedErr != nil || !reflect.DeepEqual(got, want) || !reflect.DeepEqual(timedGot, want) || x != old || timed != oldTimed {
					t.Fatalf("path=%v got=%+v err=%v timed=%+v timedErr=%v want=%+v", x, got, err, timedGot, timedErr, want)
				}
			}
		})
	}
}

func TestT900x169CUSUMExactStateCrossings(t *testing.T) {
	m := math.Ldexp(1, 53)
	for _, tc := range []struct {
		name     string
		x        []float64
		mu, k, h float64
		want     T900x169CUSUMResult
	}{
		{"exact_center_allowance_positive", []float64{m}, -1, m, 1, T900x169CUSUMResult{Crossing: true, Index: 0, Direction: 1, CPlus: 1, Scores: []float64{1, 0}}},
		{"exact_center_allowance_negative", []float64{-m}, 1, m, 1, T900x169CUSUMResult{Crossing: true, Index: 0, Direction: -1, CMinus: 1, Scores: []float64{0, 1}}},
		{"retain_subulp_accumulation_positive", []float64{m, 1, 1}, 0, 0, m + 2, T900x169CUSUMResult{Crossing: true, Index: 2, Direction: 1, CPlus: m + 2, Scores: []float64{m, 0, m, 0, m + 2, 0}}},
		{"retain_subulp_accumulation_negative", []float64{-m, -1, -1}, 0, 0, m + 2, T900x169CUSUMResult{Crossing: true, Index: 2, Direction: -1, CMinus: m + 2, Scores: []float64{0, m, 0, m, 0, m + 2}}},
		{"rounded_display_not_crossing", []float64{m, 1.5}, 0, 0, m + 2, T900x169CUSUMResult{Index: -1, CPlus: m + 2, Scores: []float64{m, 0, m + 2, 0}}},
		{"rounded_display_then_exact_crossing", []float64{m, 1.5, .5}, 0, 0, m + 2, T900x169CUSUMResult{Crossing: true, Index: 2, Direction: 1, CPlus: m + 2, Scores: []float64{m, 0, m + 2, 0, m + 2, 0}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := T900x169CUSUMDetect(tc.x, tc.mu, tc.k, tc.h)
			if err != nil || !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("exact state mismatch: got %+v err=%v want %+v", got, err, tc.want)
			}
			ref := t900x169ExactSuffixReference(tc.x, tc.mu, tc.k, tc.h)
			if !reflect.DeepEqual(ref, tc.want) {
				t.Fatalf("independent reference mismatch: got %+v want %+v", ref, tc.want)
			}
			rows := make([]T900x169CUSUMSample, len(tc.x))
			for i, v := range tc.x {
				rows[i] = T900x169CUSUMSample{At: int64(100 + i), Value: v}
			}
			timed, timedErr := T900x169CUSUMDetectTimed(rows, tc.mu, tc.k, tc.h)
			if timedErr != nil || !reflect.DeepEqual(timed, tc.want) {
				t.Fatalf("timed exact mismatch: %+v err=%v want %+v", timed, timedErr, tc.want)
			}
		})
	}
}

func TestT900x169CUSUMExactSubnormalAndRangeBoundary(t *testing.T) {
	u := math.SmallestNonzeroFloat64
	m := math.Ldexp(1, 53)
	for _, tc := range []struct {
		x        []float64
		mu, k, h float64
	}{
		{[]float64{u, u, u}, 0, 0, 3 * u},
		{[]float64{-u, -u, -u}, 0, 0, 3 * u},
		{[]float64{m}, -u, m, u},
		{[]float64{-m}, u, m, u},
		{[]float64{m, u}, 0, 0, m + 2},
		{[]float64{math.MaxFloat64}, 0, 0, math.MaxFloat64},
	} {
		want := t900x169ExactSuffixReference(tc.x, tc.mu, tc.k, tc.h)
		got, err := T900x169CUSUMDetect(tc.x, tc.mu, tc.k, tc.h)
		if err != nil || !reflect.DeepEqual(got, want) {
			t.Fatalf("subnormal/range path %+v got %+v err=%v want %+v", tc, got, err, want)
		}
	}
	// Exact intermediates just beyond MaxFloat64 are rejected even if
	// converting to float64 could round them back to the largest finite value.
	max := math.MaxFloat64
	for _, tc := range []struct {
		x     []float64
		mu, k float64
	}{
		{[]float64{max}, -u, 0},
		{[]float64{-max}, u, 0},
		{[]float64{-max}, 0, u},
		{[]float64{max}, 0, u},
	} {
		if _, err := T900x169CUSUMDetect(tc.x, tc.mu, tc.k, 1); err == nil {
			t.Fatalf("hidden exact overflow accepted: %+v", tc)
		}
	}
}

func BenchmarkT900x169CUSUMBoundedBinary64Span(b *testing.B) {
	// A million consumed samples with a mix of tiny and very large exponents
	// exercises exact dyadic arithmetic without crossing the fixed threshold.
	x := make([]float64, 1000000)
	m := math.Ldexp(1, 53)
	for i := range x {
		if i%2 == 0 {
			x[i] = m
		} else {
			x[i] = -m
		}
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		got, err := T900x169CUSUMDetect(x, math.SmallestNonzeroFloat64, m-1, 10)
		if err != nil || got.Crossing || len(got.Scores) != 2*len(x) {
			b.Fatal("bounded span", err)
		}
	}
}

func TestT900x169CUSUMExactBinary64UnitConversion(t *testing.T) {
	var units big.Int
	denom := new(big.Int).Lsh(big.NewInt(1), 1074)
	display := new(big.Float).SetPrec(2098).SetMode(big.ToNearestEven)
	// Fixed mantissas across every exponent, including subnormals and the
	// largest finite normal exponent. Verify against independent exact Rat.
	for exponent := uint64(0); exponent < 2047; exponent++ {
		for _, fraction := range []uint64{0, 1, (1 << 51) + 1, (1 << 52) - 1} {
			for _, sign := range []uint64{0, 1 << 63} {
				x := math.Float64frombits(sign | exponent<<52 | fraction)
				t900x169ExactUnits(&units, x)
				want := new(big.Rat).SetFloat64(x)
				got := new(big.Rat).SetFrac(&units, denom)
				if got.Cmp(want) != 0 {
					t.Fatalf("exact units mismatch for bits %x", math.Float64bits(x))
				}
				if rounded := t900x169DisplayUnits(display, &units); rounded != x {
					t.Fatalf("roundtrip mismatch for bits %x got %g", math.Float64bits(x), rounded)
				}
			}
		}
	}
}
