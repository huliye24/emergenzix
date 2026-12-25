package historical

import (
	"math"
	"testing"
	"time"
)

func TestComputeExcursionsWindowCutoff(t *testing.T) {
    start := time.Date(2030, 1, 1, 0, 0, 0, 0, time.UTC)
    cutoff := start.Add(2 * time.Hour)
    bars := []Bar{
        {Time: start.Add(time.Hour), Open: 100, High: 105, Low: 99, Close: 102},
        {Time: cutoff, Open: 102, High: 108, Low: 101, Close: 107},
    }
    res, err := ComputeExcursions(100, Long, bars, ExcursionWindow{Start: start, Cutoff: cutoff})
    if err != nil {
        t.Fatalf("valid window rejected: %v", err)
    }
    if res.Favourable.Count != 2 {
        t.Fatalf("expected 2 bars, got %d", res.Favourable.Count)
    }
    if _, err := ComputeExcursions(100, Long, []Bar{{Time: start, Open: 100, High: 101, Low: 99, Close: 100}}, ExcursionWindow{Start: start, Cutoff: cutoff}); err == nil {
        t.Fatal("bar at window start was accepted (must be strictly after start)")
    }
    if _, err := ComputeExcursions(100, Long, []Bar{{Time: cutoff.Add(time.Second), Open: 100, High: 101, Low: 99, Close: 100}}, ExcursionWindow{Start: start, Cutoff: cutoff}); err == nil {
        t.Fatal("bar after cutoff was accepted")
    }
}

func TestComputeExcursionsLong(t *testing.T) {
	ref := 100.0
	dir := Long

	bars := []Bar{
		{Time: time.Date(2023,1,1,0,0,0,0,time.UTC), Open: 100, High: 120, Low: 90, Close: 110, Volume: 1000},
		{Time: time.Date(2023,1,2,0,0,0,0,time.UTC), Open: 110, High: 130, Low: 100, Close: 125, Volume: 1500},
	}
	res, err := ComputeExcursions(ref, dir, bars)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if res.Favourable.Value != 0.30 {
		t.Errorf("expected favourable 0.30 got %v", res.Favourable.Value)
	}
	if !res.Favourable.Time.Equal(bars[1].Time) {
		t.Errorf("expected favourable time %v got %v", bars[1].Time, res.Favourable.Time)
	}

	if res.Adverse.Value != 0.10 {
		t.Errorf("expected adverse 0.10 got %v", res.Adverse.Value)
	}
}

func TestComputeExcursionsShort(t *testing.T) {
	ref := 100.0
	dir := Short

	bars := []Bar{
		{Time: time.Date(2023,2,1,0,0,0,0,time.UTC), Open: 100, High: 120, Low: 80, Close: 110, Volume: 1000},
	}
	res, err := ComputeExcursions(ref, dir, bars)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if res.Favourable.Value != 0.20 {
		t.Errorf("expected favourable 0.20 got %v", res.Favourable.Value)
	}
	if res.Adverse.Value != 0.20 {
		t.Errorf("expected adverse 0.20 got %v", res.Adverse.Value)
	}
}

func TestComputeExcursionsInvalidOHLC(t *testing.T) {
	ref := 100.0
	dir := Long

	bars := []Bar{
		{Time: time.Now(), Open: 100, High: 90, Low: 110, Close: 105, Volume: 500},
	}
	_, err := ComputeExcursions(ref, dir, bars)
	if err == nil {
		t.Fatalf("expected error for invalid OHLC but got nil")
	}
}

func TestComputeExcursionsRejectsNonFiniteAndNonChronological(t *testing.T) {
	if _, err := ComputeExcursions(math.NaN(), Long, nil); err == nil {
		t.Fatal("NaN reference was accepted")
	}
	bar := Bar{Time: time.Now(), Open: 100, High: 110, Low: 90, Close: 100}
	if _, err := ComputeExcursions(100, Long, []Bar{{Time: time.Now(), Open: math.Inf(1), High: math.Inf(1), Low: 90, Close: 100}}); err == nil {
		t.Fatal("non-finite OHLC was accepted")
	}
	now := time.Now()
	if _, err := ComputeExcursions(100, Long, []Bar{
		{Time: now, Open: 100, High: 110, Low: 90, Close: 100},
		{Time: now.Add(-time.Minute), Open: 100, High: 110, Low: 90, Close: 100},
	}); err == nil {
		t.Fatal("non-chronological bars were accepted")
	}
	_ = bar
}

func TestComputeExcursionsZeroBars(t *testing.T) {
	ref := 100.0
	dir := Long

	bars := []Bar{}
	res, err := ComputeExcursions(ref, dir, bars)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !res.Partial {
		t.Errorf("expected Partial true for zero bars")
	}
}

func TestComputeExcursionsImmutability(t *testing.T) {
	ref := 100.0
	dir := Long

	bars := []Bar{
		{Time: time.Now(), Open: 100, High: 110, Low: 90, Close: 100, Volume: 0},
	}
	original := bars[0]
	_, _ = ComputeExcursions(ref, dir, bars)
	if bars[0] != original {
		t.Errorf("input bars mutated")
	}
}
