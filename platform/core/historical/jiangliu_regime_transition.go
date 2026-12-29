package historical

import (
	"fmt"
	"time"
)

// JLM05Schema identifies the mapping below, not a market model or a trading
// rule. JLM01 supplies independently measured channel states. JLM1503 owns
// channel timelines; JLM05 combines only their descriptive context.
const JLM05Schema = "jiangliu-regime-transition-v1"
const JLM05MaxSlots = 4096
const JLM05MaxRows = 2 * JLM05MaxSlots

type JLM05Context string

const (
	JLM05Bull       JLM05Context = "BULL_DOMINANT"
	JLM05Bear       JLM05Context = "BEAR_DOMINANT"
	JLM05Mixed      JLM05Context = "MIXED"
	JLM05Transition JLM05Context = "TRANSITION"
	JLM05Range      JLM05Context = "RANGE"
	JLM05Unknown    JLM05Context = "UNKNOWN"
)

// The inclusive grid starts at StartAt, with Slots evenly spaced bar closes.
// Only grid closes <= Cutoff are due. MaxAge bounds both event-to-decision
// latency and the final context's age at Cutoff. Each JLM01 source
// MaxAge additionally constrains its own decision and is an upper bound on
// how long the latest snapshot can support the current context. ConfirmationBars is the
// caller's fixed consecutive-observation hysteresis, not a fitted parameter.
type JLM05Plan struct {
	Schema, ID, Symbol, Timeframe, DataID, FeatureSetID, FeatureVersion string
	// Distinct caller-frozen producer/proxy identities from JLM01. This does
	// not attest that any empirical evidence has been independently verified.
	BullProxyID, BearProxyID  string
	FrozenAt, StartAt, Cutoff time.Time
	Step, MaxAge              time.Duration
	Slots, ConfirmationBars   int
}

type JLM05Report struct {
	PlanSHA256                                                        string
	Context, RawContext                                               JLM05Context
	Reason                                                            string
	Expected, Due, NotDue, Observed, Missing, Unknown, Invalid, Stale int
	BullKnown, BearKnown                                              int
	Conflict                                                          bool
	Consecutive                                                       int
	LatestBarClose                                                    time.Time
	LatestSnapshotSHA256                                              string
}

func jlm05UTC(t time.Time) bool { return jlm02UTC(t) }

func JLM05PlanSHA(p JLM05Plan) (string, error) {
	if p.Schema != JLM05Schema || p.Step <= 0 || p.MaxAge <= 0 ||
		p.Slots < 1 || p.Slots > JLM05MaxSlots ||
		p.ConfirmationBars < 1 || p.ConfirmationBars > p.Slots || p.BullProxyID == p.BearProxyID ||
		!jlm05UTC(p.FrozenAt) || !jlm05UTC(p.StartAt) || !jlm05UTC(p.Cutoff) ||
		p.FrozenAt.After(p.StartAt) || p.Cutoff.Before(p.FrozenAt) {
		return "", fmt.Errorf("invalid regime plan")
	}
	for _, id := range []string{p.ID, p.Symbol, p.Timeframe, p.DataID, p.FeatureSetID, p.FeatureVersion, p.BullProxyID, p.BearProxyID} {
		if !jlm01Identifier(id) {
			return "", fmt.Errorf("invalid regime identity")
		}
	}
	if p.Slots > 1 && p.Step > time.Duration((1<<63-1)/int64(p.Slots-1)) {
		return "", fmt.Errorf("regime grid overflow")
	}
	if !jlm05UTC(p.StartAt.Add(time.Duration(p.Slots-1) * p.Step)) {
		return "", fmt.Errorf("regime grid outside clock domain")
	}
	return jlm07Hash(JLM05Schema, p)
}

func jlm05Identity(p JLM05Plan, t time.Time) JLM01Identity {
	return JLM01Identity{Symbol: p.Symbol, Timeframe: p.Timeframe, BarCloseAt: t, DataID: p.DataID, FeatureSetID: p.FeatureSetID, FeatureVersion: p.FeatureVersion}
}

func jlm05Known(c JLM01Channel) bool {
	return c.Status != JLM01Unknown && c.Coverage.Expected > 0 && c.Coverage.Observed == c.Coverage.Expected
}

func jlm05Raw(bull, bear JLM01Channel) JLM05Context {
	if !jlm05Known(bull) || !jlm05Known(bear) {
		return JLM05Unknown
	}
	if bull.Status == JLM01Confirmed && bear.Status == JLM01Confirmed {
		return JLM05Mixed
	}
	if bull.Status == JLM01Candidate || bear.Status == JLM01Candidate {
		return JLM05Transition
	}
	if bull.Status == JLM01Confirmed {
		return JLM05Bull
	}
	if bear.Status == JLM01Confirmed {
		return JLM05Bear
	}
	// Both are independently observed, non-candidate, non-confirmed states.
	// RANGE means only absence of either confirmed side, not a price shape.
	return JLM05Range
}

// JLM05Audit consumes already supplied JLM01 states without recomputing any
// proxy. Future decisions are excluded before inspecting identity/content or
// order. A visible malformed row (including a future bar with a visible
// decision), duplicate, off-grid row or reversed order invalidates the
// result rather than silently selecting a favorable row. Missing slots break
// consecutive confirmation. MIXED and UNKNOWN are immediate, never delayed
// by hysteresis; a pending stable state is reported as TRANSITION, not the
// previous dominant state.
func JLM05Audit(p JLM05Plan, expectedPlanSHA string, rows []JLM01Snapshot) (JLM05Report, error) {
	h, err := JLM05PlanSHA(p)
	if err != nil || h != expectedPlanSHA {
		return JLM05Report{}, fmt.Errorf("invalid or unbound regime plan")
	}
	r := JLM05Report{PlanSHA256: h, Context: JLM05Unknown, RawContext: JLM05Unknown, Reason: "NO_DUE_SLOT", Expected: p.Slots}
	grid := make(map[time.Time]int, p.Slots)
	times := make([]time.Time, 0, p.Slots)
	for i := 0; i < p.Slots; i++ {
		t := p.StartAt.Add(time.Duration(i) * p.Step)
		if t.After(p.Cutoff) {
			break
		}
		grid[t] = i
		times = append(times, t)
	}
	r.Due = len(times)
	r.NotDue = p.Slots - r.Due
	// Bound transport independently of due slots; over-cap envelopes are not
	// sampled or partially counted. Within the cap future rows remain invisible.
	if len(rows) > JLM05MaxRows {
		r.Reason = "ROW_LIMIT_EXCEEDED"
		return r, nil
	}
	bySlot := make(map[int]JLM01Snapshot, r.Due)
	last := -1
	var lastDecision time.Time
	for _, s := range rows {
		if jlm05UTC(s.DecisionAt) && s.DecisionAt.After(p.Cutoff) {
			continue
		}
		i, ok := grid[s.Identity.BarCloseAt]
		if !ok || i <= last || (!lastDecision.IsZero() && s.DecisionAt.Before(lastDecision)) ||
			!jlm01IdentityEqual(s.Identity, jlm05Identity(p, s.Identity.BarCloseAt)) ||
			!jlm05UTC(s.DecisionAt) || !jlm05UTC(s.Identity.BarCloseAt) {
			r.Invalid++
			r.Reason = "INVALID_VISIBLE_ORDER_OR_IDENTITY"
			r.Observed = len(bySlot)
			r.Missing = r.Due - r.Observed
			return r, nil
		}
		last = i
		lastDecision = s.DecisionAt
		bySlot[i] = s
	}
	var pending JLM05Context
	contextMaxAge := p.MaxAge
	for i, t := range times {
		contextMaxAge = p.MaxAge
		r.LatestBarClose = t
		r.LatestSnapshotSHA256 = ""
		r.RawContext = JLM05Unknown
		r.Context = JLM05Unknown
		r.Conflict = false
		r.Reason = "MISSING_SLOT"
		s, ok := bySlot[i]
		if !ok {
			r.Missing++
			pending = ""
			r.Consecutive = 0
			continue
		}
		r.Observed++
		if JLM01Validate(s) != nil || s.Bull.ProxyID != p.BullProxyID || s.Bear.ProxyID != p.BearProxyID || (i > 0 && s.PreviousBarClose != nil && !s.PreviousBarClose.Equal(times[i-1])) ||
			(s.Bull.AvailableAt != nil && !jlm05UTC(*s.Bull.AvailableAt)) ||
			(s.Bear.AvailableAt != nil && !jlm05UTC(*s.Bear.AvailableAt)) {
			r.Invalid++
			r.Reason = "INVALID_SNAPSHOT"
			pending = ""
			r.Consecutive = 0
			continue
		}
		hash, hashErr := jlm07Hash(JLM01Schema, s)
		if hashErr != nil {
			return JLM05Report{}, hashErr
		}
		r.LatestSnapshotSHA256 = hash
		if s.MaxAge < contextMaxAge {
			contextMaxAge = s.MaxAge
		}
		elapsed, valid := jlm07Elapsed(t, s.DecisionAt)
		if !valid || elapsed > p.MaxAge {
			r.Stale++
			r.Reason = "STALE_SNAPSHOT"
			pending = ""
			r.Consecutive = 0
			continue
		}
		if jlm05Known(s.Bull) {
			r.BullKnown++
		}
		if jlm05Known(s.Bear) {
			r.BearKnown++
		}
		r.RawContext = jlm05Raw(s.Bull, s.Bear)
		switch r.RawContext {
		case JLM05Unknown:
			r.Unknown++
			r.Reason = "UNKNOWN_OR_INCOMPLETE_CHANNEL"
			pending = ""
			r.Consecutive = 0
		case JLM05Mixed:
			r.Context = JLM05Mixed
			r.Conflict = true
			r.Reason = "BOTH_CONFIRMED"
			pending = ""
			r.Consecutive = 0
		case JLM05Transition:
			r.Context = JLM05Transition
			r.Reason = "CANDIDATE_CHANNEL"
			pending = ""
			r.Consecutive = 0
		default:
			if pending != r.RawContext {
				pending = r.RawContext
				r.Consecutive = 1
			} else {
				r.Consecutive++
			}
			r.Context = JLM05Transition
			r.Reason = "AWAITING_CONSECUTIVE_CONFIRMATION"
			if r.Consecutive >= p.ConfirmationBars {
				r.Context = r.RawContext
				r.Reason = "CONSECUTIVE_CONFIRMED_CONTEXT"
			}
		}
	}
	// A malformed visible snapshot anywhere fails the entire replay closed,
	// regardless of subsequent apparently valid states.
	if r.Invalid > 0 {
		r.Context, r.RawContext = JLM05Unknown, JLM05Unknown
		r.Conflict = false
		r.Consecutive = 0
		r.Reason = "INVALID_VISIBLE_SNAPSHOT"
		return r, nil
	}
	if r.Due > 0 {
		age, valid := jlm07Elapsed(r.LatestBarClose, p.Cutoff)
		if !valid || age > contextMaxAge {
			r.Context, r.RawContext = JLM05Unknown, JLM05Unknown
			r.Conflict = false
			r.Consecutive = 0
			r.Reason = "EXPIRED_CONTEXT"
		}
	}
	return r, nil
}
