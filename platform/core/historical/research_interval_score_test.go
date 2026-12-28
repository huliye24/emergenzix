package historical

import (
	"math"
	"testing"
)

func TestT900x152IntervalScoreBasic(t *testing.T) {
	lowers := []float64{1, 2, 3}
	uppers := []float64{3, 4, 5}
	realized := []float64{2, 3, 6}
	alpha := 0.5

	cov, width, score, count, err := T900x152IntervalScore(lowers, uppers, realized, alpha)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if count != 3 {
		t.Fatalf("expected count 3 got %d", count)
	}
	if math.Abs(cov-2.0/3.0) > 1e-9 {
		t.Errorf("coverage expected 0.666..., got %v", cov)
	}
	if math.Abs(width-2.0) > 1e-9 {
		t.Errorf("avg width expected 2, got %v", width)
	}
	if math.Abs(score-10.0/3.0) > 1e-9 {
		t.Errorf("mean score expected 10/3, got %v", score)
	}
}

func TestT900x152IntervalScoreZeroWidth(t *testing.T) {
	lowers := []float64{1, 2}
	uppers := []float64{1, 2}
	realized := []float64{1.5, 2.5}
	alpha := 0.1

	cov, width, score, count, err := T900x152IntervalScore(lowers, uppers, realized, alpha)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if count != 2 {
		t.Fatalf("expected count 2 got %d", count)
	}
	if math.Abs(cov-0.0) > 1e-9 {
		t.Errorf("coverage expected 0, got %v", cov)
	}
	if math.Abs(width-0.0) > 1e-9 {
		t.Errorf("avg width expected 0, got %v", width)
	}
	expectedScore := 10.0 // each penalty 10
	if math.Abs(score-expectedScore) > 1e-9 {
		t.Errorf("mean score expected %v, got %v", expectedScore, score)
	}
}

func TestT900x152IntervalScoreMixedSigns(t *testing.T) {
	lowers := []float64{-1, 0}
	uppers := []float64{1, 2}
	realized := []float64{0.5, -0.5}
	alpha := 0.2

	cov, width, score, count, err := T900x152IntervalScore(lowers, uppers, realized, alpha)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if count != 2 {
		t.Fatalf("expected count 2 got %d", count)
	}
	if math.Abs(cov-0.5) > 1e-9 {
		t.Errorf("coverage expected 0.5, got %v", cov)
	}
	if math.Abs(width-2.0) > 1e-9 {
		t.Errorf("avg width expected 2, got %v", width)
	}
	// scores: row1 width 2; row2 width2 + penalty 5 =7
	expectedMean := (2.0 + 7.0) / 2.0
	if math.Abs(score-expectedMean) > 1e-9 {
		t.Errorf("mean score expected %v, got %v", expectedMean, score)
	}
}

func TestT900x152IntervalScoreInvalidAlpha(t *testing.T) {
	lowers := []float64{0}
	uppers := []float64{1}
	realized := []float64{0.5}
	_, _, _, _, err := T900x152IntervalScore(lowers, uppers, realized, 0.0)
	if err == nil {
		t.Fatalf("expected error for alpha 0")
	}
}

func TestT900x152IntervalScoreMismatchedLengths(t *testing.T) {
	lowers := []float64{0, 1}
	uppers := []float64{1}
	realized := []float64{0.5, 1.5}
	_, _, _, _, err := T900x152IntervalScore(lowers, uppers, realized, 0.5)
	if err == nil {
		t.Fatalf("expected error for mismatched lengths")
	}
}

func TestT900x152IntervalScoreOverflow(t *testing.T) {
	lowers := []float64{1}
	uppers := []float64{1e308}
	realized := []float64{math.Inf(1)} // creates overflow
	_, _, _, _, err := T900x152IntervalScore(lowers, uppers, realized, 0.5)
	if err == nil {
		t.Fatalf("expected overflow error")
	}
}

func TestT900x152IntervalScoreNoMutation(t *testing.T) {
	lowers := []float64{1, 2}
	uppers := []float64{3, 4}
	realized := []float64{2, 5}
	alpha := 0.5
	lowCopy := append([]float64{}, lowers...)
	upCopy := append([]float64{}, uppers...)
	realCopy := append([]float64{}, realized...)

	_, _, _, _, err := T900x152IntervalScore(lowers, uppers, realized, alpha)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !T900x152equal(lowers, lowCopy) || !T900x152equal(uppers, upCopy) || !T900x152equal(realized, realCopy) {
		t.Fatalf("input slices were mutated")
	}
}

func T900x152equal(a, b []float64) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if math.Abs(a[i]-b[i]) > 1e-9 {
			return false
		}
	}
	return true
}

func TestT900x152StrictArithmetic(t *testing.T) {
	if _, _, _, _, e := T900x152IntervalScore([]float64{0}, []float64{1}, []float64{.5}, math.NaN()); e == nil {
		t.Fatal("NaN alpha accepted")
	}
	if _, _, _, _, e := T900x152IntervalScore([]float64{0, 0}, []float64{math.MaxFloat64, math.MaxFloat64}, []float64{0, 0}, .5); e == nil {
		t.Fatal("accumulator overflow accepted")
	}
}

func TestT900x152ExactFiniteAndBounds(t *testing.T) {
	// 2/alpha alone is not representable, but the actual rational penalty is 2.
	_, w, s, n, e := T900x152IntervalScore([]float64{0}, []float64{0}, []float64{math.SmallestNonzeroFloat64}, math.SmallestNonzeroFloat64)
	if e != nil || w != 0 || s != 2 || n != 1 {
		t.Fatal(w, s, n, e)
	}
	if _, _, _, _, e = T900x152IntervalScore([]float64{-math.MaxFloat64}, []float64{math.MaxFloat64}, []float64{0}, .5); e == nil {
		t.Fatal("width overflow")
	}
	cv, w, s, n, e := T900x152IntervalScore([]float64{0, 0}, []float64{1, 1}, []float64{0, 1}, .5)
	if e != nil || cv != 1 || w != 1 || s != 1 || n != 2 {
		t.Fatal(cv, w, s, n, e)
	}
	if _, _, _, _, e = T900x152IntervalScore(make([]float64, T900x152MaxSamples+1), make([]float64, T900x152MaxSamples+1), make([]float64, T900x152MaxSamples+1), .5); e == nil {
		t.Fatal("size cap")
	}
}
