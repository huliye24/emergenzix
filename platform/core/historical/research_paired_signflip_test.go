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
    // values [0,1] observed sum 1
    res, err := EnumerateSignFlip([]int64{0, 1}, true)
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }
    if res.Numerator != 2 || res.Denominator != 4 {
        t.Fatalf("expected 2/4, got %d/%d", res.Numerator, res.Denominator)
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
