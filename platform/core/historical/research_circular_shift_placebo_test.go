package historical

import (
	"math"
	"reflect"
	"testing"
)

func TestComputePlaceboSimple(t *testing.T) {
	x := []float64{1, 2, 3, 4}
	y := []float64{4, 1, 2, 3}
	shifts := []int{1}
	res, err := ComputePlacebo(x, y, shifts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(res.Shifts) != 1 || res.Shifts[0] != 1 {
		t.Errorf("unexpected shifts: %v", res.Shifts)
	}
	if math.Abs(res.Observed-(-0.2)) > 1e-9 {
		t.Errorf("observed correlation expected -0.2 got %v", res.Observed)
	}
	if math.Abs(res.Placebo[0]-1) > 1e-9 {
		t.Errorf("placebo correlation expected 1 got %v", res.Placebo[0])
	}
	if res.Min != 1 || res.Max != 1 {
		t.Errorf("min max expected 1 got %v %v", res.Min, res.Max)
	}
	if res.Fraction != 1 {
		t.Errorf("fraction expected 1 got %v", res.Fraction)
	}
}

func TestComputePlaceboConstant(t *testing.T) {
	x := []float64{3, 3, 3, 3}
	y := []float64{1, 2, 3, 4}
	shifts := []int{1, 2}
	res, err := ComputePlacebo(x, y, shifts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !math.IsNaN(res.Observed) {
		t.Errorf("expected observed NaN got %v", res.Observed)
	}
	for _, c := range res.Placebo {
		if !math.IsNaN(c) {
			t.Errorf("expected placebo correlation NaN got %v", c)
		}
	}
	if !math.IsNaN(res.Fraction) || !math.IsNaN(res.Min) || !math.IsNaN(res.Max) || res.ObservedDefined || res.RangeDefined || res.FractionDefined || res.DefinedPlacebos != 0 || res.FractionDenominator != 0 {
		t.Errorf("expected undefined fraction got %v", res.Fraction)
	}
}

func TestComputePlaceboWorkLimit(t *testing.T) {
	n := 5000
	x := make([]float64, n)
	y := make([]float64, n)
	shifts := make([]int, n-1)
	for i := range shifts {
		shifts[i] = i + 1
	}
	if _, err := ComputePlacebo(x, y, shifts); err == nil {
		t.Fatal("excessive placebo work was accepted")
	}
}

func TestComputePlaceboInvalidShifts(t *testing.T) {
	x := []float64{1, 2, 3}
	y := []float64{1, 2, 3}
	_, err := ComputePlacebo(x, y, []int{1, 1})
	if err == nil {
		t.Fatalf("expected error for duplicate shifts")
	}
	_, err = ComputePlacebo(x, y, []int{0})
	if err == nil {
		t.Fatalf("expected error for out of bounds shift")
	}
}

func TestComputePlaceboWrapIndices(t *testing.T) {
	x := []float64{1, 2, 3}
	y := []float64{2, 3, 1}
	shifts := []int{2}
	res, err := ComputePlacebo(x, y, shifts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(res.Placebo) != 1 {
		t.Fatalf("expected 1 placebo correlation")
	}
	if math.Abs(res.Placebo[0]-1) > 1e-9 {
		t.Errorf("expected placebo correlation 1 got %v", res.Placebo[0])
	}
}

func TestComputePlaceboNoMutation(t *testing.T) {
	x := []float64{1, 2, 3, 4}
	y := []float64{4, 1, 2, 3}
	shifts := []int{1}
	xCopy := append([]float64(nil), x...)
	yCopy := append([]float64(nil), y...)
	_, err := ComputePlacebo(x, y, shifts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	for i := range x {
		if x[i] != xCopy[i] {
			t.Errorf("x mutated at index %d: %v vs %v", i, x[i], xCopy[i])
		}
	}
	for i := range y {
		if y[i] != yCopy[i] {
			t.Errorf("y mutated at index %d: %v vs %v", i, y[i], yCopy[i])
		}
	}
}

func TestComputePlaceboInfiniteValues(t *testing.T) {
	if _, err := ComputePlacebo([]float64{math.Inf(1), 1, 2}, []float64{1, 2, 3}, []int{1}); err == nil {
		t.Fatal("infinite input was accepted")
	}
	if _, err := ComputePlacebo([]float64{math.NaN(), 1, 2}, []float64{1, 2, 3}, []int{1}); err == nil {
		t.Fatal("NaN input was accepted")
	}
}

func TestPlaceboReviewerUndefinedAndExtreme(t *testing.T) {
	r, e := ComputePlacebo([]float64{3, 3, 3}, []float64{1, 2, 3}, []int{1, 2})
	if e != nil || !math.IsNaN(r.Fraction) || !math.IsNaN(r.Min) || !math.IsNaN(r.Max) {
		t.Errorf("undefined constant reported as measured: %+v %v", r, e)
	}
	x := []float64{math.MaxFloat64, -math.MaxFloat64, 1}
	r, e = ComputePlacebo(x, x, []int{1, 2})
	if e != nil || r.Observed != 1 || math.IsNaN(r.Placebo[0]) || math.IsNaN(r.Placebo[1]) {
		t.Errorf("finite extreme correlation not defined: %+v %v", r, e)
	}
}

func TestPlaceboExactCountsAndReference(t *testing.T) {
	for k := 0; k < 128; k++ {
		x := []float64{float64(k%11 - 5), 2, -3, 4, 1}
		y := []float64{2, 4, float64(k%7 - 3), -1, 5}
		shifts := []int{4, 1, 3, 2}
		old := append([]int(nil), shifts...)
		r, e := ComputePlacebo(x, y, shifts)
		if e != nil || !r.ObservedDefined || r.ObservedSamples != 5 || r.ExpectedPlacebos != 4 || r.DefinedPlacebos != 4 || r.FractionDenominator != 4 || !reflect.DeepEqual(old, shifts) || !reflect.DeepEqual(r.Shifts, []int{1, 2, 3, 4}) {
			t.Fatal(r, e)
		}
		// Independent covariance reference for small exact integer inputs.
		n := float64(len(x))
		var sx, sy, xx, yy float64
		for i := range x {
			sx += x[i]
			sy += y[i]
			xx += x[i] * x[i]
			yy += y[i] * y[i]
		}
		den := math.Sqrt((n*xx - sx*sx) * (n*yy - sy*sy))
		covariance := func(s int) float64 {
			var dot float64
			for i := range x {
				dot += x[i] * y[(i+s)%len(y)]
			}
			return n*dot - sx*sy
		}
		obs := covariance(0)
		count := 0
		if math.Abs(r.Observed-obs/den) > 1e-14 {
			t.Fatal(r)
		}
		for i, s := range r.Shifts {
			c := covariance(s)
			if math.Abs(c) >= math.Abs(obs) {
				count++
			}
			if math.Abs(r.Placebo[i]-c/den) > 1e-14 || r.PlaceboSamples[i] != 5 || !r.PlaceboDefined[i] {
				t.Fatal(r)
			}
		}
		if r.FractionNumerator != count || r.Fraction != float64(count)/4 || !r.RangeDefined || !r.FractionDefined {
			t.Fatal(r)
		}
	}
	if _, e := ComputePlacebo([]float64{1, 2, 3}, []float64{1, 2, 3}, nil); e == nil {
		t.Fatal("no preregistered shift")
	}
	x := []float64{math.SmallestNonzeroFloat64, 2 * math.SmallestNonzeroFloat64, 3 * math.SmallestNonzeroFloat64}
	r, e := ComputePlacebo(x, x, []int{1})
	if e != nil || r.Observed != 1 || r.Placebo[0] != -.5 || r.Fraction != 0 {
		t.Fatal(r, e)
	}
}
