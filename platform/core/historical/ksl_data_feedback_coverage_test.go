package historical

import (
	"math"
	"sort"
	"testing"
	"time"
)

func TestKSLDataFeedbackCoverageExactAndMissing(t *testing.T) {
	start := time.Date(2030, 1, 1, 0, 0, 0, 0, time.UTC)
	end := start.Add(5 * time.Hour)
	asOf := start.Add(3*time.Hour + 30*time.Minute)
	in := KSLDataFeedbackCoverageInput{
		Start: start, End: end, Step: time.Hour, AsOf: asOf,
		Observed: []KSLFeedBarObservation{
			{Slot: start.Add(1 * time.Hour), ObservedAt: start.Add(1*time.Hour + 5*time.Minute)},
			{Slot: start, ObservedAt: start},
			{Slot: start.Add(1 * time.Hour), ObservedAt: start.Add(1*time.Hour + 6*time.Minute)},
			{Slot: start.Add(4 * time.Hour), ObservedAt: start.Add(4 * time.Hour)},
			{Slot: start.Add(30 * time.Minute), ObservedAt: start.Add(30 * time.Minute)},
			{Slot: start.Add(-time.Hour), ObservedAt: start.Add(-time.Hour)},
			{Slot: start.Add(2 * time.Hour), ObservedAt: start.Add(2*time.Hour + time.Minute)},
		},
		FeedErrors: []KSLFeedError{
			{StartedAt: start.Add(90 * time.Minute), EndedAt: start.Add(150 * time.Minute), Reconnected: true},
			{StartedAt: start.Add(5 * time.Hour), EndedAt: start.Add(6 * time.Hour)},
		},
		DecisionWindows: []KSLDataFeedbackWindow{
			{ID: "d1", Start: start.Add(2 * time.Hour), End: start.Add(3 * time.Hour)},
		},
	}
	report, err := AuditKSLDataFeedbackCoverage(in)
	if err != nil {
		t.Fatal(err)
	}
	if report.ExpectedMature != 4 || report.ObservedUnique != 3 || report.Missing != 1 {
		t.Fatalf("unexpected census: %+v", report)
	}
	if report.Duplicate != 1 || report.OffGrid != 1 || report.OutOfWindow != 1 || report.Future != 1 {
		t.Fatalf("unexpected classifications: %+v", report)
	}
	if report.Late != 2 || !report.LateKnown || !report.OutOfOrder {
		t.Fatalf("unexpected latency classification: %+v", report)
	}
	if report.MissingRanges != nil && len(report.MissingRanges) != 1 {
		t.Fatalf("missing range not compressed: %+v", report.MissingRanges)
	}
	// Slot 3 is missing; slot 4 is future and must not be reported missing.
	if report.MissingRanges[0].Start != start.Add(3*time.Hour) {
		t.Fatalf("unexpected missing start: %v", report.MissingRanges[0].Start)
	}
	if report.MissingRanges[0].Count != 1 {
		t.Fatalf("unexpected missing count: %d", report.MissingRanges[0].Count)
	}
	if report.CoverageKnown != true || math.Abs(report.Coverage-0.75) > 1e-12 {
		t.Fatalf("unexpected coverage: %+v", report)
	}
	if report.FeedErrorCount != 2 || report.ReconnectCount != 1 || report.FeedErrorDowntimeMs != 120*60*1000 {
		t.Fatalf("feed errors conflated with coverage: %+v", report)
	}
	if len(report.AffectedDecisionWindows) != 1 || report.AffectedDecisionWindows[0] != "d1" || report.UnassociatedFeedErrors != 1 {
		t.Fatalf("unexpected feed error association: %+v", report)
	}
	if report.ObservedFingerprint == "" {
		t.Fatal("missing fingerprint")
	}
	if report.Missing == report.FeedErrorCount {
		t.Fatal("feed error count must not be treated as missing bar count")
	}
}

func TestKSLDataFeedbackCoverageZeroDenominatorAndInvalidInputs(t *testing.T) {
	start := time.Date(2030, 1, 1, 0, 0, 0, 0, time.UTC)
	report, err := AuditKSLDataFeedbackCoverage(KSLDataFeedbackCoverageInput{
		Start: start, End: start.Add(time.Hour), Step: time.Hour, AsOf: start.Add(-time.Minute),
	})
	if err != nil {
		t.Fatal(err)
	}
	if report.ExpectedMature != 0 || report.CoverageKnown || report.Missing != 0 || report.Coverage != 0 {
		t.Fatalf("zero denominator must be UNKNOWN: %+v", report)
	}
	for _, in := range []KSLDataFeedbackCoverageInput{
		{Start: start, End: start, Step: time.Hour, AsOf: start},
		{Start: start, End: start.Add(time.Hour), Step: 0, AsOf: start},
		{Start: start, End: start.Add(time.Hour), Step: time.Hour, AsOf: start,
			FeedErrors: []KSLFeedError{{StartedAt: start.Add(time.Hour), EndedAt: start}}},
	} {
		if _, err := AuditKSLDataFeedbackCoverage(in); err == nil {
			t.Fatalf("invalid input accepted: %+v", in)
		}
	}
}

func TestKSLDataFeedbackCoverageOutOfOrderAndImmutability(t *testing.T) {
	start := time.Date(2030, 1, 1, 0, 0, 0, 0, time.UTC)
	observed := []KSLFeedBarObservation{
		{Slot: start.Add(time.Hour), ObservedAt: start.Add(2 * time.Hour)},
		{Slot: start, ObservedAt: start},
	}
	before := append([]KSLFeedBarObservation(nil), observed...)
	report, err := AuditKSLDataFeedbackCoverage(KSLDataFeedbackCoverageInput{
		Start: start, End: start.Add(2 * time.Hour), Step: time.Hour, AsOf: start.Add(2 * time.Hour), Observed: observed,
	})
	if err != nil {
		t.Fatal(err)
	}
	if !report.OutOfOrder || !report.OrderKnown {
		t.Fatalf("out-of-order observation timestamps were not reported: %+v", report)
	}
	for i := range before {
		if before[i] != observed[i] {
			t.Fatalf("input mutated at %d", i)
		}
	}
	// Missing ranges are deterministic under shuffled input.
	shuffled := []KSLFeedBarObservation{{Slot: start, ObservedAt: start}}
	report2, err := AuditKSLDataFeedbackCoverage(KSLDataFeedbackCoverageInput{
		Start: start, End: start.Add(2 * time.Hour), Step: time.Hour, AsOf: start.Add(2 * time.Hour), Observed: shuffled,
	})
	if err != nil {
		t.Fatal(err)
	}
	ids := make([]time.Time, 0, len(report2.MissingRanges))
	for _, r := range report2.MissingRanges {
		ids = append(ids, r.Start)
	}
	if !sort.SliceIsSorted(ids, func(i, j int) bool { return ids[i].Before(ids[j]) }) {
		t.Fatal("missing ranges are not ascending")
	}
}

func TestKSLDataFeedbackCoverageObservedAfterAsOfExcluded(t *testing.T) {
	start := time.Date(2030, 1, 1, 0, 0, 0, 0, time.UTC)
	end := start.Add(3 * time.Hour)
	asOf := start.Add(2 * time.Hour)
	in := KSLDataFeedbackCoverageInput{
		Start: start, End: end, Step: time.Hour, AsOf: asOf,
		Observed: []KSLFeedBarObservation{
			// Slot is old and valid, but the observation arrived after as-of.
			{Slot: start, ObservedAt: asOf.Add(time.Second)},
			// Boundary: observation at exactly as-of is admissible; late after slot.
			{Slot: start.Add(time.Hour), ObservedAt: asOf},
			{Slot: start.Add(time.Hour), ObservedAt: asOf},
			{Slot: start.Add(2 * time.Hour), ObservedAt: asOf},
			{Slot: start.Add(-time.Hour), ObservedAt: asOf},
			{Slot: start.Add(90 * time.Minute), ObservedAt: asOf},
		},
	}
	rep, err := AuditKSLDataFeedbackCoverage(in)
	if err != nil {
		t.Fatal(err)
	}
	if rep.ExpectedMature != 3 || rep.ObservedUnique != 2 || rep.Missing != 1 {
		t.Fatalf("coverage census wrong: %+v", rep)
	}
	if rep.Future != 1 || rep.Duplicate != 1 || rep.OutOfWindow != 1 || rep.OffGrid != 1 || rep.Late != 1 {
		t.Fatalf("boundary/duplicate/late classification wrong: %+v", rep)
	}
	if rep.CoverageKnown != true || math.Abs(rep.Coverage-2.0/3.0) > 1e-12 {
		t.Fatalf("observed-after-as-of leaked into coverage: %+v", rep)
	}
}

func TestCoverageFull(t *testing.T) {
	base := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	step := int64(60_000) // 1 minute
	end := base.Add(5 * time.Minute)
	asOf := end.Add(-1 * time.Minute) // mature all 5 slots
	observed := []time.Time{base, base.Add(1 * time.Minute), base.Add(2 * time.Minute), base.Add(3 * time.Minute), base.Add(4 * time.Minute)}

	cov, err := ClosedSlotCoverage(base, end, asOf, step, observed)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cov.ExpectedSlots != 5 || cov.ObservedUnique != 5 {
		t.Fatalf("expected 5 slots and 5 uniques, got %d %d", cov.ExpectedSlots, cov.ObservedUnique)
	}
	if len(cov.MissingRanges) != 0 || cov.DuplicateCount != 0 || cov.OffGridCount != 0 || cov.FutureCount != 0 {
		t.Fatalf("coverage includes missing/diff: %+v", cov)
	}
	if cov.CoveragePct != 100 {
		t.Fatalf("coverage pct should be 100, got %v", cov.CoveragePct)
	}
}

func TestCoverageSkips(t *testing.T) {
	base := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	step := int64(60_000)
	end := base.Add(5 * time.Minute)
	asOf := end.Add(-1 * time.Minute)
	observed := []time.Time{base, base.Add(2 * time.Minute), base.Add(4 * time.Minute), base.Add(2 * time.Minute)} // duplicate

	cov, err := ClosedSlotCoverage(base, end, asOf, step, observed)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cov.ExpectedSlots != 5 || cov.ObservedUnique != 3 {
		t.Fatalf("expected 5 slots and 3 uniques, got %d %d", cov.ExpectedSlots, cov.ObservedUnique)
	}
	if cov.DuplicateCount != 1 {
		t.Fatalf("expected 1 duplicate, got %d", cov.DuplicateCount)
	}
	// missing ranges: indices 1 and 3
	if len(cov.MissingRanges) != 2 || cov.MissingRanges[0].Count != 1 || cov.MissingRanges[1].Count != 1 {
		t.Fatalf("missing ranges incorrect: %+v", cov.MissingRanges)
	}
}

func TestCoverageOffGridFuture(t *testing.T) {
	base := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	step := int64(60_000)
	end := base.Add(5 * time.Minute)
	asOf := base.Add(2 * time.Minute) // mature only first 3 slots
	// observed: correct slots 0 and 1, misaligned half minute, future slot at 4 min
	observed := []time.Time{base, base.Add(1 * time.Minute), base.Add(30 * time.Second), base.Add(4 * time.Minute)}

	cov, err := ClosedSlotCoverage(base, end, asOf, step, observed)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cov.ExpectedSlots != 3 {
		t.Fatalf("expected 3 mature slots, got %d", cov.ExpectedSlots)
	}
	if cov.ObservedUnique != 2 {
		t.Fatalf("expected 2 unique, got %d", cov.ObservedUnique)
	}
	if cov.OffGridCount != 1 || cov.FutureCount != 1 {
		t.Fatalf("expected offgrid=1 future=1, got %d %d", cov.OffGridCount, cov.FutureCount)
	}
}

func TestCoverageInvalidGrid(t *testing.T) {
	base := time.Now().UTC()
	step := int64(60_000)
	_, err := ClosedSlotCoverage(base, base, base, step, nil)
	if err == nil {
		t.Fatalf("expected error for empty grid")
	}
	_, err = ClosedSlotCoverage(base, base.Add(-time.Minute), base, step, nil)
	if err == nil {
		t.Fatalf("expected error for start>=end")
	}
	_, err = ClosedSlotCoverage(base, base.Add(time.Minute), base, 0, nil)
	if err == nil {
		t.Fatalf("expected error for zero step")
	}
}

func TestCoverageOverflow(t *testing.T) {
	base := time.Now().UTC()
	step := int64(1)
	// create interval slightly larger than 1e6 slots
	end := base.Add(time.Duration(maxGridSlots+10) * time.Millisecond)
	_, err := ClosedSlotCoverage(base, end, base.Add(time.Duration(maxGridSlots+5)*time.Millisecond), step, nil)
	if err == nil {
		t.Fatalf("expected overflow error")
	}
}

func TestCoveragePartialFinalSlotBoundary(t *testing.T) {
	base := time.UnixMilli(1_000_000_000).UTC()
	end := base.Add(2500 * time.Millisecond) // 0, 1000, 2000 are the half-open grid slots
	asOf := end.Add(-time.Millisecond)
	cov, err := ClosedSlotCoverage(base, end, asOf, 1000, []time.Time{base, base.Add(time.Second)})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cov.ExpectedSlots != 3 || cov.ObservedUnique != 2 || !cov.CoverageKnown {
		t.Fatalf("partial final slot boundary lost: %+v", cov)
	}
	if len(cov.MissingRanges) != 1 || !cov.MissingRanges[0].Start.Equal(base.Add(2*time.Second)) || cov.MissingRanges[0].Count != 1 {
		t.Fatalf("partial final slot missing range wrong: %+v", cov.MissingRanges)
	}
}

func TestCoverageZeroMatureStillClassifiesObservations(t *testing.T) {
	base := time.UnixMilli(1_000_000_000).UTC()
	cov, err := ClosedSlotCoverage(base, base.Add(2*time.Second), base.Add(-time.Second), 1000,
		[]time.Time{base, base.Add(3 * time.Second)})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cov.CoverageKnown || cov.ExpectedSlots != 0 {
		t.Fatalf("zero mature denominator must be UNKNOWN: %+v", cov)
	}
	if cov.ExpectedSlots != 0 || cov.FutureCount != 2 {
		t.Fatalf("zero mature denominator dropped future observations: %+v", cov)
	}
}
