package historical

import (
	"math"
	"math/rand"
	"testing"
	"time"
)

func c214AlmostEqual(a, b, tol float64) bool {
	if math.IsNaN(a) && math.IsNaN(b) {
		return true
	}
	return math.Abs(a-b) <= tol
}

func TestAccumulatorEmpty(t *testing.T) {
	var a Accumulator
	if a.Count != 0 {
		t.Fatalf("expected count 0, got %d", a.Count)
	}
	if !math.IsNaN(a.MeanValue()) {
		t.Fatalf("expected NaN mean for empty acc")
	}
	if !math.IsNaN(a.SampleVariance()) {
		t.Fatalf("expected NaN sample var for empty acc")
	}
	if !math.IsNaN(a.PopulationVariance()) {
		t.Fatalf("expected NaN population var for empty acc")
	}
}

func TestAccumulatorOne(t *testing.T) {
	var a Accumulator
	if err := a.Add(42.0); err != nil {
		t.Fatalf("add error: %v", err)
	}
	if a.Count != 1 {
		t.Fatalf("count=%d", a.Count)
	}
	if a.MeanValue() != 42.0 {
		t.Fatalf("mean=%v", a.MeanValue())
	}
	if !math.IsNaN(a.SampleVariance()) {
		t.Fatalf("sample var %v", a.SampleVariance())
	}
	if a.PopulationVariance() != 0.0 {
		t.Fatalf("pop var %v", a.PopulationVariance())
	}
}

func TestAccumulatorTwo(t *testing.T) {
	var a Accumulator
	a.Add(1.0)
	a.Add(3.0)
	if a.Count != 2 {
		t.Fatalf("count=%d", a.Count)
	}
	if a.MeanValue() != 2.0 {
		t.Fatalf("mean=%v", a.MeanValue())
	}
	// Var sample: (1-2)^2+(3-2)^2 / (2-1)=2
	if a.SampleVariance() != 2.0 {
		t.Fatalf("sample var=%v", a.SampleVariance())
	}
}

func TestAccumulatorLargeOffsetSmallVariance(t *testing.T) {
	var a Accumulator
	base := 1e6
	a.Add(base + 0.5)
	a.Add(base - 0.5)
	if a.Count != 2 {
		t.Fatalf("count=%d", a.Count)
	}
	// mean should be base
	if !c214AlmostEqual(a.MeanValue(), base, 1e-9) {
		t.Fatalf("mean=%v, expected %v", a.MeanValue(), base)
	}
	// Use exactly representable offsets: sample variance = 0.5.
	if !c214AlmostEqual(a.SampleVariance(), 0.5, 1e-12) {
		t.Fatalf("sample variance=%v", a.SampleVariance())
	}
}

func TestAccumulatorInvalid(t *testing.T) {
	var a Accumulator
	if err := a.Add(math.NaN()); err == nil {
		t.Fatalf("expected error for NaN")
	}
	if a.Count != 0 {
		t.Fatalf("count changed after failed add")
	}
	if err := a.Add(math.Inf(1)); err == nil {
		t.Fatalf("expected error for Inf")
	}
}

func TestMergeDeterministic(t *testing.T) {
	// create two substreams
	var a Accumulator
	var b Accumulator
	dataA := []float64{1, 2, 3}
	dataB := []float64{4, 5}
	for _, v := range dataA {
		a.Add(v)
	}
	for _, v := range dataB {
		b.Add(v)
	}
	// merge A+B
	a2 := a
	if err := a2.Merge(&b); err != nil {
		t.Fatalf("merge error: %v", err)
	}
	// merge B+A
	b2 := b
	if err := b2.Merge(&a); err != nil {
		t.Fatalf("merge error: %v", err)
	}
	if a2.Count != b2.Count || !c214AlmostEqual(a2.MeanValue(), b2.MeanValue(), 1e-12) {
		t.Fatalf("merging order produced different results")
	}
}

func TestMergeWithEmpty(t *testing.T) {
	var a Accumulator
	var b Accumulator
	a.Add(10)
	if err := a.Merge(&b); err != nil {
		t.Fatalf("merge error: %v", err)
	}
	if a.MeanValue() != 10 {
		t.Fatalf("mean changed after merging empty")
	}
}

func TestStressSimple(t *testing.T) {
	rnd := rand.New(rand.NewSource(time.Now().UnixNano()))
	const N = 100000
	var acc Accumulator
	var sum float64
	var sumSq float64
	for i := 0; i < N; i++ {
		v := rnd.Float64()*200 - 100
		acc.Add(v)
		sum += v
		sumSq += v * v
	}
	if acc.Count != uint64(N) {
		t.Fatalf("expected count %d, got %d", N, acc.Count)
	}
	// mean check
	expectedMean := sum / float64(N)
	if !c214AlmostEqual(acc.MeanValue(), expectedMean, 1e-10) {
		t.Fatalf("mean mismatch: got %v expected %v", acc.MeanValue(), expectedMean)
	}
	// population variance check
	expectedPopVar := (sumSq - sum*sum/float64(N)) / float64(N)
	if !c214AlmostEqual(acc.PopulationVariance(), expectedPopVar, 1e-10) {
		t.Fatalf("pop var mismatch: got %v expected %v", acc.PopulationVariance(), expectedPopVar)
	}
}

func TestAccumulatorAddOverflowAtomic(t *testing.T) {
	var a Accumulator
	if err := a.Add(math.MaxFloat64); err != nil {
		t.Fatal(err)
	}
	before := a
	if err := a.Add(-math.MaxFloat64); err == nil {
		t.Fatal("expected overflow rejection")
	}
	if a != before {
		t.Fatalf("state mutated on failed add: got %+v want %+v", a, before)
	}
}
func TestAccumulatorMergeOverflowAtomic(t *testing.T) {
	var a Accumulator
	if err := a.Add(math.MaxFloat64); err != nil {
		t.Fatal(err)
	}
	b := Accumulator{Count: 1, Mean: -math.MaxFloat64, M2: 0}
	before := a
	if err := a.Merge(&b); err == nil {
		t.Fatal("expected merge overflow rejection")
	}
	if a != before {
		t.Fatalf("state mutated on failed merge: got %+v want %+v", a, before)
	}
}
