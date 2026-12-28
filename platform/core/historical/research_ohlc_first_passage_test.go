package historical

import (
	"testing"
	"time"
)

func TestT900x189FirstPassage(t *testing.T) {
	bars := func(o, h, l, c, v float64, ts time.Time) Bar {
		return Bar{Time: ts, Open: o, High: h, Low: l, Close: c, Volume: v}
	}

	now := time.Now()
	tc := []struct {
		name     string
		bars     []Bar
		lower    float64
		upper    float64
		cutoff   time.Time
		expected T900x189HitSide
		idx      int
		nockErr  bool
	}{
		{"no hit", []Bar{bars(10, 12, 9, 11, 100, now.Add(1*time.Hour))}, 8, 13, now.Add(2 * time.Hour), T900x189HitNone, -1, false},
		{"lower first via low", []Bar{bars(10, 12, 7, 11, 100, now.Add(1*time.Hour))}, 8, 20, now.Add(2 * time.Hour), T900x189HitLower, 0, false},
		{"upper first via high", []Bar{bars(10, 21, 12, 11, 100, now.Add(1*time.Hour))}, 8, 20, now.Add(2 * time.Hour), T900x189HitUpper, 0, false},
		{"exact equality high", []Bar{bars(10, 20, 12, 11, 100, now.Add(1*time.Hour))}, 8, 20, now.Add(2 * time.Hour), T900x189HitUpper, 0, false},
		{"exact equality low", []Bar{bars(10, 12, 8, 11, 100, now.Add(1*time.Hour))}, 8, 20, now.Add(2 * time.Hour), T900x189HitLower, 0, false},
		{"ambiguous same bar", []Bar{bars(10, 25, 5, 11, 100, now.Add(1*time.Hour))}, 8, 20, now.Add(2 * time.Hour), T900x189HitAmbiguous, 0, false},
		{"open outside lower", []Bar{bars(7, 12, 9, 11, 100, now.Add(1*time.Hour))}, 8, 20, now.Add(2 * time.Hour), T900x189HitLower, 0, false},
		{"open outside upper", []Bar{bars(21, 22, 20, 11, 100, now.Add(1*time.Hour))}, 8, 20, now.Add(2 * time.Hour), T900x189HitUpper, 0, false},
		{"earlier hit then later ambiguous", []Bar{
			bars(10, 21, 12, 11, 100, now.Add(1*time.Hour)),
			bars(10, 25, 5, 11, 100, now.Add(2*time.Hour))}, 8, 20, now.Add(3 * time.Hour), T900x189HitUpper, 0, false},
		{"future excluded", []Bar{bars(10, 12, 9, 11, 100, now.Add(4*time.Hour))}, 8, 20, now.Add(2 * time.Hour), T900x189HitNone, -1, false},
		{"invalid OHLC", []Bar{bars(10, 5, 9, 11, 100, now.Add(1*time.Hour))}, 8, 20, now.Add(2 * time.Hour), T900x189HitNone, -1, true},
		{"inverted barriers", []Bar{bars(10, 12, 9, 11, 100, now.Add(1*time.Hour))}, 20, 8, now.Add(2 * time.Hour), T900x189HitNone, -1, true},
	}

	for _, tc := range tc {
		t.Run(tc.name, func(t *testing.T) {
			res, err := T900x189FirstPassage(tc.bars, tc.lower, tc.upper, tc.cutoff)
			if tc.nockErr {
				if err == nil {
					t.Fatalf("expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if res.Index != tc.idx {
				t.Fatalf("expected index %d, got %d", tc.idx, res.Index)
			}
			if res.Side != tc.expected {
				t.Fatalf("expected side %v, got %v", tc.expected, res.Side)
			}
		})
	}
}

func TestT900x189NoMutation(t *testing.T) {
	bars := []Bar{
		{Time: time.Now(), Open: 10, High: 12, Low: 9, Close: 11, Volume: 100},
	}
	copyBars := make([]Bar, len(bars))
	copy(copyBars, bars)
	if _, err := T900x189FirstPassage(bars, 8, 13, time.Now().Add(2*time.Hour)); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	for i := range bars {
		if bars[i] != copyBars[i] {
			t.Fatalf("bar mutated at index %d", i)
		}
	}
}
