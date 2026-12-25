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
