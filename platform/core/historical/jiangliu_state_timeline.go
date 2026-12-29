package historical

import (
	"fmt"
	"reflect"
	"sort"
	"time"

	"github.com/huliye24/emergenzix/platform/core/feature/state64"
)

// T331.4 is a read-only observation timeline. Event window [StartAt, EndAt)
// is half-open; the final decision cutoff is EndAt. Every row supplies the
// accepted envelope and its independently computed, historical assessment.
const JLM1503MaxRows = 256

type JLM1503Window struct {
	WindowID         string
	ModelID          string
	ModelVersion     string
	Instrument       string
	Timeframe        string
	StartAt          time.Time
	EndAt            time.Time
	MaxGap           time.Duration
	MaxEventAge      time.Duration
	MaxDeliveryDelay time.Duration
	ExpectedChannels []JLM1502ChannelRequirement
}

type JLM1503Snapshot struct {
	SnapshotSHA256 string
	Envelope       JLM1501Envelope
	Assessment     JLM1502Result
}

type JLM1503Receipt struct {
	Row                 int // zero-based visible input projection, excludes future and pre-window rows
	SnapshotSHA256      string
	RunID               string
	InputSnapshotSHA256 string
	PayloadSHA256       string
	EventAt             time.Time
	ObservedAt          time.Time
	AsOf                time.Time
	ComputedAt          time.Time
	AvailableAt         time.Time
	DecisionAt          time.Time
	EnvelopeStatus      string
	Freshness           string
	EvidenceRefs        []JLM1501EvidenceRef
}

type JLM1503Diagnostic struct {
	Row       int    // zero-based visible input projection
	ChannelID string // empty means whole input row
	Reason    string
}

type JLM1503Transition struct {
	From           JLM01Status
	To             JLM01Status
	EventAt        time.Time // source event time
	ObservedAt     time.Time // actual input observation time
	AvailableAt    time.Time // model summary availability
	DecisionAt     time.Time // frozen decision cutoff
	SnapshotSHA256 string
}

type JLM1503Channel struct {
	ID                   string
	Freshness            string
	Reason               string
	CurrentState         *JLM01Status
	StateStartAt         *time.Time     // first observed event in current uninterrupted run
	Elapsed              *time.Duration // last observed event minus start, never projected to now
	LatestAvailableAt    *time.Time     // last accepted envelope containing this channel
	LatestSnapshotSHA256 string
	LastTransition       *JLM1503Transition // last observed change, even across later breaks
	TransitionCount      int                // counts observed changes, not self-transitions
}

type JLM1503Report struct {
	WindowSHA256         string
	Window               JLM1503Window
	Freshness            string
	Reason               string
	LatestEnvelopeStatus string // last accepted envelope, even after a later invalid row
	Receipts             []JLM1503Receipt
	Diagnostics          []JLM1503Diagnostic
	Channels             []JLM1503Channel
}

func jlm1503CanonicalWindow(p JLM1503Window) (JLM1503Window, error) {
	for _, id := range []string{p.WindowID, p.ModelID, p.ModelVersion, p.Instrument, p.Timeframe} {
		if !jlm01Identifier(id) {
			return JLM1503Window{}, fmt.Errorf("INVALID_WINDOW_IDENTITY")
		}
	}
	if span, ok := jlm07Elapsed(p.StartAt, p.EndAt); !ok || span <= 0 || p.MaxGap <= 0 {
		return JLM1503Window{}, fmt.Errorf("INVALID_WINDOW_TIME")
	}
	r, ok := jlm1502Policy(jlm1503FreshnessPolicy(p, p.EndAt))
	if !ok {
		return JLM1503Window{}, fmt.Errorf("INVALID_WINDOW_POLICY")
	}
	p.ExpectedChannels = append([]JLM1502ChannelRequirement{}, r...)
	for i := range p.ExpectedChannels {
		p.ExpectedChannels[i].RequiredEvidenceIDs = jlm1501SortedRefs(p.ExpectedChannels[i].RequiredEvidenceIDs)
	}
	return p, nil
}
func jlm1503FreshnessPolicy(p JLM1503Window, now time.Time) JLM1502Policy {
	return JLM1502Policy{Now: now, MaxEventAge: p.MaxEventAge, MaxDeliveryDelay: p.MaxDeliveryDelay, ExpectedChannels: p.ExpectedChannels}
}
func JLM1503WindowSHA(p JLM1503Window) (string, error) {
	q, err := jlm1503CanonicalWindow(p)
	if err != nil {
		return "", err
	}
	return jlm07Hash("JLM1503/window/v1", q)
}

type jlm1503Run struct {
	lastEvent time.Time
	slot      int64
	records   []state64.T21Record
}

func jlm1503ChannelHealth(r JLM1502Result, id string) JLM1502ChannelHealth {
	for _, c := range r.Channels {
		if c.ID == id {
			return c
		}
	}
	return JLM1502ChannelHealth{ID: id, Status: JLM1502Unknown, Reason: "MISSING_CHANNEL_HEALTH"}
}

func jlm1503Break(c *JLM1503Channel, run *jlm1503Run, status, reason string) {
	c.Freshness = status
	c.Reason = reason
	c.CurrentState = nil
	c.StateStartAt = nil
	c.Elapsed = nil
	run.lastEvent = time.Time{}
}

// Replay validates the frozen plan, content digest, and assessment (by
// independently reapplying only the existing freshness gate at row DecisionAt).
// Demonstrably future or pre-window events are ignored before content access.
// Invalid, duplicate or clock-regressing visible rows break every run;
// caller arrival order is retained and high-water clocks never move backward.
// Valid rows with missing/stale/unknown channel state break only that channel.
// No state classifier, price replay, probability, or market action is invoked.
func JLM1503Replay(p JLM1503Window, expectedWindowSHA string, rows []JLM1503Snapshot) (JLM1503Report, error) {
	bad := func() (JLM1503Report, error) { return JLM1503Report{}, fmt.Errorf("INVALID_WINDOW_BINDING_OR_BUDGET") }
	p, err := jlm1503CanonicalWindow(p)
	if err != nil || len(rows) > JLM1503MaxRows {
		return bad()
	}
	digest, err := JLM1503WindowSHA(p)
	if err != nil || !KILDA13SHA(expectedWindowSHA) || expectedWindowSHA != digest {
		return bad()
	}
	out := JLM1503Report{WindowSHA256: digest, Window: p, Freshness: JLM1502Unknown, Reason: "NO_SNAPSHOTS",
		Receipts: []JLM1503Receipt{}, Diagnostics: []JLM1503Diagnostic{}, Channels: []JLM1503Channel{}}
	runs := make([]jlm1503Run, len(p.ExpectedChannels))
	for _, r := range p.ExpectedChannels {
		out.Channels = append(out.Channels, JLM1503Channel{ID: r.ID, Freshness: JLM1502Unknown, Reason: "NO_SNAPSHOTS"})
	}
	seen := map[string]bool{}
	var high *JLM1501Envelope
	var latest *JLM1501Envelope
	breakAll := func(row int, reason string) {
		out.Diagnostics = append(out.Diagnostics, JLM1503Diagnostic{Row: row, Reason: reason})
		out.Freshness = JLM1502Unknown
		out.Reason = reason
		latest = nil
		for i := range out.Channels {
			jlm1503Break(&out.Channels[i], &runs[i], JLM1502Unknown, reason)
		}
	}
	visibleIndex := 0
	for i := range rows {
		row := &rows[i]
		e := &row.Envelope
		// A demonstrably post-cutoff receipt is unavailable to this replay,
		// even if its content is malformed. Do not inspect its identity, hash,
		// assessment or any payload/evidence field, and keep no future
		// diagnostics or position gaps in the visible projection.
		if (jlm01UTC(e.AvailableAt) && e.AvailableAt.After(p.EndAt)) ||
			(jlm01UTC(e.DecisionAt) && e.DecisionAt.After(p.EndAt)) {
			continue
		}
		// An out-of-window event can be excluded only when its complete
		// physical clock sequence is coherent. An already visible receipt
		// claiming a later event than observation/availability is malformed,
		// not proof of post-cutoff data, and must take the visible INVALID path.
		if jlm1501Ordered(e.EventAt, e.ObservedAt, e.AsOf, e.ComputedAt, e.AvailableAt, e.DecisionAt) &&
			(!e.EventAt.Before(p.EndAt) || e.EventAt.Before(p.StartAt)) {
			continue
		}
		idx := visibleIndex
		visibleIndex++
		if e.ModelID != p.ModelID || e.ModelVersion != p.ModelVersion || e.Instrument != p.Instrument || e.Timeframe != p.Timeframe {
			breakAll(idx, "SNAPSHOT_IDENTITY_MISMATCH")
			continue
		}
		sha, err := JLM1501Digest(*e)
		if err != nil || !KILDA13SHA(row.SnapshotSHA256) || sha != row.SnapshotSHA256 {
			breakAll(idx, "INVALID_SNAPSHOT_BINDING")
			continue
		}
		if seen[sha] {
			breakAll(idx, "DUPLICATE_SNAPSHOT")
			continue
		}
		seen[sha] = true
		// All timestamps are already typed UTC and ordered by JLM1501.
		if high != nil && (!e.EventAt.After(high.EventAt) || e.ObservedAt.Before(high.ObservedAt) || e.AsOf.Before(high.AsOf) || e.ComputedAt.Before(high.ComputedAt) || e.AvailableAt.Before(high.AvailableAt) || e.DecisionAt.Before(high.DecisionAt)) {
			breakAll(idx, "OUT_OF_ORDER_SNAPSHOT")
			continue
		}
		assessed := JLM1502Evaluate(e, jlm1503FreshnessPolicy(p, e.DecisionAt))
		if !reflect.DeepEqual(assessed, row.Assessment) {
			breakAll(idx, "ASSESSMENT_MISMATCH")
			continue
		}
		high = e
		latest = e
		out.LatestEnvelopeStatus = e.Status
		out.Freshness = assessed.Status
		out.Reason = assessed.Reason
		refs := append([]JLM1501EvidenceRef{}, e.EvidenceRefs...)
		sort.Slice(refs, func(i, j int) bool { return refs[i].ID < refs[j].ID })
		out.Receipts = append(out.Receipts, JLM1503Receipt{Row: idx, SnapshotSHA256: sha, RunID: e.RunID,
			InputSnapshotSHA256: e.InputSnapshotSHA256, PayloadSHA256: e.PayloadSHA256, EventAt: e.EventAt, ObservedAt: e.ObservedAt, AsOf: e.AsOf, ComputedAt: e.ComputedAt, AvailableAt: e.AvailableAt, DecisionAt: e.DecisionAt, EnvelopeStatus: e.Status, Freshness: assessed.Status, EvidenceRefs: refs})
		present := map[string]bool{}
		for _, c := range e.Channels {
			present[c.ID] = true
		}
		for i := range out.Channels {
			c, run := &out.Channels[i], &runs[i]
			h := jlm1503ChannelHealth(assessed, c.ID)
			if present[c.ID] {
				at := e.AvailableAt
				c.LatestAvailableAt = &at
				c.LatestSnapshotSHA256 = sha
			}
			if h.Status != JLM1502Fresh || h.CurrentStatus == nil {
				jlm1503Break(c, run, h.Status, h.Reason)
				out.Diagnostics = append(out.Diagnostics, JLM1503Diagnostic{Row: idx, ChannelID: c.ID, Reason: h.Reason})
				continue
			}
			if !run.lastEvent.IsZero() {
				gap, ok := jlm07Elapsed(run.lastEvent, e.EventAt)
				if !ok || gap > p.MaxGap {
					jlm1503Break(c, run, JLM1502Unknown, "GAP")
					out.Diagnostics = append(out.Diagnostics, JLM1503Diagnostic{Row: idx, ChannelID: c.ID, Reason: "GAP"})
				}
			}
			v := *h.CurrentStatus
			if c.CurrentState == nil {
				// Synthetic ordinal slots encode only validated continuity for T21.
				// A two-slot jump ensures T21 does not count across a break.
				run.slot += 2
				start := e.EventAt
				c.StateStartAt = &start
			} else {
				run.slot++
				if *c.CurrentState != v {
					c.LastTransition = &JLM1503Transition{From: *c.CurrentState, To: v, EventAt: e.EventAt, ObservedAt: e.ObservedAt, AvailableAt: e.AvailableAt, DecisionAt: e.DecisionAt, SnapshotSHA256: sha}
					start := e.EventAt
					c.StateStartAt = &start
				}
			}
			run.records = append(run.records, state64.T21Record{Symbol: c.ID, Slot: run.slot, Phase: state64.T21Phase(v)})
			run.lastEvent = e.EventAt
			elapsed, ok := jlm07Elapsed(*c.StateStartAt, e.EventAt)
			if !ok {
				return bad()
			}
			c.CurrentState = &v
			c.Elapsed = &elapsed
			c.Freshness = JLM1502Fresh
			c.Reason = "OBSERVED_CURRENT"
		}
	}
	if latest != nil {
		// Reassess only the latest valid snapshot at final cutoff. Do not extend
		// its measured duration or resurrect an earlier known channel.
		final := JLM1502Evaluate(latest, jlm1503FreshnessPolicy(p, p.EndAt))
		out.Freshness = final.Status
		out.Reason = final.Reason
		for i := range out.Channels {
			c, run := &out.Channels[i], &runs[i]
			h := jlm1503ChannelHealth(final, c.ID)
			if h.Status != JLM1502Fresh || h.CurrentStatus == nil {
				jlm1503Break(c, run, h.Status, h.Reason)
			} else if c.CurrentState != nil {
				gap, ok := jlm07Elapsed(run.lastEvent, p.EndAt)
				if !ok || gap > p.MaxGap {
					jlm1503Break(c, run, JLM1502Unknown, "TRAILING_GAP")
				}
			}
			if jlm1502Rank(c.Freshness) > jlm1502Rank(out.Freshness) {
				out.Freshness = c.Freshness
				out.Reason = c.Reason
			}
		}
	}
	for i, run := range runs {
		// T21 consumes our validated stream with discontinuity slots. Its
		// self transitions are deliberately not counted as state changes,
		// and its slot counts cannot stand in for real elapsed durations.
		counts := state64.T21CountTransitions(run.records)[out.Channels[i].ID]
		for tr, n := range counts.Counts {
			if tr.From != tr.To {
				out.Channels[i].TransitionCount += n
			}
		}
	}
	return out, nil
}
