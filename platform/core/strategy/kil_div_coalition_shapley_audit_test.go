package strategy

import (
	"fmt"
	"math"
	"math/bits"
	"reflect"
	"testing"
)

func kildiv05Fixture(n int, scores []float64) KILDIV05Input {
	p := KILDIV05Protocol{Scope: KILDIV05SyntheticScope, SnapshotID: "snapshot", DataRevision: "rev1", TrainCohort: "train", DevelopmentCohort: "development", TrainFitProtocol: "fit", RefitProtocol: "refit", EvalProtocol: "evaluate", CostProtocol: "cost", MetricID: "metric", BudgetID: "budget", Cutoff: 100}
	in := KILDIV05Input{Protocol: p}
	for i := 0; i < n; i++ {
		in.Factors = append(in.Factors, fmt.Sprintf("factor%d", i))
	}
	p.FactorFamilySHA256, _ = KILDIV05FactorFamilyHash(in.Factors)
	in.Protocol = p
	for m, v := range scores {
		in.Coalitions = append(in.Coalitions, KILDIV05Coalition{Mask: uint64(m), Protocol: p, ReceiptID: fmt.Sprintf("score%d", m), RefitReceiptID: fmt.Sprintf("fit%d", m), AvailableAt: 100, Known: true, Score: v})
	}
	return in
}
func kildiv05Assert(t *testing.T, in KILDIV05Input, want []float64) {
	t.Helper()
	got, e := KILDIV05ComputeExactShapley(in)
	if e != nil || got.Status != KILDIV05StatusComplete || got.Supported != got.Expected || len(got.Contributions) != len(want) || got.Terms != len(want)*(1<<(len(want)-1)) || math.Abs(got.Residual) > got.Tolerance {
		t.Fatalf("invalid attribution %+v %v", got, e)
	}
	for i, v := range want {
		if got.Contributions[i].FactorID != in.Factors[i] || math.Abs(got.Contributions[i].Phi-v) > 1e-12*math.Max(1, math.Abs(v)) {
			t.Fatalf("factor %d got %.16g want %.16g", i, got.Contributions[i].Phi, v)
		}
	}
}
func TestKILDIV05AdditiveRedundantSynergyHarmful(t *testing.T) {
	scores := make([]float64, 8)
	for m := range scores {
		scores[m] = 2
		if m&1 != 0 {
			scores[m] += 3
		}
		if m&2 != 0 {
			scores[m] -= 4
		}
		if m&4 != 0 {
			scores[m] += 1
		}
	}
	kildiv05Assert(t, kildiv05Fixture(3, scores), []float64{3, -4, 1})
	kildiv05Assert(t, kildiv05Fixture(2, []float64{0, 1, 1, 1}), []float64{.5, .5})
	kildiv05Assert(t, kildiv05Fixture(2, []float64{0, 0, 0, 1}), []float64{.5, .5})
	kildiv05Assert(t, kildiv05Fixture(2, []float64{0, 1, 1, 0}), []float64{0, 0})
	kildiv05Assert(t, kildiv05Fixture(2, []float64{0, 2, -1, 1}), []float64{2, -1})
	kildiv05Assert(t, kildiv05Fixture(1, []float64{2.5, 6.3}), []float64{3.8})
}
func TestKILDIV05OriginalNaNCounterexample(t *testing.T) {
	for _, bad := range []float64{math.NaN(), math.Inf(1), math.Inf(-1)} {
		if got, e := KILDIV05ComputeExactShapley(kildiv05Fixture(1, []float64{0, bad})); e == nil || got.Status != KILDIV05StatusInvalid || got.Contributions != nil {
			t.Fatalf("nonfinite coalition accepted: %+v %v", got, e)
		}
	}
}
func TestKILDIV05OriginalEmptyFactorCounterexample(t *testing.T) {
	if got, e := KILDIV05ComputeExactShapley(kildiv05Fixture(0, []float64{1})); e == nil || got.Status != KILDIV05StatusInvalid || got.Contributions != nil {
		t.Fatalf("empty factor family accepted: %+v %v", got, e)
	}
}
func TestKILDIV05MissingAndMismatchedEvidence(t *testing.T) {
	for _, change := range []func(*KILDIV05Input){
		func(x *KILDIV05Input) { x.Coalitions = x.Coalitions[:3] },
		func(x *KILDIV05Input) { x.Coalitions[0].Known = false; x.Coalitions[0].Score = math.NaN() },
		func(x *KILDIV05Input) { x.Coalitions[1].AvailableAt = 101; x.Coalitions[1].Score = math.Inf(1) },
	} {
		x := kildiv05Fixture(2, []float64{0, 2, -1, 1})
		change(&x)
		got, e := KILDIV05ComputeExactShapley(x)
		if e != nil || got.Status != KILDIV05StatusUnknown || got.Expected != 4 || got.Supported != 3 || got.Contributions != nil || got.Terms != 0 {
			t.Fatal(got, e)
		}
	}
	for _, change := range []func(*KILDIV05Input){
		func(x *KILDIV05Input) { x.Coalitions[0].Protocol.DevelopmentCohort = "other" },
		func(x *KILDIV05Input) { x.Coalitions[1].Protocol.CostProtocol = "other" },
		func(x *KILDIV05Input) { x.Coalitions[1].Protocol.BudgetID = "other" },
		func(x *KILDIV05Input) { x.Coalitions[1].Mask = 0 },
		func(x *KILDIV05Input) { x.Coalitions[1].Mask = 4 },
		func(x *KILDIV05Input) { x.Coalitions[1].ReceiptID = x.Coalitions[0].ReceiptID },
		func(x *KILDIV05Input) { x.Coalitions[1].RefitReceiptID = x.Coalitions[0].RefitReceiptID },
		func(x *KILDIV05Input) { x.Factors[1] = x.Factors[0] },
		func(x *KILDIV05Input) { x.Protocol.Scope = "SEALED_TEST" },
		func(x *KILDIV05Input) { x.Coalitions[1].AvailableAt = -1 },
	} {
		x := kildiv05Fixture(2, []float64{0, 2, -1, 1})
		change(&x)
		got, e := KILDIV05ComputeExactShapley(x)
		if e == nil || got.Status != KILDIV05StatusInvalid || got.Contributions != nil {
			t.Fatal(got, e)
		}
	}
}
func TestKILDIV05BoundedAndExtremeArithmetic(t *testing.T) {
	max := math.MaxFloat64
	kildiv05Assert(t, kildiv05Fixture(2, []float64{max, max, max, max}), []float64{0, 0})
	kildiv05Assert(t, kildiv05Fixture(2, []float64{0, max, -max, 0}), []float64{max, -max})
	for _, x := range []KILDIV05Input{kildiv05Fixture(1, []float64{-max, max}), kildiv05Fixture(KILDIV05MaxFactors+1, nil)} {
		if got, e := KILDIV05ComputeExactShapley(x); e == nil || got.Status != KILDIV05StatusInvalid || got.Contributions != nil {
			t.Fatal(got, e)
		}
	}
	x := kildiv05Fixture(2, []float64{0, 1, 1, 2})
	x.Coalitions = append(x.Coalitions, x.Coalitions[0])
	if got, e := KILDIV05ComputeExactShapley(x); e == nil || got.Status != KILDIV05StatusInvalid {
		t.Fatal(got, e)
	}
}

// Independent permutation-order reference for small fixtures, not the
// coalition weighting formula. Each permutation contributes its marginal.
func kildiv05PermutationOracle(n int, scores []float64) []float64 {
	sums := make([]float64, n)
	count := 0
	var step func(int)
	path := make([]int, 0, n)
	step = func(mask int) {
		if len(path) == n {
			count++
			prev := 0
			for _, i := range path {
				next := prev | (1 << i)
				sums[i] += scores[next] - scores[prev]
				prev = next
			}
			return
		}
		for i := 0; i < n; i++ {
			if mask&(1<<i) == 0 {
				path = append(path, i)
				step(mask | (1 << i))
				path = path[:len(path)-1]
			}
		}
	}
	step(0)
	for i := range sums {
		sums[i] /= float64(count)
	}
	return sums
}
func TestKILDIV05IndependentReferenceAndImmutability(t *testing.T) {
	for n := 1; n <= 5; n++ {
		scores := make([]float64, 1<<n)
		for m := range scores {
			scores[m] = float64((m*17+bits.OnesCount(uint(m))*11)%23 - 12)
		}
		x := kildiv05Fixture(n, scores)
		before := kildiv05Fixture(n, scores)
		want := kildiv05PermutationOracle(n, scores)
		kildiv05Assert(t, x, want)
		if !reflect.DeepEqual(x, before) {
			t.Fatal("input mutation")
		}
		a, e := KILDIV05ComputeExactShapley(x)
		if e != nil {
			t.Fatal(e)
		}
		for i, j := 0, len(x.Coalitions)-1; i < j; i, j = i+1, j-1 {
			x.Coalitions[i], x.Coalitions[j] = x.Coalitions[j], x.Coalitions[i]
		}
		b, e := KILDIV05ComputeExactShapley(x)
		if e != nil || !reflect.DeepEqual(a, b) {
			t.Fatal("order dependence", e)
		}
	}
}

// Nonzero exact Shapley contributions that round to zero are not representable.
// A broad reconciliation tolerance must not mask either sign of underflow.
func TestKILDIV05SubnormalSynergyUnderflow(t *testing.T) {
	for _, score := range []float64{math.SmallestNonzeroFloat64, -math.SmallestNonzeroFloat64} {
		got, e := KILDIV05ComputeExactShapley(kildiv05Fixture(2, []float64{0, 0, 0, score}))
		if e == nil || got.Status != KILDIV05StatusInvalid || got.Contributions != nil {
			t.Errorf("nonzero half-subnormal contribution accepted: score=%g result=%+v err=%v", score, got, e)
		}
		// The nearest larger pure-synergy example divides exactly into the
		// representable smallest positive or negative subnormal for each factor.
		good, e := KILDIV05ComputeExactShapley(kildiv05Fixture(2, []float64{0, 0, 0, 2 * score}))
		if e != nil || good.Status != KILDIV05StatusComplete || len(good.Contributions) != 2 || good.Contributions[0].Phi != score || good.Contributions[1].Phi != score {
			t.Fatalf("representable subnormal attribution lost: score=%g result=%+v err=%v", score, good, e)
		}
	}
}

// Fixed masks and receipts bind the ordered factor identities, not merely
// the number of factors. Relabeling a family must not relabel contributions.
func TestKILDIV05FrozenFactorIdentityRegression(t *testing.T) {
	for _, rename := range []bool{false, true} {
		in := kildiv05Fixture(2, []float64{0, 2, -1, 1})
		if rename {
			in.Factors[0] = "replacement"
		} else {
			in.Factors[0], in.Factors[1] = in.Factors[1], in.Factors[0]
		}
		got, e := KILDIV05ComputeExactShapley(in)
		if e == nil || got.Status != KILDIV05StatusInvalid || got.Contributions != nil {
			t.Errorf("relabelled fixed mask evidence accepted: %+v %v", got, e)
		}
	}
}

func TestKILDIV05FactorFamilyHashAndRowBinding(t *testing.T) {
	a, e := KILDIV05FactorFamilyHash([]string{"a", "bc"})
	if e != nil {
		t.Fatal(e)
	}
	b, e := KILDIV05FactorFamilyHash([]string{"ab", "c"})
	if e != nil || a == b {
		t.Fatal("length framing ambiguous", e)
	}
	c, e := KILDIV05FactorFamilyHash([]string{"bc", "a"})
	if e != nil || a == c {
		t.Fatal("order omitted", e)
	}
	d, e := KILDIV05FactorFamilyHash([]string{"a", "bc"})
	if e != nil || d != a {
		t.Fatal("nondeterministic", e)
	}
	x := kildiv05Fixture(2, []float64{0, 2, -1, 1})
	// Updating the top-level ordered factor declaration alone cannot authorize
	// old row receipts for a different ordered family.
	x.Factors[0], x.Factors[1] = x.Factors[1], x.Factors[0]
	x.Protocol.FactorFamilySHA256, _ = KILDIV05FactorFamilyHash(x.Factors)
	if got, e := KILDIV05ComputeExactShapley(x); e == nil || got.Status != KILDIV05StatusInvalid || got.Contributions != nil {
		t.Fatal("row family binding omitted", got, e)
	}
}
