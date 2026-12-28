package historical

import "testing"

func TestEnumerateSignFlipBasic(t *testing.T) {
	// n=2, values [1,-1], observed 0, all combinations satisfy >=0 so p=1
	res, err := EnumerateSignFlip([]int64{1, -1}, true)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.Numerator != 4 || res.Denominator != 4 {
		t.Fatalf("expected numerator=4 denominator=4, got %d/%d", res.Numerator, res.Denominator)
	}
	if res.AssumptionStatus != "" {
		t.Fatalf("expected empty assumption status, got %q", res.AssumptionStatus)
	}
}

func TestEnumerateSignFlipAllZero(t *testing.T) {
	res, err := EnumerateSignFlip([]int64{0, 0}, true)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.Numerator != 4 || res.Denominator != 4 {
		t.Fatalf("expected 4/4, got %d/%d", res.Numerator, res.Denominator)
	}
}

func TestEnumerateSignFlipAllPos(t *testing.T) {
	vals := []int64{1, 2, 3}
	res, err := EnumerateSignFlip(vals, true)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.Numerator != 2 || res.Denominator != 8 {
		t.Fatalf("expected 2/8, got %d/%d", res.Numerator, res.Denominator)
	}
}

func TestEnumerateSignFlipZeros(t *testing.T) {
	// Both zero positions participate in 2^n assignments even though they do
	// not change the sum: [0,1] and [1,0] must both have numerator 4/4.
	for _, values := range [][]int64{{0, 1}, {1, 0}, {-1, 0}} {
		res, err := EnumerateSignFlip(values, true)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if res.Numerator != 4 || res.Denominator != 4 {
			t.Fatalf("%v expected 4/4, got %d/%d", values, res.Numerator, res.Denominator)
		}
	}
}

func TestEnumerateSignFlipAgainstExhaustiveReference(t *testing.T) {
	cases := [][]int64{{1}, {0}, {1, -1}, {1, 0}, {0, 1}, {1, 2, 3}, {0, -2, 2, 0}, {1, -1, 0, 2}}
	for _, values := range cases {
		want := 0
		for mask := 0; mask < (1 << len(values)); mask++ {
			sum := int64(0)
			observed := int64(0)
			for i, v := range values {
				observed += v
				if mask&(1<<i) != 0 {
					sum -= v
				} else {
					sum += v
				}
			}
			abs := func(v int64) int64 {
				if v < 0 {
					return -v
				}
				return v
			}
			if abs(sum) >= abs(observed) {
				want++
			}
		}
		got, err := EnumerateSignFlip(values, true)
		if err != nil {
			t.Fatal(err)
		}
		if int(got.Numerator) != want || int(got.Denominator) != (1<<len(values)) {
			t.Fatalf("%v: got %d/%d want %d/%d", values, got.Numerator, got.Denominator, want, 1<<len(values))
		}
	}
}

func TestEnumerateSignFlipInvalidBounds(t *testing.T) {
	_, err := EnumerateSignFlip([]int64{1_000_000_001}, true)
	if err == nil {
		t.Fatalf("expected error for out-of-bounds value")
	}
}

func TestEnumerateSignFlipTooLargeN(t *testing.T) {
	vals := make([]int64, 19)
	for i := range vals {
		vals[i] = int64(i)
	}
	_, err := EnumerateSignFlip(vals, true)
	if err == nil {
		t.Fatalf("expected error for n>18")
	}
}

func TestEnumerateSignFlipAssumptionInvalid(t *testing.T) {
	res, err := EnumerateSignFlip([]int64{1, -1}, false)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.Denominator != 0 || res.Numerator != 0 {
		t.Fatalf("expected zero statistic when assumption invalid, got %d/%d", res.Numerator, res.Denominator)
	}
	if res.AssumptionStatus != "invalid assumption" {
		t.Fatalf("expected assumption status to indicate invalid, got %q", res.AssumptionStatus)
	}
}

// Benchmark for bounded enumeration at 14 and 16.
func BenchmarkSignFlipEnumeration14(b *testing.B) {
	vals := make([]int64, 14)
	for i := range vals {
		vals[i] = int64(i + 1)
	}
	for i := 0; i < b.N; i++ {
		_, _ = EnumerateSignFlip(vals, true)
	}
}

func BenchmarkSignFlipEnumeration16(b *testing.B) {
	vals := make([]int64, 16)
	for i := range vals {
		vals[i] = int64(i + 1)
	}
	for i := 0; i < b.N; i++ {
		_, _ = EnumerateSignFlip(vals, true)
	}
}

func TestSignFlipRecoveryOrderSignAndBounds(t *testing.T) {
	x := []int64{1000000000, -1000000000, 2, 0}
	before := append([]int64(nil), x...)
	a, e := EnumerateSignFlip(x, true)
	if e != nil || a.N != 4 || a.Denominator != 16 || a.ObservedSum != 2 {
		t.Fatalf("%+v %v", a, e)
	}
	for _, y := range [][]int64{{0, 2, -1000000000, 1000000000}, {-1000000000, 1000000000, -2, 0}} {
		b, e := EnumerateSignFlip(y, true)
		if e != nil || a.Numerator != b.Numerator || a.Denominator != b.Denominator {
			t.Fatalf("invariance %+v %+v %v", a, b, e)
		}
	}
	for i := range x {
		if x[i] != before[i] {
			t.Fatal("input mutated")
		}
	}
	if _, e := EnumerateSignFlip(nil, true); e == nil {
		t.Fatal("empty accepted")
	}
	if _, e := EnumerateSignFlip([]int64{-1000000001}, false); e == nil {
		t.Fatal("invalid bounds hidden by assumption")
	}
}
