package strategy

import (
	"testing"
	"time"
)

// parseTime parses an RFC3339Nano string into time.Time.
func parseTime(t *testing.T, value string) time.Time {
	parsed, err := time.Parse(time.RFC3339Nano, value)
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}
	return parsed
}

func TestValidatePartitions(t *testing.T) {
	// Helper to create a datum
	makeDatum := func(seed, family, decision, label string, labelStart, labelEnd string) SplitFirewallDatum {
		return SplitFirewallDatum{
			SeedID:            seed,
			ScenarioFamily:    family,
			DecisionTime:      parseTime(t, decision),
			LabelWindow:       SplitFirewallWindow{Start: parseTime(t, labelStart), End: parseTime(t, labelEnd)},
			LabelTime:         parseTime(t, label),
			SnapshotAvailable: parseTime(t, "2026-12-21T00:00:00Z"),
		}
	}

	// 1. Valid partitions
	partitionsValid := Partitions{
		"train": []SplitFirewallDatum{makeDatum("seed1", "famA", "2026-12-21T00:00:00Z", "2026-12-21T00:30:00Z", "2026-12-21T00:00:00Z", "2026-12-21T01:00:00Z")},
		"val":   []SplitFirewallDatum{makeDatum("seed2", "famB", "2026-12-21T00:00:00Z", "2026-12-21T01:30:00Z", "2026-12-21T01:00:00Z", "2026-12-21T02:00:00Z")},
		"eval":  []SplitFirewallDatum{makeDatum("seed3", "famC", "2026-12-21T00:00:00Z", "2026-12-21T02:30:00Z", "2026-12-21T02:00:00Z", "2026-12-21T03:00:00Z")},
	}

	if err := ValidatePartitions(partitionsValid); err != nil {
		t.Fatalf("expected valid partitions, got error: %v", err)
	}

	// 2. Overlapping windows (same window in train and val)
	partitionsOverlap := Partitions{
		"train": []SplitFirewallDatum{makeDatum("seed1", "famA", "2026-12-21T00:00:00Z", "2026-12-21T00:30:00Z", "2026-12-21T00:00:00Z", "2026-12-21T01:00:00Z")},
		"val":   []SplitFirewallDatum{makeDatum("seed2", "famB", "2026-12-21T00:00:00Z", "2026-12-21T00:45:00Z", "2026-12-21T00:00:00Z", "2026-12-21T01:00:00Z")},
	}

	if err := ValidatePartitions(partitionsOverlap); err == nil {
		t.Fatalf("expected overlap error, got nil")
	}

	// 3. Duplicate ScenarioFamily across partitions
	partitionsDupFam := Partitions{
		"train": []SplitFirewallDatum{makeDatum("seed1", "famA", "2026-12-21T00:00:00Z", "2026-12-21T00:30:00Z", "2026-12-21T00:00:00Z", "2026-12-21T01:00:00Z")},
		"val":   []SplitFirewallDatum{makeDatum("seed2", "famA", "2026-12-21T00:00:00Z", "2026-12-21T01:30:00Z", "2026-12-21T01:00:00Z", "2026-12-21T02:00:00Z")},
	}

	if err := ValidatePartitions(partitionsDupFam); err == nil {
		t.Fatalf("expected duplicate family error, got nil")
	}

	// 4. Duplicate SeedID across partitions
	partitionsDupSeed := Partitions{
		"train": []SplitFirewallDatum{makeDatum("seed1", "famA", "2026-12-21T00:00:00Z", "2026-12-21T00:30:00Z", "2026-12-21T00:00:00Z", "2026-12-21T01:00:00Z")},
		"eval":  []SplitFirewallDatum{makeDatum("seed1", "famB", "2026-12-21T00:00:00Z", "2026-12-21T02:30:00Z", "2026-12-21T02:00:00Z", "2026-12-21T03:00:00Z")},
	}

	if err := ValidatePartitions(partitionsDupSeed); err == nil {
		t.Fatalf("expected duplicate seed error, got nil")
	}

	// 5. LabelTime at end-1ns is valid for a half-open window.
	boundaryEndMinusNs := "2026-12-21T00:59:59.999999999Z"
	partitionsBoundary := Partitions{
		"train": []SplitFirewallDatum{makeDatum("seed4", "famD", "2026-12-21T00:00:00Z", boundaryEndMinusNs, "2026-12-21T00:00:00Z", "2026-12-21T01:00:00Z")},
	}

	if err := ValidatePartitions(partitionsBoundary); err != nil {
		t.Fatalf("expected boundary label time to be valid, got error: %v", err)
	}

	// 6. LabelTime equal to end should be invalid
	invalidEnd := "2026-12-21T01:00:00Z"
	partitionsLabelAtEnd := Partitions{
		"train": []SplitFirewallDatum{makeDatum("seed5", "famE", "2026-12-21T00:00:00Z", invalidEnd, "2026-12-21T00:00:00Z", "2026-12-21T01:00:00Z")},
	}

	if err := ValidatePartitions(partitionsLabelAtEnd); err == nil {
		t.Fatalf("expected label at end to be invalid, got nil")
	}

	// 7. LabelTime one nanosecond after the half-open end must be invalid.
	lateLabel := "2026-12-21T01:00:00.000000001Z"
	partitionsLateLabel := Partitions{
		"train": []SplitFirewallDatum{makeDatum("seed6", "famF", "2026-12-21T00:00:00Z", lateLabel, "2026-12-21T00:00:00Z", "2026-12-21T01:00:00Z")},
	}
	if err := ValidatePartitions(partitionsLateLabel); err == nil {
		t.Fatalf("expected late label by 1ns to be invalid, got nil")
	}
}
