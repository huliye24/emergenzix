package historical

import (
	"sort"
	"time"
)

// T331.3 is an adapter over JLM1501 and the accepted JLM07 clock primitives.
// It diagnoses caller-supplied metadata only; it does not read clocks, infer a
// market direction, schedule updates, or reuse a previous output.
const (
	JLM1502Fresh   = "FRESH"
	JLM1502Delayed = "DELAYED"
	JLM1502Stale   = "STALE"
	JLM1502Unknown = "UNKNOWN"
)

type JLM1502ChannelRequirement struct {
	ID string
	// Independent frozen roster, not inferred from the observed envelope.
	RequiredEvidenceIDs []string
}

type JLM1502Policy struct {
	Now              time.Time
	MaxEventAge      time.Duration
	MaxDeliveryDelay time.Duration
	ExpectedChannels []JLM1502ChannelRequirement
}

// EventAge is Now minus the event; DeliveryDelay is first availability minus
// the same event (end-to-end delivery, not age). PublicationDelay on the
// envelope is availability minus computation. Nil durations mean unknown;
// exact zero is represented by a nonnil pointer. Equal to a limit is allowed.
type JLM1502Timing struct {
	EventAge         *time.Duration `json:"event_age_ns"`
	DeliveryDelay    *time.Duration `json:"delivery_delay_ns"`
	PublicationDelay *time.Duration `json:"publication_delay_ns"`
}

type JLM1502ChannelHealth struct {
	ID               string        `json:"id"`
	Status           string        `json:"status"`
	Reason           string        `json:"reason"`
	Timing           JLM1502Timing `json:"timing"`
	ExpectedEvidence int           `json:"expected_evidence"`
	ObservedEvidence int           `json:"observed_evidence"`
	// Only a FRESH channel with independently sufficient evidence keeps its
	// caller-supplied descriptive state. No direction is inferred here.
	CurrentStatus *JLM01Status `json:"current_status"`
}

type JLM1502Result struct {
	Status         string                 `json:"status"`
	Reason         string                 `json:"reason"`
	EnvelopeStatus string                 `json:"envelope_status"`
	Timing         JLM1502Timing          `json:"timing"`
	Channels       []JLM1502ChannelHealth `json:"channels"`
}

func jlm1502Policy(p JLM1502Policy) ([]JLM1502ChannelRequirement, bool) {
	if !jlm01UTC(p.Now) || p.MaxEventAge <= 0 || p.MaxDeliveryDelay <= 0 || len(p.ExpectedChannels) == 0 || len(p.ExpectedChannels) > JLM1501MaxEntries {
		return nil, false
	}
	seen := map[string]bool{}
	for _, c := range p.ExpectedChannels {
		if !jlm01Identifier(c.ID) || seen[c.ID] || len(c.RequiredEvidenceIDs) == 0 || len(c.RequiredEvidenceIDs) > JLM1501MaxEntries {
			return nil, false
		}
		seen[c.ID] = true
		refs := map[string]bool{}
		for _, id := range c.RequiredEvidenceIDs {
			if !jlm01Identifier(id) || refs[id] {
				return nil, false
			}
			refs[id] = true
		}
	}
	r := append([]JLM1502ChannelRequirement(nil), p.ExpectedChannels...)
	sort.Slice(r, func(i, j int) bool { return r[i].ID < r[j].ID })
	return r, true
}

// Priority is UNKNOWN (missing/malformed/late evidence), then STALE, then
// DELAYED, then FRESH. This keeps a late arrival distinct from source age.
func jlm1502Rank(s string) int {
	switch s {
	case JLM1502Fresh:
		return 0
	case JLM1502Delayed:
		return 1
	case JLM1502Stale:
		return 2
	default:
		return 3
	}
}
func jlm1502ClockReason(event, observed, available, decision, now time.Time) string {
	if now.IsZero() {
		return "MISSING_CLOCK"
	}
	switch s := JLM07ClockStatus(JLM07Clocks{Unit: JLM07UTCInstant, EventTime: event, ObservedAt: observed, AvailableAt: available, DecisionAt: decision}); s {
	case JLM07Visible:
	case JLM07Late:
		return "LATE_AFTER_DECISION"
	default:
		return s
	}
	if decision.After(now) {
		return "FUTURE_CLOCK"
	}
	return ""
}
func jlm1502Measure(event, available, now time.Time, p JLM1502Policy) (JLM1502Timing, string, string) {
	age, aok := jlm07Elapsed(event, now)
	delay, dok := jlm07Elapsed(event, available)
	if !aok || !dok {
		return JLM1502Timing{}, JLM1502Unknown, "UNREPRESENTABLE_DURATION"
	}
	t := JLM1502Timing{EventAge: &age, DeliveryDelay: &delay}
	if age > p.MaxEventAge {
		return t, JLM1502Stale, "EVENT_AGE_EXCEEDED"
	}
	if delay > p.MaxDeliveryDelay {
		return t, JLM1502Delayed, "DELIVERY_DELAY_EXCEEDED"
	}
	return t, JLM1502Fresh, "WITHIN_LIMITS"
}
func jlm1502EvidenceTiming(refs []JLM1501EvidenceRef, p JLM1502Policy) (JLM1502Timing, string, string) {
	if len(refs) == 0 {
		return JLM1502Timing{}, JLM1502Unknown, "MISSING_REQUIRED_EVIDENCE"
	}
	var age, delay time.Duration
	for _, r := range refs {
		t, s, reason := jlm1502Measure(r.EventAt, r.AvailableAt, p.Now, p)
		if s == JLM1502Unknown {
			return JLM1502Timing{}, s, reason
		}
		if *t.EventAge > age {
			age = *t.EventAge
		}
		if *t.DeliveryDelay > delay {
			delay = *t.DeliveryDelay
		}
	}
	// Independent maxima: do not attribute one source's age to another's
	// delivery latency or select a direction according to either.
	t := JLM1502Timing{EventAge: &age, DeliveryDelay: &delay}
	if age > p.MaxEventAge {
		return t, JLM1502Stale, "EVIDENCE_EVENT_AGE_EXCEEDED"
	}
	if delay > p.MaxDeliveryDelay {
		return t, JLM1502Delayed, "EVIDENCE_DELIVERY_DELAY_EXCEEDED"
	}
	return t, JLM1502Fresh, "WITHIN_LIMITS"
}

// Evaluate verifies output PIT and frozen required channel evidence. A PARTIAL
// envelope or missing expected channel means no complete envelope-level health;
// another independently sufficient FRESH channel can still retain its own
// descriptive status. CONFLICT is preserved, never resolved by this adapter.
func JLM1502Evaluate(e *JLM1501Envelope, p JLM1502Policy) JLM1502Result {
	out := JLM1502Result{Status: JLM1502Unknown, Reason: "INVALID_POLICY", Channels: []JLM1502ChannelHealth{}}
	requirements, ok := jlm1502Policy(p)
	if !ok {
		return out
	}
	for _, r := range requirements {
		out.Channels = append(out.Channels, JLM1502ChannelHealth{ID: r.ID, Status: JLM1502Unknown, Reason: "MISSING_ENVELOPE", ExpectedEvidence: len(r.RequiredEvidenceIDs)})
	}
	fail := func(reason string) JLM1502Result {
		out.Status = JLM1502Unknown
		out.Reason = reason
		for i := range out.Channels {
			out.Channels[i].Status = JLM1502Unknown
			out.Channels[i].Reason = reason
			out.Channels[i].CurrentStatus = nil
		}
		return out
	}
	if e == nil {
		return fail("MISSING_ENVELOPE")
	}
	if reason := jlm1502ClockReason(e.EventAt, e.ObservedAt, e.AvailableAt, e.DecisionAt, p.Now); reason != "" {
		return fail(reason)
	}
	if e.AsOf.IsZero() || e.ComputedAt.IsZero() {
		return fail("MISSING_CLOCK")
	}
	if !jlm01UTC(e.AsOf) || !jlm01UTC(e.ComputedAt) {
		return fail("INVALID_CLOCK_ZONE")
	}
	if e.ObservedAt.After(e.AsOf) || e.AsOf.After(e.ComputedAt) || e.ComputedAt.After(e.AvailableAt) {
		return fail("INVALID_CLOCK_ORDER")
	}
	// Validate the entire accepted envelope contract before any channel is
	// exposed. Invalid metadata cannot produce a current valid state.
	if len(e.EvidenceRefs) > JLM1501MaxEntries {
		return fail("INVALID_ENVELOPE")
	}
	// Stable order makes even competing invalid-clock diagnostics canonical.
	evidenceIDs := map[string]bool{}
	for _, r := range e.EvidenceRefs {
		if !jlm01Identifier(r.ID) || evidenceIDs[r.ID] {
			return fail("INVALID_ENVELOPE")
		}
		evidenceIDs[r.ID] = true
	}
	orderedEvidence := append([]JLM1501EvidenceRef(nil), e.EvidenceRefs...)
	sort.Slice(orderedEvidence, func(i, j int) bool { return orderedEvidence[i].ID < orderedEvidence[j].ID })
	for _, r := range orderedEvidence {
		status := JLM07ClockStatus(JLM07Clocks{Unit: JLM07UTCInstant, EventTime: r.EventAt, ObservedAt: r.ObservedAt, AvailableAt: r.AvailableAt, DecisionAt: e.AsOf})
		switch status {
		case JLM07Visible:
		case JLM07Late:
			return fail("LATE_EVIDENCE_ASOF")
		default:
			return fail("EVIDENCE_" + status)
		}
	}
	if JLM1501Validate(*e) != nil {
		return fail("INVALID_ENVELOPE")
	}
	out.EnvelopeStatus = e.Status
	timing, global, reason := jlm1502Measure(e.EventAt, e.AvailableAt, p.Now, p)
	out.Timing = timing
	if global == JLM1502Unknown {
		return fail(reason)
	}
	pub, pok := jlm07Elapsed(e.ComputedAt, e.AvailableAt)
	if !pok {
		return fail("UNREPRESENTABLE_DURATION")
	}
	out.Timing.PublicationDelay = &pub
	out.Status = global
	out.Reason = reason

	expected := map[string]bool{}
	for _, r := range requirements {
		expected[r.ID] = true
	}
	channels := map[string]JLM1501Channel{}
	for _, c := range e.Channels {
		if !expected[c.ID] {
			return fail("UNEXPECTED_CHANNEL")
		}
		channels[c.ID] = c
	}
	refs := map[string]JLM1501EvidenceRef{}
	for _, r := range e.EvidenceRefs {
		refs[r.ID] = r
	}
	// Whole-envelope negative statuses suppress every descriptive state. A
	// partial or conflicting summary is not itself evidence of a side.
	switch e.Status {
	case "UNKNOWN", "MISSING", "INVALID":
		return fail("ENVELOPE_" + e.Status)
	case "STALE":
		global = JLM1502Stale
		reason = "ENVELOPE_STALE"
		out.Status = global
		out.Reason = reason
	}

	for i, r := range requirements {
		h := &out.Channels[i]
		c, exists := channels[r.ID]
		h.Reason = "MISSING_CHANNEL"
		if exists {
			supplied := map[string]bool{}
			for _, id := range c.EvidenceIDs {
				supplied[id] = true
			}
			for _, id := range r.RequiredEvidenceIDs {
				if supplied[id] {
					h.ObservedEvidence++
				}
			}
			switch {
			case c.Status == JLM01Unknown:
				h.Reason = "CHANNEL_UNKNOWN"
			case h.ObservedEvidence != h.ExpectedEvidence:
				h.Reason = "MISSING_REQUIRED_EVIDENCE"
			default:
				evidence := make([]JLM1501EvidenceRef, 0, len(c.EvidenceIDs))
				for _, id := range c.EvidenceIDs {
					evidence = append(evidence, refs[id])
				}
				h.Timing, h.Status, h.Reason = jlm1502EvidenceTiming(evidence, p)
				if jlm1502Rank(global) > jlm1502Rank(h.Status) {
					h.Status = global
					h.Reason = reason
				}
				if h.Status == JLM1502Fresh {
					v := c.Status
					h.CurrentStatus = &v
				}
			}
		}
		if jlm1502Rank(h.Status) > jlm1502Rank(out.Status) {
			out.Status = h.Status
			out.Reason = h.Reason
		}
	}
	// Metrics are not emitted and cannot alter individual channel health.
	// Their declared status and point-in-time evidence still count toward
	// overall envelope health. Evaluate a canonical copied metric roster.
	metrics := append([]JLM1501Metric(nil), e.Metrics...)
	sort.Slice(metrics, func(i, j int) bool { return metrics[i].ID < metrics[j].ID })
	for _, m := range metrics {
		var status, reason string
		switch m.Status {
		case "KNOWN":
			evidence := make([]JLM1501EvidenceRef, 0, len(m.EvidenceIDs))
			for _, id := range m.EvidenceIDs {
				evidence = append(evidence, refs[id])
			}
			_, status, reason = jlm1502EvidenceTiming(evidence, p)
			reason = "METRIC_" + reason
		case "STALE":
			status, reason = JLM1502Stale, "METRIC_STATUS_STALE"
		default:
			status, reason = JLM1502Unknown, "METRIC_STATUS_"+m.Status
		}
		if jlm1502Rank(status) > jlm1502Rank(out.Status) {
			out.Status = status
			out.Reason = reason
		}
	}
	if e.Status == "PARTIAL" && jlm1502Rank(out.Status) < jlm1502Rank(JLM1502Unknown) {
		out.Status = JLM1502Unknown
		out.Reason = "ENVELOPE_PARTIAL"
	}
	return out
}
