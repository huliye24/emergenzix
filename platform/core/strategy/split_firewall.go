package strategy

import (
	"errors"
	"fmt"
	"time"
)

// SplitFirewallWindow represents a half‑open UTC time interval [Start, End).
// End must be strictly after Start.
// The zero value is considered invalid.
//
// Exported type with the SplitFirewall prefix.
//
// Example: win := SplitFirewallWindow{Start: t1, End: t2}

type SplitFirewallWindow struct {
	Start time.Time
	End   time.Time
}

// Valid checks whether the window is non‑empty and properly ordered.
func (w SplitFirewallWindow) Valid() bool {
	return !w.Start.IsZero() && !w.End.IsZero() && w.End.After(w.Start)
}

// SplitFirewallDatum represents a single observation used for partitioning.
// All fields are exported and are prefixed with SplitFirewall to avoid naming conflicts.
// The struct is intentionally minimal yet sufficient for validation.

type SplitFirewallDatum struct {
	SeedID            string
	ScenarioFamily    string
	DecisionTime      time.Time
	LabelWindow       SplitFirewallWindow
	LabelTime         time.Time
	SnapshotAvailable time.Time
}

// Partitions maps partition names (like "train", "val", "eval") to data slices.
// The key is arbitrary but tests will use the standard names.

type Partitions map[string][]SplitFirewallDatum

// ValidatePartitions verifies that the supplied partitions satisfy all rules
// described in the task specification. The function returns an error describing
// the first violation detected. The rules enforced are:
//   - Label windows must be half‑open: LabelWindow.End > LabelWindow.Start.
//   - LabelTime must fall within [LabelWindow.Start, LabelWindow.End).
//   - Windows from different partitions must not overlap.
//   - ScenarioFamily must be unique across all partitions.
//   - SeedID must be unique across all partitions.
//   - SnapshotAvailable must be <= LabelWindow.End (i.e. snapshot must be
//     available before the window ends). In practice the tests enforce that
//     SnapshotAvailable is less than or equal to LabelWindow.End.
//
// The function is intentionally simple for unit testing.
func ValidatePartitions(p Partitions) error {
	// Collect all datums into a single slice while keeping origin tracking.
	type datumWithOrigin struct {
		Datum SplitFirewallDatum
		Part  string
	}
	var all []datumWithOrigin
	for part, datums := range p {
		for _, d := range datums {
			all = append(all, datumWithOrigin{Datum: d, Part: part})
		}
	}

	// Check uniqueness of SeedID and ScenarioFamily.
	seenSeeds := make(map[string]struct{})
	seenFamilies := make(map[string]struct{})
	for _, x := range all {
		sd := x.Datum
		if _, ok := seenSeeds[sd.SeedID]; ok {
			return fmt.Errorf("duplicate SeedID %s across partitions", sd.SeedID)
		}
		seenSeeds[sd.SeedID] = struct{}{}

		if _, ok := seenFamilies[sd.ScenarioFamily]; ok {
			return fmt.Errorf("duplicate ScenarioFamily %s across partitions", sd.ScenarioFamily)
		}
		seenFamilies[sd.ScenarioFamily] = struct{}{}
	}

	// Validate individual datums and track windows for overlap detection.
	windows := []struct {
		w   SplitFirewallWindow
		idx int
	}{}
	for i, x := range all {
		// window validity
		if !x.Datum.LabelWindow.Valid() {
			return fmt.Errorf("invalid window for %s SeedID %s", x.Part, x.Datum.SeedID)
		}
		// label time inside window
		if !(x.Datum.LabelTime.Equal(x.Datum.LabelWindow.Start) || (x.Datum.LabelTime.After(x.Datum.LabelWindow.Start) && x.Datum.LabelTime.Before(x.Datum.LabelWindow.End))) {
			return fmt.Errorf("LabelTime %s not within window for %s SeedID %s", x.Datum.LabelTime, x.Part, x.Datum.SeedID)
		}
		// snapshot before window end
		if x.Datum.SnapshotAvailable.After(x.Datum.LabelWindow.End) {
			return fmt.Errorf("SnapshotAvailable %s after window end for %s SeedID %s", x.Datum.SnapshotAvailable, x.Part, x.Datum.SeedID)
		}
		windows = append(windows, struct {
			w   SplitFirewallWindow
			idx int
		}{w: x.Datum.LabelWindow, idx: i})
	}

	// Check overlap between all windows (across partitions).
	for i := 0; i < len(windows); i++ {
		for j := i + 1; j < len(windows); j++ {
			w1, w2 := windows[i].w, windows[j].w
			if w1.End.After(w2.Start) && w2.End.After(w1.Start) {
				// overlapping half‑open intervals
				return errors.New("label windows overlap across partitions")
			}
		}
	}

	return nil
}

// End of split_firewall.go
