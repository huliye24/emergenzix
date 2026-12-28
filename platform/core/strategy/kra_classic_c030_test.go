package strategy

import (
	"testing"

	"github.com/huliye24/emergenzix/platform/core/domain"
)

func TestT900x343DonchianBreakout(t *testing.T) {
	period := 3
	bars := []domain.Bar{
		{Close: 100, High: 102, Low: 98, Volume: 10},
		{Close: 105, High: 106, Low: 104, Volume: 15},
		{Close: 103, High: 104, Low: 102, Volume: 12},
		{Close: 110, High: 110, Low: 109, Volume: 20}, // breakout up
	}
	breakout, dir := T900x343DonchianBreakout(bars, period)
	if !breakout {
		t.Fatalf("expected breakout but got none")
	}
	if dir != "up" {
		t.Fatalf("expected up breakout got %s", dir)
	}
	if !T900x343VolumeAboveHistoricalAverage(bars, period) {
		t.Fatalf("expected volume above average but was not true")
	}
}

func TestT900x343NoBreakout(t *testing.T) {
	period := 3
	bars := []domain.Bar{
		{Close: 100, High: 102, Low: 98, Volume: 10},
		{Close: 105, High: 106, Low: 104, Volume: 15},
		{Close: 103, High: 104, Low: 102, Volume: 12},
		{Close: 101, High: 101, Low: 100, Volume: 8}, // within channel
	}
	breakout, dir := T900x343DonchianBreakout(bars, period)
	if breakout {
		t.Fatalf("expected no breakout but got one, dir %s", dir)
	}
	if dir != "" {
		t.Fatalf("expected empty direction but got %s", dir)
	}
	if T900x343VolumeAboveHistoricalAverage(bars, period) {
		t.Fatalf("expected volume not above average for non‑breakout")
	}
}

func TestT900x343BreakoutConfirmed(t *testing.T) {
	period := 3
	bars := []domain.Bar{
		{Close: 100, High: 102, Low: 98, Volume: 10},
		{Close: 105, High: 106, Low: 104, Volume: 15},
		{Close: 103, High: 104, Low: 102, Volume: 12},
		{Close: 110, High: 110, Low: 109, Volume: 20}, // breakout up
	}
	if !T900x343BreakoutConfirmed(bars, period) {
		t.Fatalf("breakout should be confirmed with volume")
	}
	// modify last volume to be below average
	bars[3].Volume = 9
	if T900x343BreakoutConfirmed(bars, period) {
		t.Fatalf("breakout should not be confirmed when volume below average")
	}
}

func TestT900x343InsufficientData(t *testing.T) {
	period := 3
	bars := []domain.Bar{{Close: 100, High: 102, Low: 98, Volume: 10}}
	if breakout, _ := T900x343DonchianBreakout(bars, period); breakout {
		t.Fatalf("expected no breakout with insufficient data")
	}
	if T900x343VolumeAboveHistoricalAverage(bars, period) {
		t.Fatalf("expected volume check to be false with insufficient data")
	}
	if T900x343BreakoutConfirmed(bars, period) {
		t.Fatalf("expected breakout confirmed to be false with insufficient data")
	}
}
