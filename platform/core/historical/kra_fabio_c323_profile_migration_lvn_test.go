package historical

import (
	"math"
	"testing"
	"time"
)

func krafabioc323FloatEqual(a, b, tolerance float64) bool {
	return math.Abs(a-b) <= tolerance
}

func TestKRAFABIOC323OverlapRate(t *testing.T) {
	profile1 := KRAFABIOC323Profile{{Price: 10, Volume: 100}, {Price: 12, Volume: 80}, {Price: 14, Volume: 120}}
	profile2 := KRAFABIOC323Profile{{Price: 10, Volume: 90}, {Price: 12, Volume: 100}, {Price: 14, Volume: 110}}
	report, err := KRAFABIOC323ProfileMigrationLVN(profile1, profile2, 1.0, "", time.Time{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := 280.0 / 300.0
	if !krafabioc323FloatEqual(report.OverlapRate, expected, 1e-9) {
		t.Errorf("expected overlap %v, got %v", expected, report.OverlapRate)
	}
	if len(report.LVNIntervals) != 0 {
		t.Errorf("expected no LVN, got %v", report.LVNIntervals)
	}
}

func TestKRAFABIOC323LVNDetection(t *testing.T) {
	profile1 := KRAFABIOC323Profile{{Price: 10, Volume: 100}, {Price: 12, Volume: 80}, {Price: 14, Volume: 120}}
	profile2 := KRAFABIOC323Profile{{Price: 10, Volume: 5}, {Price: 12, Volume: 5}, {Price: 14, Volume: 80}}
	report, err := KRAFABIOC323ProfileMigrationLVN(profile1, profile2, 1.0, "", time.Time{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !krafabioc323FloatEqual(report.OverlapRate, (5+5+80)/300.0, 1e-9) {
		t.Errorf("unexpected overlap rate %v", report.OverlapRate)
	}
	if len(report.LVNIntervals) != 1 {
		t.Fatalf("expected 1 LVN interval, got %d", len(report.LVNIntervals))
	}
	interval := report.LVNIntervals[0]
	if !krafabioc323FloatEqual(interval.Start, 10, 1e-9) || !krafabioc323FloatEqual(interval.End, 14, 1e-9) {
		t.Errorf("unexpected LVN interval %+v", interval)
	}
}

func TestKRAFABIOC323Errors(t *testing.T) {
	_, err := KRAFABIOC323ProfileMigrationLVN(KRAFABIOC323Profile{}, KRAFABIOC323Profile{}, 1.0, "", time.Time{})
	if err == nil {
		t.Error("expected error for empty profiles")
	}
	_, err = KRAFABIOC323ProfileMigrationLVN(KRAFABIOC323Profile{{Price: 10, Volume: 5}}, KRAFABIOC323Profile{}, 1.0, "", time.Time{})
	if err == nil {
		t.Error("expected error for empty second profile")
	}
	_, err = KRAFABIOC323ProfileMigrationLVN(KRAFABIOC323Profile{{Price: 10, Volume: 5}}, KRAFABIOC323Profile{{Price: 10, Volume: 5}}, 0, "", time.Time{})
	if err == nil {
		t.Error("expected error for non‑positive tickUnit")
	}
}
