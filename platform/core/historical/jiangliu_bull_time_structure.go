package historical

import (
	"fmt"
	"sort"
	"time"
)

// JLM08 measures independently caller-declared phase labels on frozen bars.
// It does not classify a market. Initial stage names reuse JLM02; the explicit
// pullback-start/post-confirm/reconfirm/end labels are external evidence, NOT
// output from JLM02 (which does not implement post-confirm reconfirmation).
const JLM08Schema = "jiangliu-bull-time-structure-v1"
const JLM08MaxEpisodes = 512
const JLM08MaxBars = 8192
const JLM08MaxRows = 2 * JLM08MaxBars

const (
	JLM08Observe         = string(JLM02ObserveStage)
	JLM08Breakout        = string(JLM02CandidateStage)
	JLM08Waiting         = string(JLM02WaitingStage)
	JLM08InitialPullback = "CALLER_INITIAL_PULLBACK_STARTED"
	JLM08Held            = string(JLM02HeldStage)
	JLM08Demand          = string(JLM02DemandStage)
	JLM08Confirmed       = string(JLM02ConfirmedStage)
	JLM08Continuation    = "CALLER_TREND_CONTINUATION"
	JLM08PostPullback    = "CALLER_POST_CONFIRM_PULLBACK_STARTED"
	JLM08PostHeld        = "CALLER_POST_CONFIRM_PULLBACK_HELD"
	JLM08Reconfirmed     = "CALLER_RECONFIRMED"
	JLM08Failed          = string(JLM02InvalidatedStage)
	JLM08Ended           = "CALLER_TREND_ENDED"

	JLM08Complete = "COMPLETE"
	JLM08Unknown  = "UNKNOWN"
	JLM08Left     = "LEFT_CENSORED"
	JLM08Right    = "RIGHT_CENSORED"
	JLM08Both     = "BOTH_CENSORED"
	JLM08Failure  = "FAILED"
	JLM08NA       = "NOT_APPLICABLE"
)

type JLM08EpisodePlan struct {
	Clock        JLM07WindowPlan
	LeftCensored bool // first label may be an already-running phase, not an onset
}
type JLM08Plan struct {
	Schema, ID, Symbol, DataID, PhaseDefinitionID, SourceID, SourceVersion string
	FrozenAt, DecisionAt                                                   time.Time
	Episodes                                                               []JLM08EpisodePlan
}
type JLM08Row struct {
	Clock                                                      JLM07Observation
	PhaseDefinitionID, SourceID, SourceVersion, EvidenceSHA256 string
	Phase                                                      string // explicit caller label, or UNKNOWN; no derived price state
}
type JLM08Point struct {
	SampleID, Phase, EvidenceSHA256              string
	EventAt, ObservedAt, AvailableAt, DecisionAt time.Time
}
type JLM08Measure struct {
	Kind, Status    string
	Start, End      *JLM08Point    // End only for a witnessed metric boundary
	ObservedThrough *JLM08Point    // not a terminal observation
	Elapsed         *time.Duration // populated only for a completed boundary pair
	Bars            *int           // count of completed roster bars in (Start.EventAt,End.EventAt]
}
type JLM08Window struct {
	Kind, Status   string
	First, Last    JLM08Point
	StartAt, EndAt time.Time // retrospective covered bars; label known no earlier than AvailableAt
	Elapsed        time.Duration
	Bars           int
}
type JLM08EpisodeReport struct {
	WindowID, Status, Reason, TerminalLabel             string
	Expected, Visible, Missing, Unknown, Stale, Invalid int
	LeftCensored, RightCensored                         bool
	TerminalEvidence                                    *JLM08Point // raw visible caller terminal, even when chain incomplete
	ObservationWindowCount                              int         // continuation + post-confirm pullback windows, descriptive only
	Windows                                             []JLM08Window
	Measures                                            []JLM08Measure
}
type JLM08Distribution struct {
	Kind                                                                                          string
	Expected, Complete, LeftCensored, RightCensored, BothCensored, Unknown, Failed, NotApplicable int
	Elapsed                                                                                       []time.Duration // sorted completed samples, not averages over selected failures
	Bars                                                                                          []int           // independently sorted completed counts
}
type JLM08Report struct {
	PlanSHA256, Status, Reason                                                                                       string
	ExpectedEpisodes, CompleteEpisodes, UnknownEpisodes, LeftCensoredEpisodes, RightCensoredEpisodes, FailedEpisodes int
	ObservationWindowCount                                                                                           int
	Episodes                                                                                                         []JLM08EpisodeReport
	Measures, WindowLengths                                                                                          []JLM08Distribution
}

func jlm08Phase(s string) bool {
	switch s {
	case JLM08Observe, JLM08Breakout, JLM08Waiting, JLM08InitialPullback, JLM08Held, JLM08Demand, JLM08Confirmed, JLM08Continuation, JLM08PostPullback, JLM08PostHeld, JLM08Reconfirmed, JLM08Failed, JLM08Ended, JLM08Unknown:
		return true
	}
	return false
}

func JLM08PlanSHA(p JLM08Plan) (string, error) {
	fail := fmt.Errorf("invalid JLM08 plan")
	if p.Schema != JLM08Schema || !jlm02UTC(p.FrozenAt) || !jlm02UTC(p.DecisionAt) || p.DecisionAt.Before(p.FrozenAt) || len(p.Episodes) == 0 || len(p.Episodes) > JLM08MaxEpisodes {
		return "", fail
	}
	for _, id := range []string{p.ID, p.Symbol, p.DataID, p.PhaseDefinitionID, p.SourceID, p.SourceVersion} {
		if !jlm01Identifier(id) {
			return "", fail
		}
	}
	seen := map[string]bool{}
	total := 0
	var priorEnd time.Time
	for _, e := range p.Episodes {
		c := e.Clock
		if _, err := JLM07PlanSHA(c); err != nil || c.Scale != JLM07BarTime || c.Symbol != p.Symbol || c.DataID != p.DataID ||
			!c.DecisionAt.Equal(p.DecisionAt) || !jlm02UTC(c.StartAt) || !jlm02UTC(c.EndAt) || c.StartAt.Before(p.FrozenAt) ||
			(!priorEnd.IsZero() && c.StartAt.Before(priorEnd)) || seen[c.WindowID] || len(c.Expected) == 0 {
			return "", fail
		}
		seen[c.WindowID] = true
		priorEnd = c.EndAt
		total += len(c.Expected)
		if total > JLM08MaxBars {
			return "", fail
		}
		for i, x := range c.Expected {
			if !jlm02UTC(x.BarStartAt) || !jlm02UTC(x.EventTime) || (i > 0 && !x.BarStartAt.Equal(c.Expected[i-1].EventTime)) {
				return "", fail
			}
		}
	}
	return jlm07Hash(JLM08Schema, p)
}

func jlm08Terminal(p string) bool { return p == JLM08Failed || p == JLM08Ended }
func jlm08Transition(a, b string) bool {
	if a == b {
		return true
	}
	if b == JLM08Failed {
		return a != "" && a != JLM08Observe && !jlm08Terminal(a)
	}
	switch a {
	case "", JLM08Observe:
		return b == JLM08Observe || b == JLM08Breakout
	case JLM08Breakout:
		return b == JLM08Waiting
	case JLM08Waiting:
		return b == JLM08InitialPullback || b == JLM08Held
	case JLM08InitialPullback:
		return b == JLM08Held
	case JLM08Held:
		return b == JLM08Demand
	case JLM08Demand:
		return b == JLM08Confirmed
	case JLM08Confirmed, JLM08Reconfirmed, JLM08Continuation:
		return b == JLM08Continuation || b == JLM08PostPullback || b == JLM08Ended
	case JLM08PostPullback:
		return b == JLM08PostHeld || b == JLM08Reconfirmed || b == JLM08Ended
	case JLM08PostHeld:
		return b == JLM08Reconfirmed || b == JLM08Ended
	}
	return false
}
func jlm08WindowKind(p string) string {
	switch p {
	case JLM08Confirmed, JLM08Reconfirmed, JLM08Continuation:
		return "TREND_CONTINUATION"
	case JLM08PostPullback, JLM08PostHeld:
		return "CONFIRMED_PULLBACK"
	case JLM08Failed:
		return "CONFIRMATION_INVALIDATED"
	case JLM08Ended:
		return "TREND_ENDED"
	default:
		return "NOT_CONFIRMED"
	}
}
func jlm08Point(x JLM08Row) JLM08Point {
	c := x.Clock.Clocks
	return JLM08Point{x.Clock.SampleID, x.Phase, x.EvidenceSHA256, c.EventTime, c.ObservedAt, c.AvailableAt, c.DecisionAt}
}
func jlm08Ptr(v JLM08Point) *JLM08Point { return &v }
func jlm08Measure(kind, status string, points []JLM08Point, start, end, through int) JLM08Measure {
	m := JLM08Measure{Kind: kind, Status: status}
	if start >= 0 {
		m.Start = jlm08Ptr(points[start])
	}
	if end >= 0 {
		m.End = jlm08Ptr(points[end])
	}
	if through >= 0 {
		m.ObservedThrough = jlm08Ptr(points[through])
	}
	if status == JLM08Complete {
		d, ok := jlm07Elapsed(points[start].EventAt, points[end].EventAt)
		if !ok || end < start {
			m.Status = JLM08Unknown
			return m
		}
		b := end - start
		m.Elapsed = &d
		m.Bars = &b
	}
	return m
}

var jlm08Kinds = []string{"BREAKOUT_TO_CONFIRM", "INITIAL_PULLBACK_WAIT", "INITIAL_PULLBACK_DURATION", "POST_CONFIRM_PULLBACK_WAIT", "POST_CONFIRM_PULLBACK_DURATION", "RECONFIRM_INTERVAL", "TREND_DURATION", "CONFIRMATION_FAILURE_TIME"}

// jlm08Episode uses JLM07's actual clock gate, without exposing its
// post-decision review diagnostics. Labels are not inferred from prices.
// Invalid or incomplete evidence leaves durations unknown; visible terminal
// evidence is preserved separately, not turned into a fabricated end time.
func jlm08Episode(p JLM08EpisodePlan, rows []JLM08Row) JLM08EpisodeReport {
	c := p.Clock
	e := JLM08EpisodeReport{WindowID: c.WindowID, Expected: len(c.Expected), LeftCensored: p.LeftCensored, Status: JLM08Unknown, Reason: "INCOMPLETE_CLOCK_OR_LABEL"}
	clocks := make([]JLM07Observation, 0, len(rows))
	by := map[string]JLM08Row{}
	var priorIndex = -1
	index := map[string]int{}
	for i, s := range c.Expected {
		index[s.ID] = i
	}
	for _, r := range rows {
		clocks = append(clocks, r.Clock)
		i, ok := index[r.Clock.SampleID]
		if !ok || i <= priorIndex {
			e.Invalid++
		}
		if ok && i > priorIndex {
			priorIndex = i
		}
		by[r.Clock.SampleID] = r
	}
	h, _ := JLM07PlanSHA(c)
	timing, err := JLM07AuditWindow(c, h, clocks)
	if err != nil {
		e.Invalid++
		for _, kind := range jlm08Kinds {
			e.Measures = append(e.Measures, JLM08Measure{Kind: kind, Status: JLM08Unknown})
		}
		return e
	}
	points := make([]JLM08Point, len(c.Expected))
	for i, s := range timing.Slots {
		switch s.Status {
		case JLM07Visible:
			x := by[s.Expected.ID]
			e.Visible++
			if x.Phase == JLM08Unknown {
				e.Unknown++
				continue
			}
			points[i] = jlm08Point(x)
			if jlm08Terminal(x.Phase) && e.TerminalEvidence == nil {
				e.TerminalEvidence = jlm08Ptr(points[i])
				e.TerminalLabel = x.Phase
			}
		case JLM07Missing:
			e.Missing++
		case JLM07Stale:
			e.Stale++
		default:
			e.Invalid++
		}
	}
	if timing.DecisionStatus != JLM07Complete || e.Unknown > 0 || e.Invalid > 0 {
		for _, kind := range jlm08Kinds {
			e.Measures = append(e.Measures, JLM08Measure{Kind: kind, Status: JLM08Unknown})
		}
		return e
	}
	prev := ""
	for i, x := range points {
		if i == 0 && p.LeftCensored {
			prev = x.Phase
			continue
		}
		if !jlm08Transition(prev, x.Phase) {
			e.Invalid++
			e.Reason = "INVALID_PHASE_ORDER"
			for _, kind := range jlm08Kinds {
				e.Measures = append(e.Measures, JLM08Measure{Kind: kind, Status: JLM08Unknown})
			}
			return e
		}
		prev = x.Phase
	}
	// Complete observed runs are descriptive observation windows. A first
	// left-censored or final open window does not enter completed lengths.
	firstTerminal := -1
	for i, x := range points {
		if jlm08Terminal(x.Phase) {
			firstTerminal = i
			break
		}
	}
	e.RightCensored = firstTerminal < 0
	windowEnd := len(points) - 1
	if firstTerminal >= 0 {
		windowEnd = firstTerminal
	}
	for i := 0; i <= windowEnd; {
		kind := jlm08WindowKind(points[i].Phase)
		j := i
		for j < windowEnd && jlm08WindowKind(points[j+1].Phase) == kind {
			j++
		}
		st := JLM08Complete
		left := i == 0 && p.LeftCensored
		right := j == windowEnd && e.RightCensored
		if left && right {
			st = JLM08Both
		} else if left {
			st = JLM08Left
		} else if right {
			st = JLM08Right
		}
		if kind == "TREND_CONTINUATION" || kind == "CONFIRMED_PULLBACK" {
			e.ObservationWindowCount++
		}
		at := c.Expected[i].BarStartAt
		end := c.Expected[j].EventTime
		d, _ := jlm07Elapsed(at, end)
		e.Windows = append(e.Windows, JLM08Window{kind, st, points[i], points[j], at, end, d, j - i + 1})
		i = j + 1
	}
	last := windowEnd
	br, initial, held, confirm, fail := -1, -1, -1, -1, -1
	previousConfirm, post, postHeld := -1, -1, -1
	var postMeasures []JLM08Measure
	// The first visible post-confirm cycle can already be in progress. Its
	// unknown onset must remain in the denominator even if a later cycle
	// has complete endpoints. A left-censored first RECONFIRMED label is
	// not a witnessed reconfirm event.
	leftPost := p.LeftCensored && (points[0].Phase == JLM08PostPullback || points[0].Phase == JLM08PostHeld || points[0].Phase == JLM08Reconfirmed)
	leftHeld := -1
	flushLeftPost := func(reconfirmed, through int, open bool) {
		if !leftPost {
			return
		}
		st := JLM08Left
		durStatus := JLM08Left
		if open && reconfirmed < 0 {
			st = JLM08Both
		}
		if open && leftHeld < 0 && points[0].Phase == JLM08PostPullback {
			durStatus = JLM08Both
		}
		postMeasures = append(postMeasures, jlm08Measure(jlm08Kinds[3], JLM08Left, points, -1, -1, -1))
		postMeasures = append(postMeasures, jlm08Measure(jlm08Kinds[4], durStatus, points, -1, leftHeld, through))
		postMeasures = append(postMeasures, jlm08Measure(jlm08Kinds[5], st, points, -1, reconfirmed, through))
		leftPost = false
	}
	if leftPost && points[0].Phase == JLM08Reconfirmed {
		flushLeftPost(-1, -1, false)
	}
	pendingPost := func(st string, end int) {
		if post < 0 {
			return
		}
		pd := JLM08Unknown
		if postHeld >= 0 {
			pd = JLM08Complete
		} else if st == JLM08Right {
			pd = JLM08Right
		} else if st == JLM08Failure {
			pd = JLM08Failure
		}
		through := end
		if postHeld >= 0 {
			through = -1
		}
		postMeasures = append(postMeasures, jlm08Measure(jlm08Kinds[4], pd, points, post, postHeld, through))
		postMeasures = append(postMeasures, jlm08Measure(jlm08Kinds[5], st, points, previousConfirm, -1, end))
		post = -1
		postHeld = -1
	}
	for i := 0; i <= last; i++ {
		x := points[i]
		// A first left-censored label or repeated label is not a witnessed onset.
		if (i == 0 && p.LeftCensored) || (i > 0 && x.Phase == points[i-1].Phase) {
			continue
		}
		switch x.Phase {
		case JLM08Breakout:
			br = i
		case JLM08InitialPullback:
			initial = i
		case JLM08Held:
			held = i
		case JLM08Confirmed:
			confirm = i
			previousConfirm = i
		case JLM08PostPullback:
			post = i
			st := JLM08Complete
			if previousConfirm < 0 {
				st = JLM08Left
			}
			postMeasures = append(postMeasures, jlm08Measure(jlm08Kinds[3], st, points, previousConfirm, post, -1))
		case JLM08PostHeld:
			if leftPost {
				leftHeld = i
			} else {
				postHeld = i
			}
		case JLM08Reconfirmed:
			flushLeftPost(i, -1, false)
			if post >= 0 {
				st := JLM08Complete
				if postHeld < 0 {
					st = JLM08Unknown
				}
				postMeasures = append(postMeasures, jlm08Measure(jlm08Kinds[4], st, points, post, postHeld, -1))
				st = JLM08Complete
				if previousConfirm < 0 {
					st = JLM08Left
				}
				postMeasures = append(postMeasures, jlm08Measure(jlm08Kinds[5], st, points, previousConfirm, i, -1))
				post = -1
				postHeld = -1
			}
			previousConfirm = i
		case JLM08Failed:
			flushLeftPost(-1, i, false)
			fail = i
			pendingPost(JLM08Failure, i)
		case JLM08Ended:
			flushLeftPost(-1, i, false)
			pendingPost(JLM08Failure, i)
		}
	}
	flushLeftPost(-1, last, e.RightCensored)
	if post >= 0 {
		pendingPost(JLM08Right, last)
	} else if e.RightCensored && previousConfirm >= 0 {
		postMeasures = append(postMeasures, jlm08Measure(jlm08Kinds[3], JLM08Right, points, previousConfirm, -1, last))
	}
	openStatus := JLM08Right
	if firstTerminal >= 0 {
		openStatus = JLM08Failure
	}
	endpoint := func(kind string, a, b int) JLM08Measure {
		st := JLM08Complete
		switch {
		case a < 0 && p.LeftCensored:
			st = JLM08Left
			if b < 0 && e.RightCensored {
				st = JLM08Both
			}
		case a < 0 && b < 0:
			st = JLM08NA
		case a < 0:
			st = JLM08Unknown
		case b < 0:
			st = openStatus
		}
		through := -1
		if b < 0 && a >= 0 {
			through = last
		}
		return jlm08Measure(kind, st, points, a, b, through)
	}
	e.Measures = append(e.Measures, endpoint(jlm08Kinds[0], br, confirm))
	wait := endpoint(jlm08Kinds[1], br, initial)
	if initial < 0 && held >= 0 && br >= 0 {
		wait.Status = JLM08Unknown
		wait.ObservedThrough = nil
	}
	e.Measures = append(e.Measures, wait, endpoint(jlm08Kinds[2], initial, held))
	if len(postMeasures) == 0 {
		st := JLM08NA
		if p.LeftCensored && (points[0].Phase == JLM08PostPullback || points[0].Phase == JLM08PostHeld || points[0].Phase == JLM08Reconfirmed) {
			st = JLM08Left
		}
		for _, kind := range jlm08Kinds[3:6] {
			e.Measures = append(e.Measures, JLM08Measure{Kind: kind, Status: st})
		}
	} else {
		for _, kind := range jlm08Kinds[3:6] {
			found := false
			for _, m := range postMeasures {
				if m.Kind == kind {
					e.Measures = append(e.Measures, m)
					found = true
				}
			}
			if !found {
				e.Measures = append(e.Measures, JLM08Measure{Kind: kind, Status: JLM08NA})
			}
		}
	}
	terminalBoundary := firstTerminal
	if p.LeftCensored && firstTerminal == 0 {
		terminalBoundary = -1
	}
	trend := endpoint(jlm08Kinds[6], confirm, terminalBoundary)
	if confirm < 0 && !p.LeftCensored {
		trend = JLM08Measure{Kind: jlm08Kinds[6], Status: JLM08NA}
	}
	e.Measures = append(e.Measures, trend)
	fs := JLM08NA
	if fail >= 0 && br >= 0 {
		fs = JLM08Complete
	} else if p.LeftCensored && (fail >= 0 || e.TerminalLabel == JLM08Failed) {
		fs = JLM08Left
	}
	e.Measures = append(e.Measures, jlm08Measure(jlm08Kinds[7], fs, points, br, fail, -1))
	e.Status = JLM08Complete
	e.Reason = "OBSERVED_LABEL_CHAIN"
	if p.LeftCensored && e.RightCensored {
		e.Status = JLM08Both
	} else if p.LeftCensored {
		e.Status = JLM08Left
	} else if e.RightCensored {
		e.Status = JLM08Right
	}
	if fail >= 0 {
		e.TerminalLabel = JLM08Failed
	}
	for _, m := range e.Measures {
		if m.Status == JLM08Unknown {
			e.Status = JLM08Unknown
			e.Reason = "INCOMPLETE_BOUNDARY_EVIDENCE"
			break
		}
	}
	return e
}

func jlm08Add(d *JLM08Distribution, status string, elapsed *time.Duration, bars *int) {
	d.Expected++
	switch status {
	case JLM08Complete:
		if elapsed == nil || bars == nil {
			d.Unknown++
			return
		}
		d.Complete++
		d.Elapsed = append(d.Elapsed, *elapsed)
		d.Bars = append(d.Bars, *bars)
	case JLM08Left:
		d.LeftCensored++
	case JLM08Right:
		d.RightCensored++
	case JLM08Both:
		d.BothCensored++
	case JLM08Failure:
		d.Failed++
	case JLM08NA:
		d.NotApplicable++
	default:
		d.Unknown++
	}
}

func JLM08Audit(p JLM08Plan, expectedPlanSHA string, rows []JLM08Row) (JLM08Report, error) {
	h, err := JLM08PlanSHA(p)
	if err != nil || h != expectedPlanSHA {
		return JLM08Report{}, fmt.Errorf("invalid or unbound JLM08 plan")
	}
	r := JLM08Report{PlanSHA256: h, ExpectedEpisodes: len(p.Episodes), Status: JLM08Unknown}
	if len(rows) > JLM08MaxRows {
		r.Reason = "ROW_LIMIT_EXCEEDED"
		r.UnknownEpisodes = r.ExpectedEpisodes
		return r, nil
	}
	by := map[string][]JLM08Row{}
	for _, e := range p.Episodes {
		by[e.Clock.WindowID] = nil
	}
	var priorEvent, priorObserved, priorAvailable time.Time
	for _, x := range rows {
		c := x.Clock.Clocks
		// Future receipts cannot alter an earlier historical report, even if
		// their identity or declared external phase is malformed.
		if jlm02UTC(c.AvailableAt) && c.AvailableAt.After(p.DecisionAt) {
			continue
		}
		if _, ok := by[x.Clock.WindowID]; !ok || x.SourceID != p.SourceID || x.SourceVersion != p.SourceVersion ||
			x.PhaseDefinitionID != p.PhaseDefinitionID || !KILDA13SHA(x.EvidenceSHA256) || !jlm08Phase(x.Phase) ||
			!jlm02UTC(c.EventTime) || !jlm02UTC(c.ObservedAt) || !jlm02UTC(c.AvailableAt) || !jlm02UTC(c.DecisionAt) {
			r.Reason = "INVALID_VISIBLE_ROW"
			r.UnknownEpisodes = r.ExpectedEpisodes
			return r, nil
		}
		if (!priorEvent.IsZero() && c.EventTime.Before(priorEvent)) || (!priorObserved.IsZero() && c.ObservedAt.Before(priorObserved)) || (!priorAvailable.IsZero() && c.AvailableAt.Before(priorAvailable)) {
			r.Reason = "VISIBLE_CLOCK_ROLLBACK"
			r.UnknownEpisodes = r.ExpectedEpisodes
			return r, nil
		}
		priorEvent = c.EventTime
		priorObserved = c.ObservedAt
		priorAvailable = c.AvailableAt
		by[x.Clock.WindowID] = append(by[x.Clock.WindowID], x)
	}
	md := map[string]*JLM08Distribution{}
	wd := map[string]*JLM08Distribution{}
	for _, kind := range jlm08Kinds {
		md[kind] = &JLM08Distribution{Kind: kind}
	}
	for _, kind := range []string{"NOT_CONFIRMED", "CONFIRMED_PULLBACK", "TREND_CONTINUATION", "CONFIRMATION_INVALIDATED", "TREND_ENDED"} {
		wd[kind] = &JLM08Distribution{Kind: kind}
	}
	for _, x := range p.Episodes {
		e := jlm08Episode(x, by[x.Clock.WindowID])
		r.Episodes = append(r.Episodes, e)
		if e.Status == JLM08Unknown {
			r.UnknownEpisodes++
		} else if e.Status == JLM08Complete {
			r.CompleteEpisodes++
		}
		if e.LeftCensored {
			r.LeftCensoredEpisodes++
		}
		if e.RightCensored {
			r.RightCensoredEpisodes++
		}
		if e.TerminalLabel == JLM08Failed {
			r.FailedEpisodes++
		}
		r.ObservationWindowCount += e.ObservationWindowCount
		for _, m := range e.Measures {
			jlm08Add(md[m.Kind], m.Status, m.Elapsed, m.Bars)
		}
		for _, w := range e.Windows {
			d := w.Elapsed
			b := w.Bars
			jlm08Add(wd[w.Kind], w.Status, &d, &b)
		}
	}
	for _, dest := range []struct {
		src map[string]*JLM08Distribution
		dst *[]JLM08Distribution
	}{{md, &r.Measures}, {wd, &r.WindowLengths}} {
		keys := make([]string, 0, len(dest.src))
		for k := range dest.src {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			d := dest.src[k]
			sort.Slice(d.Elapsed, func(i, j int) bool { return d.Elapsed[i] < d.Elapsed[j] })
			sort.Ints(d.Bars)
			*dest.dst = append(*dest.dst, *d)
		}
	}
	r.Status = JLM08Complete
	r.Reason = "DESCRIPTIVE_CALLER_LABELS_ONLY"
	if r.UnknownEpisodes > 0 {
		r.Status = JLM08Unknown
		r.Reason = "INCOMPLETE_EPISODES"
	}
	return r, nil
}
