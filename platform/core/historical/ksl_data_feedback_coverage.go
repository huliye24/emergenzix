package historical

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"math"
	"sort"
	"strings"
	"time"
)

const MaxKSLDataFeedbackSlots = 1_000_000

// KSLDataFeedbackWindow is a caller-declared decision window. Times are UTC.
type KSLDataFeedbackWindow struct {
	ID    string
	Start time.Time
	End   time.Time
}

// KSLFeedBarObservation is one supplied closed-bar observation. ObservedAt is
// optional; when zero, the late/out-of-order latency classification is UNKNOWN.
type KSLFeedBarObservation struct {
	Slot       time.Time
	ObservedAt time.Time
}

// KSLFeedError is a caller-supplied feed failure interval. It is counted as an
// error interval, never converted into a number of missing bars.
type KSLFeedError struct {
	StartedAt   time.Time
	EndedAt     time.Time
	Reconnected bool
}

// KSLSlotRange is an ascending, half-open [Start, EndExclusive) missing range.
type KSLSlotRange struct {
	Start        time.Time
	EndExclusive time.Time
	Count        int
}

// KSLDataFeedbackCoverageInput is a frozen offline audit input.
type KSLDataFeedbackCoverageInput struct {
	Start           time.Time
	End             time.Time
	Step            time.Duration
	AsOf            time.Time
	Observed        []KSLFeedBarObservation
	FeedErrors      []KSLFeedError
	DecisionWindows []KSLDataFeedbackWindow
}

// KSLDataFeedbackCoverageReport is a public-safe descriptive result. It does
// not fetch data, infer missing bars, or change strategy behavior.
type KSLDataFeedbackCoverageReport struct {
	ExpectedMature          int
	ObservedUnique          int
	Missing                 int
	Duplicate               int
	OffGrid                 int
	OutOfWindow             int
	Future                  int
	Late                    int
	LateKnown               bool
	OutOfOrder              bool
	OrderKnown              bool
	MissingRanges           []KSLSlotRange
	CoverageKnown           bool
	Coverage                float64
	ObservedFingerprint     string
	FeedErrorCount          int
	ReconnectCount          int
	FeedErrorDowntimeMs     int64
	AffectedDecisionWindows []string
	UnassociatedFeedErrors  int
	ErrorAssociationKnown   bool
}

// AuditKSLDataFeedbackCoverage performs a deterministic, read-only coverage
// and feed-error audit over an explicit UTC grid. It never reads a clock,
// filesystem, network, account or raw worker text.
func AuditKSLDataFeedbackCoverage(in KSLDataFeedbackCoverageInput) (*KSLDataFeedbackCoverageReport, error) {
	if in.Start.IsZero() || in.End.IsZero() || in.AsOf.IsZero() {
		return nil, errors.New("start, end and as_of are required")
	}
	if !in.Start.Before(in.End) {
		return nil, errors.New("start must be before end")
	}
	if in.Step <= 0 {
		return nil, errors.New("step must be positive")
	}
	if in.End.Sub(in.Start) > time.Duration(MaxKSLDataFeedbackSlots)*in.Step {
		// This check can overflow for extreme durations; the incremental loop
		// below is the authoritative bounded guard.
	}
	expected := make([]time.Time, 0, 64)
	// Generate expected mature slots <= as_of without unbounded allocation.
	for slot := in.Start; slot.Before(in.End); slot = slot.Add(in.Step) {
		if slot.After(in.AsOf) {
			break
		}
		if len(expected) >= MaxKSLDataFeedbackSlots {
			return nil, errors.New("grid exceeds bounded slot maximum")
		}
		expected = append(expected, slot)
		if !slot.Add(in.Step).After(slot) {
			return nil, errors.New("grid step overflow")
		}
	}
	lookup := make(map[int64]int, len(expected))
	for i, slot := range expected {
		lookup[slot.UnixNano()] = i
	}
	if len(expected) == 0 {
		// Keep the zero-denominator path explicit and UNKNOWN.
	}

	report := &KSLDataFeedbackCoverageReport{
		ExpectedMature: len(expected),
		LateKnown:      true,
		OrderKnown:     true,
		CoverageKnown:  len(expected) > 0,
	}
	seen := make(map[int64]struct{}, len(expected))
	orderKnown := true
	lateKnown := true
	if len(in.Observed) > 0 {
		orderKnown = true
	}
	var previousObservedAt time.Time
	for i, obs := range in.Observed {
		if obs.Slot.IsZero() {
			return nil, errors.New("observed slot timestamp is required")
		}
		if !obs.ObservedAt.IsZero() && obs.ObservedAt.After(in.AsOf) {
			// An observation received after the audit cutoff cannot certify
			// coverage at that cutoff, even when its slot timestamp is old.
			report.Future++
			continue
		}
		if !obs.ObservedAt.IsZero() {
			if i > 0 && !previousObservedAt.IsZero() && obs.ObservedAt.Before(previousObservedAt) {
				report.OutOfOrder = true
			}
			previousObservedAt = obs.ObservedAt
		}
		if obs.Slot.After(in.AsOf) {
			report.Future++
			if !obs.ObservedAt.IsZero() && obs.ObservedAt.After(obs.Slot) {
				report.Late++
			}
			continue
		}
		if obs.Slot.Before(in.Start) || !obs.Slot.Before(in.End) {
			report.OutOfWindow++
			continue
		}
		d := obs.Slot.Sub(in.Start)
		if d < 0 || d%in.Step != 0 {
			report.OffGrid++
			continue
		}
		if _, ok := lookup[obs.Slot.UnixNano()]; !ok {
			report.Future++
			continue
		}
		if _, dup := seen[obs.Slot.UnixNano()]; dup {
			report.Duplicate++
			continue
		}
		seen[obs.Slot.UnixNano()] = struct{}{}
		report.ObservedUnique++
		if obs.ObservedAt.IsZero() {
			lateKnown = false
		} else if obs.ObservedAt.After(obs.Slot) {
			report.Late++
		}
	}
	if anyObservedAtZero(in.Observed) {
		orderKnown = false
	}
	report.LateKnown = lateKnown
	report.OrderKnown = orderKnown
	report.Missing = len(expected) - report.ObservedUnique
	if report.CoverageKnown {
		report.Coverage = float64(report.ObservedUnique) / float64(len(expected))
	}
	// Compress missing slots into ascending half-open ranges.
	missingStart := -1
	for i := 0; i < len(expected); i++ {
		_, present := seen[expected[i].UnixNano()]
		if !present && missingStart < 0 {
			missingStart = i
		}
		if present && missingStart >= 0 {
			report.MissingRanges = append(report.MissingRanges, KSLSlotRange{
				Start: expected[missingStart], EndExclusive: expected[i], Count: i - missingStart,
			})
			missingStart = -1
		}
	}
	if missingStart >= 0 {
		report.MissingRanges = append(report.MissingRanges, KSLSlotRange{
			Start: expected[missingStart], EndExclusive: expected[len(expected)-1].Add(in.Step),
			Count: len(expected) - missingStart,
		})
	}

	// Feed errors are independent of candle coverage and are never converted
	// into missing-bar counts.
	windows := make(map[string]KSLDataFeedbackWindow, len(in.DecisionWindows))
	for _, w := range in.DecisionWindows {
		if w.ID == "" || strings.TrimSpace(w.ID) != w.ID {
			return nil, errors.New("decision window ID must be non-empty canonical")
		}
		if !w.Start.Before(w.End) {
			return nil, errors.New("decision window start must be before end")
		}
		if _, exists := windows[w.ID]; exists {
			return nil, errors.New("duplicate decision window ID")
		}
		windows[w.ID] = w
	}
	affected := make(map[string]struct{})
	report.FeedErrorCount = len(in.FeedErrors)
	report.ErrorAssociationKnown = len(in.FeedErrors) == 0 || len(windows) > 0
	var downtime int64
	for _, e := range in.FeedErrors {
		if e.StartedAt.IsZero() || e.EndedAt.IsZero() || e.EndedAt.Before(e.StartedAt) {
			return nil, errors.New("invalid feed error interval")
		}
		if e.Reconnected {
			report.ReconnectCount++
		}
		d := e.EndedAt.Sub(e.StartedAt)
		if d < 0 || d > time.Duration(math.MaxInt64-downtime) {
			return nil, errors.New("feed error downtime overflow")
		}
		downtime += int64(d)
		matched := false
		for id, w := range windows {
			if e.StartedAt.Before(w.End) && e.EndedAt.After(w.Start) {
				affected[id] = struct{}{}
				matched = true
			}
		}
		if !matched {
			report.UnassociatedFeedErrors++
		}
	}
	report.FeedErrorDowntimeMs = downtime / int64(time.Millisecond)
	for id := range affected {
		report.AffectedDecisionWindows = append(report.AffectedDecisionWindows, id)
	}
	sort.Strings(report.AffectedDecisionWindows)
	report.ObservedFingerprint = kslCoverageFingerprint(in)
	return report, nil
}

func anyObservedAtZero(obs []KSLFeedBarObservation) bool {
	for _, o := range obs {
		if o.ObservedAt.IsZero() {
			return true
		}
	}
	return false
}

func kslCoverageFingerprint(in KSLDataFeedbackCoverageInput) string {
	var lines []string
	lines = append(lines, fmt.Sprintf("grid:%d:%d:%d:%d", in.Start.UTC().UnixNano(), in.End.UTC().UnixNano(), in.Step.Nanoseconds(), in.AsOf.UTC().UnixNano()))
	obs := append([]KSLFeedBarObservation(nil), in.Observed...)
	sort.Slice(obs, func(i, j int) bool {
		if !obs[i].Slot.Equal(obs[j].Slot) {
			return obs[i].Slot.Before(obs[j].Slot)
		}
		return obs[i].ObservedAt.Before(obs[j].ObservedAt)
	})
	for _, o := range obs {
		lines = append(lines, fmt.Sprintf("obs:%d:%d", o.Slot.UTC().UnixNano(), o.ObservedAt.UTC().UnixNano()))
	}
	errs := append([]KSLFeedError(nil), in.FeedErrors...)
	sort.Slice(errs, func(i, j int) bool {
		if !errs[i].StartedAt.Equal(errs[j].StartedAt) {
			return errs[i].StartedAt.Before(errs[j].StartedAt)
		}
		return errs[i].EndedAt.Before(errs[j].EndedAt)
	})
	for _, e := range errs {
		lines = append(lines, fmt.Sprintf("err:%d:%d:%t", e.StartedAt.UTC().UnixNano(), e.EndedAt.UTC().UnixNano(), e.Reconnected))
	}
	h := sha256.Sum256([]byte(strings.Join(lines, "\n")))
	return hex.EncodeToString(h[:])
}

// maxGridSlots caps the number of expected slots to prevent unbounded allocation.
const maxGridSlots int64 = 1_000_000

// MissingRange represents a contiguous range of missing expected slots.
// Start is the first missing slot time, Count is the number of contiguous slots.
type MissingRange struct {
	Start time.Time
	Count int
}

// DataFeedbackCoverage holds statistics about observed closed鈥憇lot timestamps
// relative to an expected UTC grid. All fields are read鈥憃nly.
type DataFeedbackCoverage struct {
	ExpectedSlots  int
	ObservedUnique int
	MissingRanges  []MissingRange
	DuplicateCount int
	OffGridCount   int
	FutureCount    int
	CoverageKnown  bool
	CoveragePct    float64
}

// ClosedSlotCoverage calculates a coverage census for the supplied grid and
// observations. It is named distinctly because package historical already has
// a Coverage data-contract type in hist_data_capability.go.
func ClosedSlotCoverage(start, end, asOf time.Time, stepMs int64, observed []time.Time) (*DataFeedbackCoverage, error) {
	if stepMs <= 0 {
		return nil, errors.New("step must be > 0 ms")
	}
	if !start.Before(end) {
		return nil, errors.New("start must be before end")
	}
	s := start.UnixMilli()
	e := end.UnixMilli()
	a := asOf.UnixMilli()

	// Count slots start+n*step with start+n*step < end. The final slot can
	// start before end even when (end-start) is not an exact multiple of step.
	span := e - s
	if span <= 0 {
		return nil, errors.New("grid has no slots")
	}
	if span > math.MaxInt64-(stepMs-1) {
		return nil, errors.New("grid size overflow")
	}
	totalSlots := (span + stepMs - 1) / stepMs
	if totalSlots > maxGridSlots {
		return nil, errors.New("grid size exceeds limit")
	}

	// compute mature slots up to asOf
	matureSlots := int(0)
	if a >= s {
		maxMatureIndex := (a - s) / stepMs
		if maxMatureIndex >= totalSlots {
			maxMatureIndex = totalSlots - 1
		}
		matureSlots = int(maxMatureIndex + 1)
	}
	seen := make(map[int64]struct{}, matureSlots)
	var dup, offGrid, future int
	var uniq int

	for _, ts := range observed {
		t := ts.UnixMilli()
		// Future observations take precedence over window/off-grid checks so
		// a future slot can never be credited or converted into missing data.
		if t > a {
			future++
			continue
		}
		if t < s || t >= e {
			offGrid++
			continue
		}
		rel := t - s
		if rel%stepMs != 0 {
			offGrid++
			continue
		}
		idx := rel / stepMs
		if _, ok := seen[idx]; ok {
			dup++
			continue
		}
		seen[idx] = struct{}{}
		uniq++
	}

	// compute missing ranges
	missing := make([]MissingRange, 0)
	var rngStart int64
	var rngCount int
	for i := int64(0); i < int64(matureSlots); i++ {
		if _, ok := seen[i]; !ok {
			if rngCount == 0 {
				rngStart = s + i*stepMs
			}
			rngCount++
		} else if rngCount > 0 {
			missing = append(missing, MissingRange{Start: time.UnixMilli(rngStart), Count: rngCount})
			rngCount = 0
		}
	}
	if rngCount > 0 {
		missing = append(missing, MissingRange{Start: time.UnixMilli(rngStart), Count: rngCount})
	}

	coverPct := float64(uniq) / float64(matureSlots) * 100

	return &DataFeedbackCoverage{
		ExpectedSlots:  matureSlots,
		ObservedUnique: uniq,
		MissingRanges:  missing,
		DuplicateCount: dup,
		OffGridCount:   offGrid,
		FutureCount:    future,
		CoverageKnown:  matureSlots > 0,
		CoveragePct:    coverPct,
	}, nil
}
