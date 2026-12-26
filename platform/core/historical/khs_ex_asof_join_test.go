package historical

import (
	"math"
	"strings"
	"testing"
	"time"
)

func newBar(ti int) Bar {
	return Bar{Time: baseTime.Add(time.Hour * time.Duration(ti)), Open: 1, High: 2, Low: 0.5, Close: 1.5, Volume: 100}
}

var baseTime = time.Date(2026, 12, 26, 0, 0, 0, 0, time.UTC)

func TestAsOfJoin_DailyBars(t *testing.T) {
	bars := []Bar{newBar(0), newBar(1), newBar(2), newBar(3), newBar(4), newBar(5)}
	cutoff := baseTime.Add(4 * time.Hour)
	maxAge := 6 * time.Hour

	b, err := AsOfJoin(bars, cutoff, maxAge)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !b.Time.Equal(baseTime.Add(4 * time.Hour)) {
		t.Fatalf("expected time 4h, got %v", b.Time)
	}
}

func TestAsOfJoin_NoEligible(t *testing.T) {
	bars := []Bar{newBar(0), newBar(1)}
	cutoff := baseTime.Add(1 * time.Hour)
	maxAge := 2 * time.Hour

	_, err := AsOfJoin(bars, cutoff, maxAge)
	if err == nil || !strings.Contains(err.Error(), "no eligible bar") {
		t.Fatalf("expected no eligible bar error, got %v", err)
	}
}

func TestAsOfJoin_EqualCutoff(t *testing.T) {
	bars := []Bar{newBar(0), newBar(1)}
	cutoff := baseTime.Add(1 * time.Hour)
	maxAge := 3 * time.Hour

	b, err := AsOfJoin(bars, cutoff, maxAge)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !b.Time.Equal(baseTime.Add(1 * time.Hour)) {
		t.Fatalf("expected time 1h, got %v", b.Time)
	}
}

func TestAsOfJoin_Stale(t *testing.T) {
	bars := []Bar{newBar(0)}
	cutoff := baseTime.Add(4 * time.Hour)
	maxAge := 3 * time.Hour

	_, err := AsOfJoin(bars, cutoff, maxAge)
	if err == nil || !strings.Contains(err.Error(), "bar age exceeds maxAge") {
		t.Fatalf("expected bar age exceeds maxAge, got %v", err)
	}
}

func TestAsOfJoin_Duplicate(t *testing.T) {
	bars := []Bar{newBar(0), newBar(0)}
	cutoff := baseTime.Add(1 * time.Hour)
	maxAge := 2 * time.Hour

	_, err := AsOfJoin(bars, cutoff, maxAge)
	if err == nil || !strings.Contains(err.Error(), "duplicate timestamp") {
		t.Fatalf("expected duplicate timestamp error, got %v", err)
	}
}

func TestAsOfJoin_Nonfinite(t *testing.T) {
	bars := []Bar{newBar(0), Bar{Time: baseTime.Add(time.Hour), Open: math.NaN(), High: 2, Low: 1, Close: 1.5, Volume: 100}}
	cutoff := baseTime.Add(2 * time.Hour)
	maxAge := 3 * time.Hour

	_, err := AsOfJoin(bars, cutoff, maxAge)
	if err == nil || !strings.Contains(err.Error(), "nonfinite bar value") {
		t.Fatalf("expected nonfinite bar value error, got %v", err)
	}
}
