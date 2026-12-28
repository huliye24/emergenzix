package strategy

import (
	"math"
	"testing"
)

func TestT900x329IchimokuAccounting(t *testing.T) {
	// Create synthetic series: close = high = low = index+1 for 80 periods.
	n := 80
	high := make([]float64, n)
	low := make([]float64, n)
	close := make([]float64, n)
	for i := 0; i < n; i++ {
		val := float64(i + 1) // start from 1
		high[i] = val
		low[i] = val
		close[i] = val
	}

	res, err := T900x329NewIchimoku(high, low, close)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(res.Tenkan) != n || len(res.Kijun) != n || len(res.SpanA) != n || len(res.SpanB) != n || len(res.Chikou) != n {
		t.Fatalf("result slices length mismatch: %v %v %v %v %v", len(res.Tenkan), len(res.Kijun), len(res.SpanA), len(res.SpanB), len(res.Chikou))
	}

	// 1. Tenkan on day 9 (index 8) should equal 5.0
	if got := res.Tenkan[8]; math.Abs(got-5.0) > 1e-9 {
		t.Fatalf("Tenkan[8] expected 5.0 got %f", got)
	}

	// 2. Kijun on day 26 (index 25) expected 13.5
	if got := res.Kijun[25]; math.Abs(got-13.5) > 1e-9 {
		t.Fatalf("Kijun[25] expected 13.5 got %f", got)
	}

	// 3. SenkouSpanA on index 51 (i=25 + 26) expected 17.75
	if got := res.SpanA[51]; math.Abs(got-17.75) > 1e-9 {
		t.Fatalf("SpanA[51] expected 17.75 got %f", got)
	}

	// 4. SenkouSpanB on index 77 (i=51 + 26) expected 26.5
	if got := res.SpanB[77]; math.Abs(got-26.5) > 1e-9 {
		t.Fatalf("SpanB[77] expected 26.5 got %f", got)
	}

	// 5. Chikou on index 26 should equal close[0] which is 1.0
	if got := res.Chikou[26]; math.Abs(got-1.0) > 1e-9 {
		t.Fatalf("Chikou[26] expected 1.0 got %f", got)
	}

	// 6. Verify early values are NaN
	if !math.IsNaN(res.Tenkan[0]) {
		t.Fatalf("Tenkan[0] expected NaN got %f", res.Tenkan[0])
	}
	if !math.IsNaN(res.Kijun[0]) {
		t.Fatalf("Kijun[0] expected NaN got %f", res.Kijun[0])
	}
	if !math.IsNaN(res.SpanA[0]) {
		t.Fatalf("SpanA[0] expected NaN got %f", res.SpanA[0])
	}
	if !math.IsNaN(res.SpanB[0]) {
		t.Fatalf("SpanB[0] expected NaN got %f", res.SpanB[0])
	}
	if !math.IsNaN(res.Chikou[0]) {
		t.Fatalf("Chikou[0] expected NaN got %f", res.Chikou[0])
	}
}
