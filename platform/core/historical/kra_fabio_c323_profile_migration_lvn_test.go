package historical

import (
	"math"
	"testing"
	"time"
)

func floatEqual(a, b, tolerance float64) bool {
	return math.Abs(a-b) <= tolerance
}

func TestOverlapRate(t *testing.T) {
	profile1 := Profile{{Price: 10, Volume: 100}, {Price: 12, Volume: 80}, {Price: 14, Volume: 120}}
	profile2 := Profile{{Price: 10, Volume: 90}, {Price: 12, Volume: 100}, {Price: 14, Volume: 110}}
	report, err := KRAFABIOC323ProfileMigrationLVN(profile1, profile2, 1.0, "", time.Time{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := 280.0 / 300.0
	if !floatEqual(report.OverlapRate, expected, 1e-9) {
		t.Errorf("expected overlap %v, got %v", expected, report.OverlapRate)
	}
	if len(report.LVNIntervals) != 0 {
		t.Errorf("expected no LVN, got %v", report.LVNIntervals)
	}
}

func TestLVNDetection(t *testing.T) {
	profile1 := Profile{{Price: 10, Volume: 100}, {Price: 12, Volume: 80}, {Price: 14, Volume: 120}}
	profile2 := Profile{{Price: 10, Volume: 5}, {Price: 12, Volume: 5}, {Price: 14, Volume: 80}}
	report, err := KRAFABIOC323ProfileMigrationLVN(profile1, profile2, 1.0, "", time.Time{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !floatEqual(report.OverlapRate, (5+5+80)/300.0, 1e-9) {
		t.Errorf("unexpected overlap rate %v", report.OverlapRate)
	}
	if len(report.LVNIntervals) != 1 {
		t.Fatalf("expected 1 LVN interval, got %d", len(report.LVNIntervals))
	}
	interval := report.LVNIntervals[0]
	if !floatEqual(interval.Start, 10, 1e-9) || !floatEqual(interval.End, 14, 1e-9) {
		t.Errorf("unexpected LVN interval %+v", interval)
	}
}

func TestErrors(t *testing.T) {
	_, err := KRAFABIOC323ProfileMigrationLVN(Profile{}, Profile{}, 1.0, "", time.Time{})
	if err == nil {
		t.Error("expected error for empty profiles")
	}
	_, err = KRAFABIOC323ProfileMigrationLVN(Profile{{Price: 10, Volume: 5}}, Profile{}, 1.0, "", time.Time{})
	if err == nil {
		t.Error("expected error for empty second profile")
	}
	_, err = KRAFABIOC323ProfileMigrationLVN(Profile{{Price: 10, Volume: 5}}, Profile{{Price: 10, Volume: 5}}, 0, "", time.Time{})
	if err == nil {
		t.Error("expected error for non‑positive tickUnit")
	}
}
