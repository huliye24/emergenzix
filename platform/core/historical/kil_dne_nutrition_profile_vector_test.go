package historical

import (
	"testing"
	"time"
)

func TestKILDNEDN01ValidProfile(t *testing.T) {
	data := map[string]interface{}{
		"provenance":      "sourceA",
		"extentTimestamp": time.Now().Format(time.RFC3339),
		"coverage":        0.85,
		"denominator":     100,
		"rightsCost":      5.5,
		"rareEventCount":  2,
	}
	profile, err := KILDNEDN01NewKILProfile(data)
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	if profile.Status != KILDNEDN01StatusValid {
		t.Fatalf("expected status %v, got %v", KILDNEDN01StatusValid, profile.Status)
	}
}

func TestKILDNEDN01MissingProvenance(t *testing.T) {
	data := map[string]interface{}{
		"extentTimestamp": time.Now().Format(time.RFC3339),
		"coverage":        0.5,
		"denominator":     50,
	}
	_, err := KILDNEDN01NewKILProfile(data)
	if err == nil {
		t.Fatalf("expected error for missing provenance")
	}
}

func TestKILDNEDN01OldTimestamp(t *testing.T) {
	past := time.Now().AddDate(-2, 0, 0)
	data := map[string]interface{}{
		"provenance":      "sourceX",
		"extentTimestamp": past.Format(time.RFC3339),
		"coverage":        0.5,
		"denominator":     50,
	}
	_, err := KILDNEDN01NewKILProfile(data)
	if err == nil {
		t.Fatalf("expected error for stale timestamp")
	}
}

func TestKILDNEDN01CoverageOutOfBounds(t *testing.T) {
	data := map[string]interface{}{
		"provenance":      "sourceB",
		"extentTimestamp": time.Now().Format(time.RFC3339),
		"coverage":        1.2,
		"denominator":     50,
	}
	_, err := KILDNEDN01NewKILProfile(data)
	if err == nil {
		t.Fatalf("expected error for coverage >1")
	}
}

func TestKILDNEDN01NegativeRareEventCount(t *testing.T) {
	data := map[string]interface{}{
		"provenance":      "sourceC",
		"extentTimestamp": time.Now().Format(time.RFC3339),
		"coverage":        0.5,
		"denominator":     50,
		"rareEventCount":  -1,
	}
	_, err := KILDNEDN01NewKILProfile(data)
	if err == nil {
		t.Fatalf("expected error for negative rareEventCount")
	}
}
