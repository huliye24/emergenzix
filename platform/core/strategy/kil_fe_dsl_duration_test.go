package strategy

import (
	"testing"
	"time"
)

func TestParseDuration(t *testing.T) {
	tests := []struct {
		token   string
		wantMs  int64
		wantErr bool
	}{
		{"4h", 4 * 3600 * 1000, false},
		{"60s", 60 * 1000, false},
		{"1000ms", 1000, false},
		{"2d", 2 * 24 * 3600 * 1000, false},
		{"0h", 0, true},
		{"", 0, true},
		{"5x", 0, true},
		{"9223372036854775807s", 0, true}, // overflow
	}

	for _, tc := range tests {
		d, err := ParseDuration(tc.token)
		if tc.wantErr {
			if err == nil {
				t.Errorf("ParseDuration(%s) expected error, got %v", tc.token, d)
			}
			continue
		}
		if err != nil {
			t.Errorf("ParseDuration(%s) unexpected error: %v", tc.token, err)
			continue
		}
		if got := d.Milliseconds(); got != tc.wantMs {
			t.Errorf("ParseDuration(%s) ms= %d, want %d", tc.token, got, tc.wantMs)
		}
	}
}

func TestBarCountFromLookback(t *testing.T) {
	grid4h := 4 * time.Hour
	grid1h := 1 * time.Hour

	d4h, _ := ParseDuration("8h")
	bar, err := BarCountFromLookback(grid4h, d4h)
	if err != nil || bar != 2 {
		t.Errorf("bar count 8h grid 4h: got %d err %v, want 2", bar, err)
	}

	d10h, _ := ParseDuration("10h")
	bar, err = BarCountFromLookback(grid4h, d10h)
	if err != nil || bar != 2 {
		t.Errorf("bar count 10h grid 4h: got %d err %v, want 2", bar, err)
	}

	d12h, _ := ParseDuration("12h")
	bar, err = BarCountFromLookback(grid4h, d12h)
	if err != nil || bar != 3 {
		t.Errorf("bar count 12h grid 4h: got %d err %v, want 3", bar, err)
	}

	d3h, _ := ParseDuration("3h")
	bar, err = BarCountFromLookback(grid1h, d3h)
	if err != nil || bar != 3 {
		t.Errorf("bar count 3h grid 1h: got %d err %v, want 3", bar, err)
	}

	// Zero grid should error
	_, err = BarCountFromLookback(0, d3h)
	if err == nil {
		t.Error("expected error for zero grid period")
	}
}
