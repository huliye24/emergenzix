package historical

import (
	"encoding/json"
	"reflect"
	"testing"
	"time"
)

func jlm1502Fixture() (JLM1501Envelope, JLM1502Policy) {
	e := jlm1501Fixture()
	p := JLM1502Policy{Now: e.DecisionAt, MaxEventAge: 5 * time.Second, MaxDeliveryDelay: 4 * time.Second,
		ExpectedChannels: []JLM1502ChannelRequirement{{ID: "bull", RequiredEvidenceIDs: []string{"e1"}}, {ID: "bear", RequiredEvidenceIDs: []string{"e2"}}}}
	return e, p
}
func jlm1502Channel(r JLM1502Result, id string) JLM1502ChannelHealth {
	for _, c := range r.Channels {
		if c.ID == id {
			return c
		}
	}
	return JLM1502ChannelHealth{}
}
func jlm1502NoCurrent(t *testing.T, r JLM1502Result) {
	t.Helper()
	for _, c := range r.Channels {
		if c.CurrentStatus != nil {
			t.Fatalf("nonfresh channel remained current: %+v", c)
		}
	}
}

func TestJLM1502FreshAndTimingBoundaries(t *testing.T) {
	e, p := jlm1502Fixture()
	r := JLM1502Evaluate(&e, p)
	if r.Status != JLM1502Fresh || r.Reason != "WITHIN_LIMITS" || *r.Timing.EventAge != 5*time.Second || *r.Timing.DeliveryDelay != 4*time.Second || *r.Timing.PublicationDelay != time.Second {
		t.Fatalf("inclusive boundary: %+v", r)
	}
	if *jlm1502Channel(r, "bull").CurrentStatus != JLM01Confirmed || *jlm1502Channel(r, "bear").CurrentStatus != JLM01Observe {
		t.Fatal("caller states not preserved")
	}
	p.MaxEventAge = 10 * time.Second
	r = JLM1502Evaluate(&e, p)
	if r.Status != JLM1502Fresh {
		t.Fatal("mild nonzero delay within limits")
	}
	p.MaxDeliveryDelay = 4*time.Second - time.Nanosecond
	r = JLM1502Evaluate(&e, p)
	if r.Status != JLM1502Delayed || r.Reason != "DELIVERY_DELAY_EXCEEDED" {
		t.Fatalf("delivery edge: %+v", r)
	}
	jlm1502NoCurrent(t, r)
	p.MaxEventAge = 5*time.Second - time.Nanosecond
	r = JLM1502Evaluate(&e, p)
	if r.Status != JLM1502Stale || r.Reason != "EVENT_AGE_EXCEEDED" {
		t.Fatalf("stale takes priority: %+v", r)
	}
	jlm1502NoCurrent(t, r)
	e, p = jlm1502Fixture()
	p.Now = p.Now.Add(time.Nanosecond)
	r = JLM1502Evaluate(&e, p)
	if r.Status != JLM1502Stale || *r.Timing.EventAge != 5*time.Second+time.Nanosecond {
		t.Fatal("old output cannot remain fresh")
	}
	jlm1502NoCurrent(t, r)
	// Real zero duration, not nil or unknown.
	e, p = jlm1502Fixture()
	e.EventAt = e.AsOf
	e.ObservedAt = e.AsOf
	e.ComputedAt = e.AsOf
	e.AvailableAt = e.AsOf
	e.DecisionAt = e.AsOf
	p.Now = e.AsOf
	r = JLM1502Evaluate(&e, p)
	if r.Status != JLM1502Fresh || r.Timing.EventAge == nil || *r.Timing.EventAge != 0 || r.Timing.DeliveryDelay == nil || *r.Timing.DeliveryDelay != 0 {
		t.Fatal("real zero duration lost")
	}
}

func TestJLM1502BadClocksAndEvidence(t *testing.T) {
	for _, c := range []struct {
		name, reason string
		edit         func(*JLM1501Envelope, *JLM1502Policy)
	}{
		{"future", "FUTURE_CLOCK", func(e *JLM1501Envelope, p *JLM1502Policy) { p.Now = e.DecisionAt.Add(-time.Nanosecond) }},
		{"late", "LATE_AFTER_DECISION", func(e *JLM1501Envelope, p *JLM1502Policy) {
			e.AvailableAt = e.DecisionAt.Add(time.Nanosecond)
			p.Now = e.AvailableAt
		}},
		{"out-of-order", "INVALID_CLOCK_ORDER", func(e *JLM1501Envelope, p *JLM1502Policy) { e.ObservedAt = e.EventAt.Add(-time.Nanosecond) }},
		{"asof-after-computed", "INVALID_CLOCK_ORDER", func(e *JLM1501Envelope, p *JLM1502Policy) { e.AsOf = e.ComputedAt.Add(time.Nanosecond) }},
		{"missing", "MISSING_CLOCK", func(e *JLM1501Envelope, p *JLM1502Policy) { e.ComputedAt = time.Time{} }},
		{"zone", "INVALID_CLOCK_ZONE", func(e *JLM1501Envelope, p *JLM1502Policy) {
			e.AvailableAt = e.AvailableAt.In(time.FixedZone("other", 0))
		}},
		{"bad hash", "INVALID_ENVELOPE", func(e *JLM1501Envelope, p *JLM1502Policy) { e.PayloadSHA256 = "" }},
		{"late evidence", "LATE_EVIDENCE_ASOF", func(e *JLM1501Envelope, p *JLM1502Policy) {
			e.EvidenceRefs[0].AvailableAt = e.AsOf.Add(time.Nanosecond)
		}},
		{"missing evidence clock", "EVIDENCE_MISSING_CLOCK", func(e *JLM1501Envelope, p *JLM1502Policy) { e.EvidenceRefs[0].EventAt = time.Time{} }},
		{"overflow", "UNREPRESENTABLE_DURATION", func(e *JLM1501Envelope, p *JLM1502Policy) { p.Now = time.Date(9999, 1, 1, 0, 0, 0, 0, time.UTC) }},
		{"unknown", "ENVELOPE_UNKNOWN", func(e *JLM1501Envelope, p *JLM1502Policy) { e.Status = "UNKNOWN"; e.Reason = "not enough" }},
		{"invalid policy", "INVALID_POLICY", func(e *JLM1501Envelope, p *JLM1502Policy) { p.MaxDeliveryDelay = 0 }},
		{"missing roster", "INVALID_POLICY", func(e *JLM1501Envelope, p *JLM1502Policy) { p.ExpectedChannels = nil }},
	} {
		t.Run(c.name, func(t *testing.T) {
			e, p := jlm1502Fixture()
			c.edit(&e, &p)
			r := JLM1502Evaluate(&e, p)
			if r.Status != JLM1502Unknown || r.Reason != c.reason {
				t.Fatalf("got %+v want %s", r, c.reason)
			}
			jlm1502NoCurrent(t, r)
		})
	}
	_, p := jlm1502Fixture()
	r := JLM1502Evaluate(nil, p)
	if r.Status != JLM1502Unknown || r.Reason != "MISSING_ENVELOPE" || r.Timing.EventAge != nil || len(r.Channels) != 2 {
		t.Fatal("nil envelope")
	}
}

func TestJLM1502IndependentChannels(t *testing.T) {
	e, p := jlm1502Fixture()
	e.Channels = e.Channels[:1]
	r := JLM1502Evaluate(&e, p)
	bull, bear := jlm1502Channel(r, "bull"), jlm1502Channel(r, "bear")
	if r.Status != JLM1502Unknown || bull.Status != JLM1502Fresh || bull.CurrentStatus == nil || bear.Status != JLM1502Unknown || bear.Reason != "MISSING_CHANNEL" || bear.CurrentStatus != nil || bear.ObservedEvidence != 0 {
		t.Fatalf("one side missing: %+v", r)
	}
	e.Channels = nil
	e.Status = "UNKNOWN"
	e.Reason = "missing"
	r = JLM1502Evaluate(&e, p)
	if r.Status != JLM1502Unknown || len(r.Channels) != 2 {
		t.Fatal("both missing")
	}
	jlm1502NoCurrent(t, r)

	e, p = jlm1502Fixture()
	e.Status = "PARTIAL"
	e.Reason = "one missing"
	e.Channels[1].Status = JLM01Unknown
	e.Channels[1].Reason = "missing"
	e.Channels[1].EvidenceIDs = nil
	r = JLM1502Evaluate(&e, p)
	bull, bear = jlm1502Channel(r, "bull"), jlm1502Channel(r, "bear")
	if bull.Status != JLM1502Fresh || bull.CurrentStatus == nil || bear.Reason != "CHANNEL_UNKNOWN" || bear.CurrentStatus != nil || r.Status != JLM1502Unknown {
		t.Fatalf("partial: %+v", r)
	}

	e, p = jlm1502Fixture()
	p.ExpectedChannels[0].RequiredEvidenceIDs = []string{"e1", "e2"}
	r = JLM1502Evaluate(&e, p)
	bull, bear = jlm1502Channel(r, "bull"), jlm1502Channel(r, "bear")
	if bull.Reason != "MISSING_REQUIRED_EVIDENCE" || bull.ObservedEvidence != 1 || bull.ExpectedEvidence != 2 || bull.CurrentStatus != nil || bear.Status != JLM1502Fresh || bear.CurrentStatus == nil {
		t.Fatalf("missing expected evidence: %+v", r)
	}

	e, p = jlm1502Fixture()
	e.EvidenceRefs[0].EventAt = e.EventAt.Add(-10 * time.Second)
	e.EvidenceRefs[0].ObservedAt = e.EvidenceRefs[0].EventAt
	e.EvidenceRefs[0].AvailableAt = e.EvidenceRefs[0].EventAt
	r = JLM1502Evaluate(&e, p)
	bull, bear = jlm1502Channel(r, "bull"), jlm1502Channel(r, "bear")
	if bull.Status != JLM1502Stale || bull.CurrentStatus != nil || bear.Status != JLM1502Fresh || bear.CurrentStatus == nil {
		t.Fatalf("independent stale: %+v", r)
	}

	e, p = jlm1502Fixture()
	p.MaxEventAge = 30 * time.Second
	e.EvidenceRefs[0].EventAt = e.EventAt.Add(-10 * time.Second)
	r = JLM1502Evaluate(&e, p)
	bull, bear = jlm1502Channel(r, "bull"), jlm1502Channel(r, "bear")
	if bull.Status != JLM1502Delayed || bull.CurrentStatus != nil || bear.Status != JLM1502Fresh {
		t.Fatalf("independent delayed: %+v", r)
	}

	e, p = jlm1502Fixture()
	e.Status = "CONFLICT"
	e.Reason = "both confirmed"
	e.Channels[1].Status = JLM01Confirmed
	r = JLM1502Evaluate(&e, p)
	if r.EnvelopeStatus != "CONFLICT" || r.Status != JLM1502Fresh || *jlm1502Channel(r, "bull").CurrentStatus != JLM01Confirmed || *jlm1502Channel(r, "bear").CurrentStatus != JLM01Confirmed {
		t.Fatal("conflict incorrectly resolved")
	}
}

func TestJLM1502DeterminismAndNoMutation(t *testing.T) {
	e, p := jlm1502Fixture()
	a, err := json.Marshal(JLM1502Evaluate(&e, p))
	if err != nil {
		t.Fatal(err)
	}
	before, err := JLM1501Encode(e)
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 3; i++ {
		r := JLM1502Evaluate(&e, p)
		b, err := json.Marshal(r)
		if err != nil || !reflect.DeepEqual(a, b) {
			t.Fatal("nondeterminism")
		}
	}
	after, err := JLM1501Encode(e)
	if err != nil || !reflect.DeepEqual(before, after) || p.ExpectedChannels[0].ID != "bull" {
		t.Fatal("mutation")
	}
	p.ExpectedChannels[0], p.ExpectedChannels[1] = p.ExpectedChannels[1], p.ExpectedChannels[0]
	b, err := json.Marshal(JLM1502Evaluate(&e, p))
	if err != nil || !reflect.DeepEqual(a, b) {
		t.Fatal("order dependence")
	}
}

func TestJLM1502MetricOnlyEvidence(t *testing.T) {
	for _, c := range []struct {
		name, want, reason string
		edit               func(*JLM1501Envelope, *JLM1502Policy)
	}{
		{"stale", JLM1502Stale, "METRIC_EVIDENCE_EVENT_AGE_EXCEEDED", func(e *JLM1501Envelope, p *JLM1502Policy) {
			r := e.EvidenceRefs[0]
			r.ID = "metric-only"
			r.EventAt = e.EventAt.Add(-10 * time.Second)
			r.ObservedAt = r.EventAt
			r.AvailableAt = r.EventAt
			e.EvidenceRefs = append(e.EvidenceRefs, r)
			e.Metrics[0].EvidenceIDs = []string{"metric-only"}
		}},
		{"delayed", JLM1502Delayed, "METRIC_EVIDENCE_DELIVERY_DELAY_EXCEEDED", func(e *JLM1501Envelope, p *JLM1502Policy) {
			r := e.EvidenceRefs[0]
			r.ID = "metric-only"
			r.EventAt = e.EventAt.Add(-10 * time.Second)
			p.MaxEventAge = 30 * time.Second
			e.EvidenceRefs = append(e.EvidenceRefs, r)
			e.Metrics[0].EvidenceIDs = []string{"metric-only"}
		}},
		{"missing", JLM1502Unknown, "METRIC_STATUS_MISSING", func(e *JLM1501Envelope, p *JLM1502Policy) {
			e.Status = "PARTIAL"
			e.Reason = "metric missing"
			e.Metrics[0].Status = "MISSING"
			e.Metrics[0].Value = nil
			e.Metrics[0].Reason = "not observed"
			e.Metrics[0].EvidenceIDs = nil
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			e, p := jlm1502Fixture()
			c.edit(&e, &p)
			r := JLM1502Evaluate(&e, p)
			if r.Status != c.want || r.Reason != c.reason {
				t.Fatalf("metric affected overall health incorrectly: %+v", r)
			}
			for _, h := range r.Channels {
				if h.Status != JLM1502Fresh || h.CurrentStatus == nil {
					t.Fatalf("independent channel suppressed: %+v", h)
				}
			}
		})
	}
}
