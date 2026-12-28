package historical

import (
	"testing"
	"time"
)

func TestME18SeasonalityMedian_Normal(t *testing.T) {
	// Define observations across three different hours.
	obs := []ME18Observation{
		{Timestamp: time.Date(2025, 1, 1, 0, 15, 0, 0, time.UTC), Spread: 10, Depth: 1000},
		{Timestamp: time.Date(2025, 1, 1, 0, 30, 0, 0, time.UTC), Spread: 20, Depth: 2000},
		{Timestamp: time.Date(2025, 1, 1, 1, 5, 0, 0, time.UTC), Spread: 30, Depth: 1500},
		{Timestamp: time.Date(2025, 1, 1, 1, 20, 0, 0, time.UTC), Spread: 40, Depth: 1800},
		{Timestamp: time.Date(2025, 1, 1, 1, 45, 0, 0, time.UTC), Spread: 50, Depth: 1700},
		{Timestamp: time.Date(2025, 1, 1, 2, 0, 0, 0, time.UTC), Spread: 60, Depth: 1200},
	}

	start := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	end := time.Date(2025, 1, 2, 0, 0, 0, 0, time.UTC)

	medians, err := ME18SeasonalityMedian(obs, start, end)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := map[int]float64{0: 15, 1: 40, 2: 60}
	if len(medians) != len(expected) {
		t.Fatalf("expected %d hours, got %d", len(expected), len(medians))
	}
	for h, exp := range expected {
		if medians[h] != exp {
			t.Errorf("hour %d: expected median %v, got %v", h, exp, medians[h])
		}
	}
}

func TestME18RelativeDeviation(t *testing.T) {
	// Using the medians from the previous test.
	medians := map[int]float64{0: 15, 1: 40, 2: 60}
	div := ME18relativeDeviation(medians)
	// Overall median of [15,40,60] is 40.
	expected := map[int]float64{0: -62.5, 1: 0, 2: 50}
	if len(div) != len(expected) {
		t.Fatalf("expected %d hours, got %d", len(expected), len(div))
	}
	for h, exp := range expected {
		if div[h] != exp {
			t.Errorf("hour %d: expected deviation %v, got %v", h, exp, div[h])
		}
	}
}

func TestME18Seasonality_ErrorCases(t *testing.T) {
	start := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	end := time.Date(2025, 1, 2, 0, 0, 0, 0, time.UTC)

	// Nil slice.
	if _, err := ME18SeasonalityMedian(nil, start, end); err != ME18ErrNilObservations {
		t.Fatalf("expected ErrNilObservations, got %v", err)
	}

	// No data within window.
	obsOutside := []ME18Observation{{Timestamp: time.Date(2025, 2, 1, 0, 0, 0, 0, time.UTC), Spread: 10, Depth: 100}}
	if _, err := ME18SeasonalityMedian(obsOutside, start, end); err != ME18ErrNoDataInWindow {
		t.Fatalf("expected ErrNoDataInWindow, got %v", err)
	}
}

func TestME18Seasonality_RelativeDeviationZeroOverall(t *testing.T) {
	// All hourly medians are zero, overall median is zero.
	medians := map[int]float64{0: 0, 1: 0, 2: 0}
	div := ME18relativeDeviation(medians)
	for h, val := range div {
		if val != 0 {
			t.Errorf("hour %d: expected deviation 0, got %v", h, val)
		}
	}
}

func TestME18Seasonality(t *testing.T) {
	obs := []ME18Observation{
		{Timestamp: time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC), Spread: 10, Depth: 100},
		{Timestamp: time.Date(2025, 1, 1, 1, 0, 0, 0, time.UTC), Spread: 20, Depth: 200},
	}
	start := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	end := time.Date(2025, 1, 2, 0, 0, 0, 0, time.UTC)

	medians, rel, err := ME18Seasonality(obs, start, end)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(medians) != 2 || len(rel) != 2 {
		t.Fatalf("unexpected map sizes: medians %d, rel %d", len(medians), len(rel))
	}

	// Basic sanity check of values.
	if medians[0] != 10 || medians[1] != 20 {
		t.Errorf("medians incorrect: %+v", medians)
	}
}
