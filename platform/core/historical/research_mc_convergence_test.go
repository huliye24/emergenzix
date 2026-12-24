package historical

import (
	"math"
	"testing"
)

func mcAlmostEqual(a, b, eps float64) bool {
	if a == b {
		return true
	}
	diff := a - b
	if diff < 0 {
		diff = -diff
	}
	return diff <= eps
}

func TestH202_PrefixConvergence_iid(t *testing.T) {
	outcomes := []float64{1, 2, 3, 4, 5}
	checkpoints := []int{2, 4, 5}
	res, err := PrefixConvergence(outcomes, checkpoints, true)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(res) != 3 {
		t.Fatalf("expected 3 results, got %d", len(res))
	}
	// First checkpoint
	r1 := res[0]
	if r1.Count != 2 || !mcAlmostEqual(r1.Mean, 1.5, 1e-12) || !mcAlmostEqual(r1.SampleVar, 0.5, 1e-12) {
		t.Fatalf("first checkpoint incorrect %+v", r1)
	}
	if !mcAlmostEqual(r1.SE, math.Sqrt(0.5/2), 1e-12) || !r1.SEAssumed {
		t.Fatalf("SE incorrect first: %+v", r1)
	}
	// Delta mean
	if !mcAlmostEqual(r1.DeltaMean, 1.5, 1e-12) {
		t.Fatalf("delta mean first incorrect: %v", r1.DeltaMean)
	}

	// Second checkpoint
	r2 := res[1]
	if r2.Count != 4 || !mcAlmostEqual(r2.Mean, 2.5, 1e-12) || !mcAlmostEqual(r2.SampleVar, 5.0/3.0, 1e-12) {
		t.Fatalf("second checkpoint incorrect %+v", r2)
	}
	expectedSE2 := math.Sqrt((5.0 / 3.0) / 4)
	if !mcAlmostEqual(r2.SE, expectedSE2, 1e-12) || !r2.SEAssumed {
		t.Fatalf("SE incorrect second: %+v", r2)
	}
	if !mcAlmostEqual(r2.DeltaMean, 1.0, 1e-12) {
		t.Fatalf("delta mean second incorrect: %v", r2.DeltaMean)
	}

	// Third checkpoint
	r3 := res[2]
	if r3.Count != 5 || !mcAlmostEqual(r3.Mean, 3.0, 1e-12) || !mcAlmostEqual(r3.SampleVar, 2.5, 1e-12) {
		t.Fatalf("third checkpoint incorrect %+v", r3)
	}
	expectedSE3 := math.Sqrt(2.5 / 5)
	if !mcAlmostEqual(r3.SE, expectedSE3, 1e-12) || !r3.SEAssumed {
		t.Fatalf("SE incorrect third: %+v", r3)
	}
	if !mcAlmostEqual(r3.DeltaMean, 0.5, 1e-12) {
		t.Fatalf("delta mean third incorrect: %v", r3.DeltaMean)
	}
}

func TestH202_PrefixConvergence_invalid(t *testing.T) {
	outcomes := []float64{1, 2, 3}
	// duplicate checkpoint
	_, err := PrefixConvergence(outcomes, []int{2, 2}, true)
	if err == nil {
		t.Fatalf("expected error for duplicate checkpoints")
	}
	// out of range
	_, err = PrefixConvergence(outcomes, []int{1, 4}, true)
	if err == nil {
		t.Fatalf("expected error for out-of-range checkpoints")
	}
	// unsorted
	_, err = PrefixConvergence(outcomes, []int{3, 2}, true)
	if err == nil {
		t.Fatalf("expected error for unsorted checkpoints")
	}
}

func TestH202_PrefixConvergence_nonIID(t *testing.T) {
	outcomes := []float64{1, 2, 3, 4, 5}
	checkpoints := []int{2, 5}
	res, err := PrefixConvergence(outcomes, checkpoints, false)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(res) != 2 {
		t.Fatalf("expected 2 results, got %d", len(res))
	}
	for _, r := range res {
		if r.SEAssumed {
			t.Fatalf("SEAssumed should be false when iid=false")
		}
		if r.SE != 0 {
			t.Fatalf("SE should be zero when iid=false, got %v", r.SE)
		}
	}
}

func TestPrefixRejectOverflow(t *testing.T) {
	for _, v := range []float64{math.NaN(), math.MaxFloat64} {
		if _, e := PrefixConvergence([]float64{1, 2, v}, []int{2}, true); e == nil {
			t.Fatal(v)
		}
	}
}

func TestPrefixTransient(t *testing.T) {
	x := []float64{1, 1, 10, 1, 1, 1}
	r, e := PrefixConvergence(x, []int{2, 3, 6}, true)
	if e != nil || x[2] != 10 || r[0].SampleVar != 0 || r[0].HasPrevious || r[1].Mean != 4 || r[1].SampleVar != 27 || r[2].Mean != 2.5 || r[2].DeltaMean != -1.5 {
		t.Fatal(r, e)
	}
}
