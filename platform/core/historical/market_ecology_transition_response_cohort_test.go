package historical

import (
	"math"
	"testing"
)

func TestME29NewTransitionResponseCohort_Valid(t *testing.T) {
	prices := []float64{100.0, 101.5, 102.2}
	c, err := ME29NewTransitionResponseCohort(prices)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if got, want := len(c.Prices), len(prices); got != want {
		t.Fatalf("expected %d prices, got %d", want, got)
	}
}

func TestME29NewTransitionResponseCohort_Empty(t *testing.T) {
	_, err := ME29NewTransitionResponseCohort([]float64{})
	if err == nil {
		t.Fatalf("expected error for empty slice")
	}
}

func TestME29NewTransitionResponseCohort_Invalid(t *testing.T) {
	prices := []float64{100.0, math.NaN(), 102.2}
	_, err := ME29NewTransitionResponseCohort(prices)
	if err == nil {
		t.Fatalf("expected error for NaN price")
	}
}

func TestME29Mean(t *testing.T) {
	prices := []float64{100.0, 102.0, 104.0}
	c, _ := ME29NewTransitionResponseCohort(prices)
	if got, want := c.Mean(), 102.0; got != want {
		t.Fatalf("expected mean %f, got %f", want, got)
	}
}
