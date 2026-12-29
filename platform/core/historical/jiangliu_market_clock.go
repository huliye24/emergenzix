package historical

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"time"
)

const (
	JLM07Schema      = "jiangliu-market-clock-v1"
	JLM07UTCInstant  = "UTC_RFC3339_NANO"
	JLM07Nanoseconds = "NANOSECONDS"
	JLM07MaxSamples  = 4096
	JLM07MaxRows     = 8192
	JLM07Complete    = "COMPLETE"
	JLM07Unknown     = "UNKNOWN"
	JLM07Visible     = "VISIBLE"
	JLM07Missing     = "MISSING"
	JLM07Late        = "LATE"
	JLM07Stale       = "STALE"
	JLM07Duplicate   = "DUPLICATE"
	JLM07Rollback    = "CLOCK_ROLLBACK"
	JLM07OutOfOrder  = "OUT_OF_ORDER_EVENT"
)

type JLM07Scale string

const (
	JLM07BarTime    JLM07Scale = "BAR_TIME"
	JLM07WallClock  JLM07Scale = "WALL_CLOCK"
	JLM07EventCount JLM07Scale = "EVENT_COUNT"
)

// JLM07Clocks separates source-event time, observation, availability and
// the frozen decision. Instants are typed time.Time in explicit UTC, never
// an inferred epoch integer or bar index. Late availability is legal evidence
// for retrospective review but not for this historical decision.
type JLM07Clocks struct {
	Unit        string    `json:"instant_unit"`
	EventTime   time.Time `json:"event_time"`
	ObservedAt  time.Time `json:"observed_at"`
	AvailableAt time.Time `json:"available_at"`
	DecisionAt  time.Time `json:"decision_at"`
}

// A BAR_TIME expected item is a caller-frozen half-open bar [BarStartAt,
// EventTime); its completed event is the close. For instantaneous WALL_CLOCK
// and EVENT_COUNT items BarStartAt is zero (not applicable), and EventTime lies
// in the half-open window [StartAt, EndAt). Equal event instants with distinct
// identities are allowed; they are not necessarily duplicate events.
type JLM07ExpectedSample struct {
	ID         string    `json:"id"`
	EventTime  time.Time `json:"event_time"`
	BarStartAt time.Time `json:"bar_start_at"`
}

// Expected is the independent roster of sample identities and source times,
// not derived from received rows. The fixed wall-clock boundaries are
// compulsory for every scale. Count and elapsed duration are different
// measurements and neither is inferred from the other.
type JLM07WindowPlan struct {
	Schema       string                `json:"schema"`
	WindowID     string                `json:"window_id"`
	Symbol       string                `json:"symbol"`
	DataID       string                `json:"data_id"`
	Scale        JLM07Scale            `json:"scale"`
	InstantUnit  string                `json:"instant_unit"`
	DurationUnit string                `json:"duration_unit"`
	StartAt      time.Time             `json:"start_at"`
	EndAt        time.Time             `json:"end_at"`
	DecisionAt   time.Time             `json:"decision_at"`
	MaxAge       time.Duration         `json:"max_age_ns"`
	Expected     []JLM07ExpectedSample `json:"expected"`
}

// Rows are caller-frozen in recorded arrival order. This is timing metadata,
// not a numerical observation, market conclusion, or substitute for DA13's
// actual feature/evidence snapshot.
type JLM07Observation struct {
	WindowID string      `json:"window_id"`
	DataID   string      `json:"data_id"`
	SampleID string      `json:"sample_id"`
	Clocks   JLM07Clocks `json:"clocks"`
}

type JLM07Slot struct {
	Expected JLM07ExpectedSample `json:"expected"`
	Status   string              `json:"status"`
}

type JLM07Diagnostic struct {
	Row           int    `json:"row"` // zero-based original receipt index
	SampleID      string `json:"sample_id"`
	Reason        string `json:"reason"`
	AfterDecision bool   `json:"after_decision"`
}

// DecisionStatus and Visible contain only eligible as-of data; ReviewStatus
// and the slot/row diagnostics also explain late receipts. VisibleSHA
// commits to the frozen plan and eligible records only, so later-arriving
// observations cannot rewrite the historical visible input identity.
type JLM07WindowResult struct {
	PlanSHA          string             `json:"plan_sha"`
	WindowID         string             `json:"window_id"`
	Scale            JLM07Scale         `json:"scale"`
	StartAt          time.Time          `json:"start_at"`
	EndAt            time.Time          `json:"end_at"`
	DecisionAt       time.Time          `json:"decision_at"`
	Elapsed          time.Duration      `json:"elapsed_ns"`
	RosterSpanKnown  bool               `json:"roster_span_known"`
	RosterSpan       time.Duration      `json:"roster_span_ns"`
	VisibleSpanKnown bool               `json:"visible_span_known"`
	VisibleSpan      time.Duration      `json:"visible_span_ns"`
	ExpectedBars     int                `json:"expected_bars"`
	ExpectedBarTime  time.Duration      `json:"expected_bar_time_ns"`
	VisibleBarTime   time.Duration      `json:"visible_bar_time_ns"`
	ExpectedEvents   int                `json:"expected_events"`
	VisibleBars      int                `json:"visible_bars"`
	VisibleEvents    int                `json:"visible_events"`
	DecisionStatus   string             `json:"decision_status"`
	ReviewStatus     string             `json:"review_status"`
	Slots            []JLM07Slot        `json:"slots"`
	Diagnostics      []JLM07Diagnostic  `json:"diagnostics"`
	Visible          []JLM07Observation `json:"visible"`
	VisibleSHA       string             `json:"visible_sha"`
}

type JLM07Comparison struct {
	ComparisonID      string             `json:"comparison_id"`
	Bull              *JLM07WindowResult `json:"bull"`
	Bear              *JLM07WindowResult `json:"bear"`
	ElapsedComparable bool               `json:"elapsed_comparable"`
	EqualElapsed      bool               `json:"equal_elapsed"`
	DecisionStatus    string             `json:"decision_status"`
}

// Reuse the accepted JLM01 identifier and UTC checks. time.Sub saturates
// for distant timestamps, so verify the exact inverse before reporting a
// duration. A zero elapsed span is valid for one instantaneous event.
func jlm07Elapsed(start, end time.Time) (time.Duration, bool) {
	if !jlm01UTC(start) || !jlm01UTC(end) || end.Before(start) {
		return 0, false
	}
	d := end.Sub(start)
	return d, start.Add(d).Equal(end)
}

func jlm07Hash(domain string, value any) (string, error) {
	raw, err := json.Marshal(value)
	if err != nil {
		return "", err
	}
	h := sha256.New()
	h.Write([]byte(domain))
	h.Write([]byte{0})
	h.Write(raw)
	return hex.EncodeToString(h.Sum(nil)), nil
}

func jlm07ValidatePlan(p JLM07WindowPlan) error {
	if p.Schema != JLM07Schema || !jlm01Identifier(p.WindowID) ||
		!jlm01Identifier(p.Symbol) || !jlm01Identifier(p.DataID) ||
		p.InstantUnit != JLM07UTCInstant || p.DurationUnit != JLM07Nanoseconds ||
		!jlm01UTC(p.DecisionAt) || p.MaxAge <= 0 ||
		len(p.Expected) > JLM07MaxSamples {
		return fmt.Errorf("invalid JLM07 window identity, clock unit or bound")
	}
	switch p.Scale {
	case JLM07BarTime, JLM07WallClock, JLM07EventCount:
	default:
		return fmt.Errorf("invalid sampling scale")
	}
	d, ok := jlm07Elapsed(p.StartAt, p.EndAt)
	if !ok || d <= 0 || p.DecisionAt.Before(p.EndAt) {
		return fmt.Errorf("invalid/unrepresentable wall-clock window or cutoff")
	}
	seen := make(map[string]bool, len(p.Expected))
	var previous JLM07ExpectedSample
	for i, x := range p.Expected {
		if !jlm01Identifier(x.ID) || seen[x.ID] || !jlm01UTC(x.EventTime) {
			return fmt.Errorf("invalid or duplicate expected sample %d", i)
		}
		seen[x.ID] = true
		if i > 0 && x.EventTime.Before(previous.EventTime) {
			return fmt.Errorf("out-of-order expected samples")
		}
		if p.Scale == JLM07BarTime {
			if !jlm01UTC(x.BarStartAt) || !x.BarStartAt.Before(x.EventTime) ||
				x.BarStartAt.Before(p.StartAt) || x.EventTime.After(p.EndAt) ||
				(i > 0 && x.BarStartAt.Before(previous.EventTime)) {
				return fmt.Errorf("invalid or overlapping expected bar %d", i)
			}
		} else if x.BarStartAt != (time.Time{}) || x.EventTime.Before(p.StartAt) || !x.EventTime.Before(p.EndAt) {
			return fmt.Errorf("instantaneous sample outside window or carries bar metadata")
		}
		previous = x
	}
	// Bar windows begin at the first declared bar start and end at the last
	// close, including any explicit gap between bars. Empty rosters remain
	// valid metadata, but never qualify as a complete decision.
	if p.Scale == JLM07BarTime && len(p.Expected) != 0 &&
		(!p.Expected[0].BarStartAt.Equal(p.StartAt) ||
			!p.Expected[len(p.Expected)-1].EventTime.Equal(p.EndAt)) {
		return fmt.Errorf("bar roster endpoints mismatch frozen window")
	}
	return nil
}

func JLM07PlanSHA(p JLM07WindowPlan) (string, error) {
	if err := jlm07ValidatePlan(p); err != nil {
		return "", err
	}
	// Treat absent and explicitly empty expected rosters equivalently.
	p.Expected = append([]JLM07ExpectedSample{}, p.Expected...)
	return jlm07Hash("JLM07/window/v1", p)
}

// The clock checks intentionally separate late availability from malformed
// time order. A late observation is never an eligible feature for DecisionAt.
func JLM07ClockStatus(c JLM07Clocks) string {
	if c.Unit != JLM07UTCInstant {
		return "INVALID_CLOCK_UNIT"
	}
	if c.EventTime.IsZero() || c.ObservedAt.IsZero() || c.AvailableAt.IsZero() || c.DecisionAt.IsZero() {
		return "MISSING_CLOCK"
	}
	if !jlm01UTC(c.EventTime) || !jlm01UTC(c.ObservedAt) ||
		!jlm01UTC(c.AvailableAt) || !jlm01UTC(c.DecisionAt) {
		return "INVALID_CLOCK_ZONE"
	}
	if c.ObservedAt.Before(c.EventTime) || c.AvailableAt.Before(c.ObservedAt) {
		return "INVALID_CLOCK_ORDER"
	}
	if c.AvailableAt.After(c.DecisionAt) {
		return JLM07Late
	}
	return JLM07Visible
}

func jlm07SampleStart(scale JLM07Scale, x JLM07ExpectedSample) time.Time {
	if scale == JLM07BarTime {
		return x.BarStartAt
	}
	return x.EventTime
}

func jlm07MaxTime(a, b time.Time) time.Time {
	if b.After(a) {
		return b
	}
	return a
}

// JLM07AuditWindow builds a point-in-time timing receipt; it never mutates
// supplied rows/roster or sorts away evidence of clock rollback. Invalid
// envelopes return an error; missing, late, stale, duplicate and out-of-order
// sample evidence yields UNKNOWN and explicit diagnostics.
func JLM07AuditWindow(p JLM07WindowPlan, expectedPlanSHA string, rows []JLM07Observation) (JLM07WindowResult, error) {
	ph, err := JLM07PlanSHA(p)
	if err != nil || expectedPlanSHA != ph || len(rows) > JLM07MaxRows {
		return JLM07WindowResult{}, fmt.Errorf("invalid frozen window binding or row budget")
	}
	elapsed, _ := jlm07Elapsed(p.StartAt, p.EndAt)
	result := JLM07WindowResult{PlanSHA: ph, WindowID: p.WindowID, Scale: p.Scale,
		StartAt: p.StartAt, EndAt: p.EndAt, DecisionAt: p.DecisionAt, Elapsed: elapsed,
		DecisionStatus: JLM07Unknown, ReviewStatus: JLM07Unknown,
		Slots:       make([]JLM07Slot, 0, len(p.Expected)),
		Diagnostics: make([]JLM07Diagnostic, 0),
		Visible:     make([]JLM07Observation, 0, len(p.Expected))}
	if p.Scale == JLM07BarTime {
		result.ExpectedBars = len(p.Expected)
		for _, x := range p.Expected {
			// The plan proves positive non-overlapping bars wholly within
			// one representable elapsed window, so this sum cannot overflow.
			result.ExpectedBarTime += x.EventTime.Sub(x.BarStartAt)
		}
	} else {
		result.ExpectedEvents = len(p.Expected)
	}
	if len(p.Expected) > 0 {
		result.RosterSpan, result.RosterSpanKnown = jlm07Elapsed(jlm07SampleStart(p.Scale, p.Expected[0]), p.Expected[len(p.Expected)-1].EventTime)
	}
	wanted := make(map[string]JLM07ExpectedSample, len(p.Expected))
	for _, x := range p.Expected {
		wanted[x.ID] = x
	}
	counts := make(map[string]int, len(p.Expected))
	accepted := make(map[string]JLM07Observation, len(p.Expected))
	reasons := make(map[string]string, len(p.Expected))
	late := make(map[string]int, len(p.Expected))
	asOfUnexpected := false
	var maxEvent, maxObserved, maxAvailable time.Time
	for i, row := range rows {
		id := row.SampleID
		if !jlm01Identifier(id) {
			id = ""
		}
		x, known := wanted[id]
		bound := known && row.WindowID == p.WindowID && row.DataID == p.DataID &&
			row.Clocks.EventTime.Equal(x.EventTime) && row.Clocks.DecisionAt.Equal(p.DecisionAt)
		clockStatus := JLM07ClockStatus(row.Clocks)
		// A demonstrably post-cutoff receipt cannot poison an earlier valid
		// decision, even if duplicated or misbound. Its review diagnostic
		// remains visible; only a valid bound late receipt marks a slot LATE.
		after := row.Clocks.Unit == JLM07UTCInstant && jlm01UTC(row.Clocks.AvailableAt) && row.Clocks.AvailableAt.After(p.DecisionAt)
		if after {
			reason := "LATE_UNBOUND"
			if bound && clockStatus == JLM07Late {
				late[id]++
				reason = JLM07Late
			}
			result.Diagnostics = append(result.Diagnostics, JLM07Diagnostic{i, id, reason, true})
			continue
		}
		if !known {
			asOfUnexpected = true
			result.Diagnostics = append(result.Diagnostics, JLM07Diagnostic{i, id, "UNEXPECTED_SAMPLE", false})
			continue
		}
		counts[id]++
		reason := clockStatus
		switch {
		case clockStatus != JLM07Visible && clockStatus != JLM07Late:
			// Preserve a malformed/missing physical clock diagnosis even
			// when its absent instant cannot match the expected identity.
		case !bound:
			reason = "IDENTITY_OR_CUTOFF_MISMATCH"
		case clockStatus == JLM07Visible:
			c := row.Clocks
			switch {
			case c.ObservedAt.Before(maxObserved) || c.AvailableAt.Before(maxAvailable):
				reason = JLM07Rollback
			case c.EventTime.Before(maxEvent):
				reason = JLM07OutOfOrder
			case c.DecisionAt.After(c.EventTime.Add(p.MaxAge)):
				reason = JLM07Stale
			}
			// Never lower a high-water mark after rollback. Only bound
			// well-ordered physical receipt clocks can advance them.
			maxEvent = jlm07MaxTime(maxEvent, c.EventTime)
			maxObserved = jlm07MaxTime(maxObserved, c.ObservedAt)
			maxAvailable = jlm07MaxTime(maxAvailable, c.AvailableAt)
		}
		reasons[id] = reason
		if reason == JLM07Visible {
			accepted[id] = row
		} else {
			result.Diagnostics = append(result.Diagnostics, JLM07Diagnostic{i, id, reason, false})
		}
	}
	// Label duplicates received after the cutoff without altering the
	// earlier as-of row or its visible digest, irrespective of input order.
	for i, d := range result.Diagnostics {
		if d.Reason == JLM07Late && counts[d.SampleID]+late[d.SampleID] > 1 {
			result.Diagnostics[i].Reason = "LATE_DUPLICATE"
		}
	}
	var first, last JLM07ExpectedSample
	for _, x := range p.Expected {
		state := JLM07Missing
		switch {
		case counts[x.ID] > 1:
			state = JLM07Duplicate
		case counts[x.ID] == 1:
			state = reasons[x.ID]
		case late[x.ID] > 0:
			state = JLM07Late
		}
		result.Slots = append(result.Slots, JLM07Slot{x, state})
		if state == JLM07Visible {
			if p.Scale == JLM07BarTime {
				result.VisibleBarTime += x.EventTime.Sub(x.BarStartAt)
			}
			if len(result.Visible) == 0 {
				first = x
			}
			last = x
			result.Visible = append(result.Visible, accepted[x.ID])
		}
	}
	if p.Scale == JLM07BarTime {
		result.VisibleBars = len(result.Visible)
	} else {
		result.VisibleEvents = len(result.Visible)
	}
	if len(result.Visible) > 0 {
		result.VisibleSpan, result.VisibleSpanKnown = jlm07Elapsed(jlm07SampleStart(p.Scale, first), last.EventTime)
	}
	if len(p.Expected) > 0 && len(result.Visible) == len(p.Expected) && !asOfUnexpected {
		result.DecisionStatus = JLM07Complete
		if len(result.Diagnostics) == 0 {
			result.ReviewStatus = JLM07Complete
		}
	}
	result.VisibleSHA, err = jlm07Hash("JLM07/as-of-visible/v1", struct {
		PlanSHA string
		Visible []JLM07Observation
	}{ph, result.Visible})
	if err != nil {
		return JLM07WindowResult{}, err
	}
	return result, nil
}

// Either direction may omit its research window (with no rows). When both
// are provided, require one instrument/data identity and decision cutoff,
// but preserve each direction's own scale, boundaries and actual elapsed
// duration. EqualElapsed is descriptive only; no trading direction inferred.
func JLM07CompareWindows(comparisonID string, bull *JLM07WindowPlan, bullSHA string, bullRows []JLM07Observation,
	bear *JLM07WindowPlan, bearSHA string, bearRows []JLM07Observation) (JLM07Comparison, error) {
	if !jlm01Identifier(comparisonID) || (bull == nil && (bullSHA != "" || len(bullRows) != 0)) ||
		(bear == nil && (bearSHA != "" || len(bearRows) != 0)) {
		return JLM07Comparison{}, fmt.Errorf("invalid comparison identity or missing window binding")
	}
	if bull != nil && bear != nil && (bull.WindowID == bear.WindowID || bull.Symbol != bear.Symbol ||
		bull.DataID != bear.DataID || !bull.DecisionAt.Equal(bear.DecisionAt)) {
		return JLM07Comparison{}, fmt.Errorf("comparison windows have incompatible identity/cutoff")
	}
	out := JLM07Comparison{ComparisonID: comparisonID, DecisionStatus: JLM07Unknown}
	if bull != nil {
		r, err := JLM07AuditWindow(*bull, bullSHA, bullRows)
		if err != nil {
			return JLM07Comparison{}, err
		}
		out.Bull = &r
	}
	if bear != nil {
		r, err := JLM07AuditWindow(*bear, bearSHA, bearRows)
		if err != nil {
			return JLM07Comparison{}, err
		}
		out.Bear = &r
	}
	if out.Bull != nil && out.Bear != nil {
		out.ElapsedComparable = true
		out.EqualElapsed = out.Bull.Elapsed == out.Bear.Elapsed
		if out.Bull.DecisionStatus == JLM07Complete && out.Bear.DecisionStatus == JLM07Complete {
			out.DecisionStatus = JLM07Complete
		}
	}
	return out, nil
}
