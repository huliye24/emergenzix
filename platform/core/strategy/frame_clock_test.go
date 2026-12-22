package strategy

import (
	"testing"
	"time"
)

func TestAlignToParentBar(t *testing.T) {
	// Prepare a base time at UTC 2026-12-22 00:00:00
	base := time.Date(2026, 12, 22, 0, 0, 0, 0, time.UTC)

	tests := []struct {
		frame string
		in    time.Time
		want  time.Time
	}{
		// 5m frames: 3 samples
		{"5m", base.Add(0 * time.Minute), base.Add(5 * time.Minute)},
		{"5m", base.Add(7 * time.Minute), base.Add(10 * time.Minute)},
		{"5m", base.Add(12 * time.Minute), base.Add(15 * time.Minute)},
		// 15m frames: 16 samples spanning 0 to 3h45
		{"15m", base.Add(0 * time.Minute), base.Add(15 * time.Minute)},
		{"15m", base.Add(26 * time.Minute), base.Add(30 * time.Minute)},
		{"15m", base.Add(45 * time.Minute), base.Add(60 * time.Minute)},
		{"15m", base.Add(75 * time.Minute), base.Add(90 * time.Minute)},
		{"15m", base.Add(110 * time.Minute), base.Add(120 * time.Minute)},
		{"15m", base.Add(135 * time.Minute), base.Add(150 * time.Minute)},
		{"15m", base.Add(160 * time.Minute), base.Add(165 * time.Minute)},
		{"15m", base.Add(180 * time.Minute), base.Add(195 * time.Minute)},
		{"15m", base.Add(210 * time.Minute), base.Add(225 * time.Minute)},
		{"15m", base.Add(225 * time.Minute), base.Add(240 * time.Minute)},
		{"15m", base.Add(255 * time.Minute), base.Add(270 * time.Minute)},
		{"15m", base.Add(270 * time.Minute), base.Add(285 * time.Minute)},
		{"15m", base.Add(300 * time.Minute), base.Add(315 * time.Minute)},
		// 4h frames: 6 samples
		{"4h", base.Add(0 * time.Hour), base.Add(4 * time.Hour)},
		{"4h", base.Add(5 * time.Hour), base.Add(8 * time.Hour)},
		{"4h", base.Add(9 * time.Hour), base.Add(12 * time.Hour)},
		{"4h", base.Add(13 * time.Hour), base.Add(16 * time.Hour)},
		{"4h", base.Add(17 * time.Hour), base.Add(20 * time.Hour)},
		{"4h", base.Add(21 * time.Hour), base.Add(24 * time.Hour)},
	}

	for _, tc := range tests {
		got, err := AlignToParentBar(tc.frame, tc.in)
		if err != nil {
			t.Fatalf("frame %s: unexpected error: %v", tc.frame, err)
		}
		if !got.Equal(tc.want) {
			t.Fatalf("frame %s: input %v got %v want %v", tc.frame, tc.in, got, tc.want)
		}
	}
}
