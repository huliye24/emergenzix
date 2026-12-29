package historical

import (
	"encoding/json"
	"reflect"
	"testing"
	"time"
)

func jlm1503Fixture() JLM1503Window {
	e := jlm1501Fixture()
	return JLM1503Window{WindowID: "window", ModelID: e.ModelID, ModelVersion: e.ModelVersion, Instrument: e.Instrument, Timeframe: e.Timeframe,
		StartAt: e.EventAt, EndAt: e.EventAt.Add(30 * time.Second), MaxGap: 15 * time.Second, MaxEventAge: 20 * time.Second, MaxDeliveryDelay: 4 * time.Second,
		ExpectedChannels: []JLM1502ChannelRequirement{{ID: "bull", RequiredEvidenceIDs: []string{"e1"}}, {ID: "bear", RequiredEvidenceIDs: []string{"e2"}}}}
}

func jlm1503Row(t *testing.T, p JLM1503Window, offset time.Duration, bull, bear JLM01Status, edit func(*JLM1501Envelope)) JLM1503Snapshot {
	t.Helper()
	e := jlm1501Fixture()
	at := p.StartAt.Add(offset)
	e.EventAt = at
	e.ObservedAt = at.Add(time.Millisecond)
	e.AsOf = at.Add(time.Second)
	e.ComputedAt = e.AsOf
	e.AvailableAt = at.Add(2 * time.Second)
	e.DecisionAt = e.AvailableAt
	for i := range e.EvidenceRefs {
		e.EvidenceRefs[i].EventAt = at
		e.EvidenceRefs[i].ObservedAt = at
		e.EvidenceRefs[i].AvailableAt = at
	}
	e.Channels[0].Status = bull
	e.Channels[1].Status = bear
	for i := range e.Channels {
		if e.Channels[i].Status == JLM01Unknown {
			e.Channels[i].Reason = "missing"
			e.Channels[i].EvidenceIDs = nil
			e.Status = "PARTIAL"
			e.Reason = "unknown channel"
		}
	}
	if edit != nil {
		edit(&e)
	}
	sha, err := JLM1501Digest(e)
	if err != nil {
		t.Fatal(err)
	}
	return JLM1503Snapshot{SnapshotSHA256: sha, Envelope: e, Assessment: JLM1502Evaluate(&e, jlm1503FreshnessPolicy(p, e.DecisionAt))}
}
func jlm1503ReplayFixture(t *testing.T, p JLM1503Window, rows ...JLM1503Snapshot) JLM1503Report {
	t.Helper()
	sha, err := JLM1503WindowSHA(p)
	if err != nil {
		t.Fatal(err)
	}
	r, err := JLM1503Replay(p, sha, rows)
	if err != nil {
		t.Fatal(err)
	}
	return r
}
func jlm1503Channel(t *testing.T, r JLM1503Report, id string) JLM1503Channel {
	t.Helper()
	for _, c := range r.Channels {
		if c.ID == id {
			return c
		}
	}
	t.Fatal("missing channel")
	return JLM1503Channel{}
}
func jlm1503CheckState(t *testing.T, c JLM1503Channel, want JLM01Status, start time.Time, elapsed time.Duration, count int) {
	t.Helper()
	if c.CurrentState == nil || *c.CurrentState != want || c.StateStartAt == nil || !c.StateStartAt.Equal(start) || c.Elapsed == nil || *c.Elapsed != elapsed || c.TransitionCount != count || c.Freshness != JLM1502Fresh {
		t.Fatalf("state mismatch: %+v", c)
	}
}

func TestJLM1503ContinuousAndTransitions(t *testing.T) {
	p := jlm1503Fixture()
	a := jlm1503Row(t, p, 0, JLM01Confirmed, JLM01Observe, nil)
	b := jlm1503Row(t, p, 10*time.Second, JLM01Confirmed, JLM01Observe, nil)
	c := jlm1503Row(t, p, 20*time.Second, JLM01Confirmed, JLM01Observe, nil)
	r := jlm1503ReplayFixture(t, p, a, b, c)
	bull := jlm1503Channel(t, r, "bull")
	jlm1503CheckState(t, bull, JLM01Confirmed, p.StartAt, 20*time.Second, 0)
	if bull.LastTransition != nil || r.Freshness != JLM1502Fresh || len(r.Receipts) != 3 {
		t.Fatal("continuity or false transition")
	}
	if bull.LatestAvailableAt == nil || !bull.LatestAvailableAt.Equal(c.Envelope.AvailableAt) || bull.LatestSnapshotSHA256 != c.SnapshotSHA256 {
		t.Fatal("latest identity lost")
	}
	if r.Receipts[2].RunID != c.Envelope.RunID || r.Receipts[2].InputSnapshotSHA256 != c.Envelope.InputSnapshotSHA256 || !r.Receipts[2].ObservedAt.Equal(c.Envelope.ObservedAt) || !r.Receipts[2].ComputedAt.Equal(c.Envelope.ComputedAt) || len(r.Receipts[2].EvidenceRefs) != 2 {
		t.Fatal("provenance lost")
	}
	// The caller supplies a bull-active observation, an intervening observe
	// pair, then a bear-active observation. No inferred Range label.
	b = jlm1503Row(t, p, 10*time.Second, JLM01Observe, JLM01Observe, nil)
	c = jlm1503Row(t, p, 20*time.Second, JLM01Observe, JLM01Confirmed, nil)
	r = jlm1503ReplayFixture(t, p, a, b, c)
	bull = jlm1503Channel(t, r, "bull")
	bear := jlm1503Channel(t, r, "bear")
	jlm1503CheckState(t, bull, JLM01Observe, b.Envelope.EventAt, 10*time.Second, 1)
	jlm1503CheckState(t, bear, JLM01Confirmed, c.Envelope.EventAt, 0, 1)
	if bull.LastTransition.From != JLM01Confirmed || bull.LastTransition.To != JLM01Observe || !bull.LastTransition.EventAt.Equal(b.Envelope.EventAt) || !bull.LastTransition.ObservedAt.Equal(b.Envelope.ObservedAt) || !bull.LastTransition.AvailableAt.Equal(b.Envelope.AvailableAt) || !bull.LastTransition.DecisionAt.Equal(b.Envelope.DecisionAt) || bear.LastTransition.From != JLM01Observe || bear.LastTransition.To != JLM01Confirmed {
		t.Fatal("wrong observed transition")
	}
}

func TestJLM1503IndependentConflictAndUnknown(t *testing.T) {
	p := jlm1503Fixture()
	a := jlm1503Row(t, p, 0, JLM01Confirmed, JLM01Observe, nil)
	b := jlm1503Row(t, p, 10*time.Second, JLM01Unknown, JLM01Confirmed, nil)
	c := jlm1503Row(t, p, 20*time.Second, JLM01Confirmed, JLM01Confirmed, func(e *JLM1501Envelope) { e.Status = "CONFLICT"; e.Reason = "both independently confirmed" })
	r := jlm1503ReplayFixture(t, p, a, b, c)
	jlm1503CheckState(t, jlm1503Channel(t, r, "bull"), JLM01Confirmed, c.Envelope.EventAt, 0, 0)
	jlm1503CheckState(t, jlm1503Channel(t, r, "bear"), JLM01Confirmed, b.Envelope.EventAt, 10*time.Second, 1)
	if r.LatestEnvelopeStatus != "CONFLICT" || len(r.Diagnostics) == 0 {
		t.Fatal("conflict or unknown diagnostic lost")
	}
	// Missing final channel cannot inherit its prior value; other side valid.
	c = jlm1503Row(t, p, 20*time.Second, JLM01Confirmed, JLM01Observe, func(e *JLM1501Envelope) { e.Channels = e.Channels[1:] })
	r = jlm1503ReplayFixture(t, p, a, b, c)
	bull := jlm1503Channel(t, r, "bull")
	if bull.CurrentState != nil || bull.Elapsed != nil || bull.StateStartAt != nil || bull.Freshness != JLM1502Unknown {
		t.Fatal("missing state carried forward")
	}
	if jlm1503Channel(t, r, "bear").CurrentState == nil {
		t.Fatal("independent channel lost")
	}
}

func TestJLM1503GapStaleAndBoundary(t *testing.T) {
	p := jlm1503Fixture()
	a := jlm1503Row(t, p, 0, JLM01Confirmed, JLM01Observe, nil)
	c := jlm1503Row(t, p, 20*time.Second, JLM01Observe, JLM01Observe, nil)
	r := jlm1503ReplayFixture(t, p, a, c)
	jlm1503CheckState(t, jlm1503Channel(t, r, "bull"), JLM01Observe, c.Envelope.EventAt, 0, 0)
	if jlm1503Channel(t, r, "bull").LastTransition != nil {
		t.Fatal("cross-gap transition")
	}
	// Final cutoff beyond the event-age boundary cannot retain direction.
	p.MaxEventAge = 8 * time.Second
	a = jlm1503Row(t, p, 0, JLM01Confirmed, JLM01Observe, nil)
	c = jlm1503Row(t, p, 20*time.Second, JLM01Observe, JLM01Observe, nil)
	r = jlm1503ReplayFixture(t, p, a, c)
	if c := jlm1503Channel(t, r, "bull"); c.Freshness != JLM1502Stale || c.CurrentState != nil || c.Elapsed != nil {
		t.Fatal("stale final")
	}
	// Historical nonfresh row splits continuity even when adjacent rows fresh.
	b := jlm1503Row(t, p, 10*time.Second, JLM01Confirmed, JLM01Observe, func(e *JLM1501Envelope) { e.DecisionAt = e.EventAt.Add(9 * time.Second) })
	c = jlm1503Row(t, p, 25*time.Second, JLM01Observe, JLM01Observe, nil)
	r = jlm1503ReplayFixture(t, p, a, b, c)
	jlm1503CheckState(t, jlm1503Channel(t, r, "bull"), JLM01Observe, c.Envelope.EventAt, 0, 0)
	// Half-open source event boundary; out-of-window rows are not samples.
	p = jlm1503Fixture()
	a = jlm1503Row(t, p, 0, JLM01Confirmed, JLM01Observe, nil)
	before := jlm1503Row(t, p, -time.Second, JLM01Confirmed, JLM01Observe, nil)
	end := jlm1503Row(t, p, 30*time.Second, JLM01Confirmed, JLM01Observe, nil)
	r = jlm1503ReplayFixture(t, p, before, a, end)
	if len(r.Receipts) != 1 || len(r.Diagnostics) != 0 || r.Receipts[0].Row != 0 || !r.Receipts[0].EventAt.Equal(p.StartAt) {
		t.Fatal("half-open projection failed")
	}
	// A trailing sampling gap may invalidate an otherwise fresh observation.
	p.MaxEventAge = 60 * time.Second
	p.MaxGap = 5 * time.Second
	a = jlm1503Row(t, p, 20*time.Second, JLM01Confirmed, JLM01Observe, nil)
	r = jlm1503ReplayFixture(t, p, a)
	if ch := jlm1503Channel(t, r, "bull"); ch.CurrentState != nil || ch.Reason != "TRAILING_GAP" {
		t.Fatal("trailing gap carried state")
	}
}

func TestJLM1503DuplicateOutOfOrderAndForged(t *testing.T) {
	p := jlm1503Fixture()
	a := jlm1503Row(t, p, 0, JLM01Confirmed, JLM01Observe, nil)
	b := jlm1503Row(t, p, 10*time.Second, JLM01Confirmed, JLM01Observe, nil)
	c := jlm1503Row(t, p, 20*time.Second, JLM01Observe, JLM01Observe, nil)
	r := jlm1503ReplayFixture(t, p, a, b, b, c)
	jlm1503CheckState(t, jlm1503Channel(t, r, "bull"), JLM01Observe, c.Envelope.EventAt, 0, 0)
	if len(r.Diagnostics) == 0 || r.Diagnostics[0].Reason != "DUPLICATE_SNAPSHOT" {
		t.Fatal("duplicate not diagnosed")
	}
	x := jlm1503Row(t, p, 5*time.Second, JLM01Observe, JLM01Observe, nil)
	y := jlm1503Row(t, p, 8*time.Second, JLM01Observe, JLM01Observe, nil)
	r = jlm1503ReplayFixture(t, p, a, b, x, y, c)
	jlm1503CheckState(t, jlm1503Channel(t, r, "bull"), JLM01Observe, c.Envelope.EventAt, 0, 0)
	if len(r.Diagnostics) != 2 || r.Diagnostics[0].Reason != "OUT_OF_ORDER_SNAPSHOT" || r.Diagnostics[1].Reason != "OUT_OF_ORDER_SNAPSHOT" {
		t.Fatal("high water regressed")
	}
	// An assessment cannot be forged by replacing caller state alone.
	forged := c
	forged.Assessment.Channels = append([]JLM1502ChannelHealth(nil), c.Assessment.Channels...)
	v := JLM01Confirmed
	forged.Assessment.Channels[1].CurrentStatus = &v
	r = jlm1503ReplayFixture(t, p, a, b, forged)
	if r.Reason != "ASSESSMENT_MISMATCH" || jlm1503Channel(t, r, "bull").CurrentState != nil {
		t.Fatal("forged assessment accepted")
	}
	c.SnapshotSHA256 = a.SnapshotSHA256
	r = jlm1503ReplayFixture(t, p, a, b, c)
	if r.Reason != "INVALID_SNAPSHOT_BINDING" || jlm1503Channel(t, r, "bear").CurrentState != nil {
		t.Fatal("forged identity accepted")
	}
}

func TestJLM1503FrozenPlanAndDeterminism(t *testing.T) {
	p := jlm1503Fixture()
	a := jlm1503Row(t, p, 0, JLM01Confirmed, JLM01Observe, nil)
	b := jlm1503Row(t, p, 20*time.Second, JLM01Observe, JLM01Observe, nil)
	sha, err := JLM1503WindowSHA(p)
	if err != nil {
		t.Fatal(err)
	}
	r := jlm1503ReplayFixture(t, p, a, b)
	x, _ := json.Marshal(r)
	p.ExpectedChannels[0], p.ExpectedChannels[1] = p.ExpectedChannels[1], p.ExpectedChannels[0]
	q, err := JLM1503Replay(p, sha, []JLM1503Snapshot{a, b})
	if err != nil {
		t.Fatal(err)
	}
	y, _ := json.Marshal(q)
	if !reflect.DeepEqual(x, y) || p.ExpectedChannels[0].ID != "bear" {
		t.Fatal("nondeterminism or mutation")
	}
	p.MaxGap++
	if _, err := JLM1503Replay(p, sha, []JLM1503Snapshot{a, b}); err == nil {
		t.Fatal("tampered plan accepted")
	}
	if r := jlm1503ReplayFixture(t, jlm1503Fixture()); r.Freshness != JLM1502Unknown || r.Reason != "NO_SNAPSHOTS" {
		t.Fatal("empty data invented state")
	}
}

func TestJLM1503FutureAppendAndInsertionInvariance(t *testing.T) {
	p := jlm1503Fixture()
	a := jlm1503Row(t, p, 0, JLM01Confirmed, JLM01Observe, nil)
	b := jlm1503Row(t, p, 10*time.Second, JLM01Confirmed, JLM01Observe, nil)
	c := jlm1503Row(t, p, 20*time.Second, JLM01Confirmed, JLM01Observe, nil)
	baseline := jlm1503ReplayFixture(t, p, a, b, c)
	// Valid later event, and malformed identity/hash whose only trusted
	// clock establishes it was unavailable at the window cutoff.
	future := jlm1503Row(t, p, 30*time.Second, JLM01Observe, JLM01Confirmed, nil)
	late := jlm1503Row(t, p, 29*time.Second, JLM01Observe, JLM01Confirmed, nil)
	late.Envelope.ModelID = "unverified future model"
	late.SnapshotSHA256 = "future-must-not-be-read"
	decisionFuture := jlm1503Row(t, p, 20*time.Second, JLM01Confirmed, JLM01Observe, func(e *JLM1501Envelope) { e.DecisionAt = p.EndAt.Add(time.Nanosecond) })
	decisionFuture.SnapshotSHA256 = "unverified future decision"
	for _, rows := range [][]JLM1503Snapshot{
		{a, b, c, future, late, decisionFuture},
		{future, a, late, b, decisionFuture, c},
	} {
		r := jlm1503ReplayFixture(t, p, rows...)
		if !reflect.DeepEqual(r, baseline) {
			t.Fatalf("future changed as-of report: %+v", r)
		}
	}
	bad := c
	bad.SnapshotSHA256 = "bad visible hash"
	r := jlm1503ReplayFixture(t, p, a, b, bad)
	if r.Freshness != JLM1502Unknown || r.Reason != "INVALID_SNAPSHOT_BINDING" || jlm1503Channel(t, r, "bull").CurrentState != nil || len(r.Diagnostics) != 1 {
		t.Fatal("visible malformed was incorrectly filtered")
	}
}

func TestJLM1503VisibleContradictoryEventBoundary(t *testing.T) {
	p := jlm1503Fixture()
	a := jlm1503Row(t, p, 0, JLM01Confirmed, JLM01Observe, nil)
	b := jlm1503Row(t, p, 10*time.Second, JLM01Confirmed, JLM01Observe, nil)
	c := jlm1503Row(t, p, 20*time.Second, JLM01Confirmed, JLM01Observe, nil)
	// This was visible before the cutoff. An impossible event time later
	// than its observation and availability is not an invisible future row.
	for _, event := range []time.Time{p.EndAt, p.EndAt.Add(time.Second)} {
		bad := c
		bad.Envelope.EventAt = event
		r := jlm1503ReplayFixture(t, p, a, b, bad)
		if r.Freshness != JLM1502Unknown || r.Reason != "INVALID_SNAPSHOT_BINDING" || len(r.Diagnostics) != 1 || jlm1503Channel(t, r, "bull").CurrentState != nil {
			t.Fatalf("visible contradictory event hidden: %+v", r)
		}
	}
	// A coherent event exactly at EndAt belongs to the next half-open window
	// even if all observation/output clocks equal the cutoff.
	boundary := jlm1503Row(t, p, 30*time.Second, JLM01Observe, JLM01Confirmed, func(e *JLM1501Envelope) {
		e.ObservedAt = p.EndAt
		e.AsOf = p.EndAt
		e.ComputedAt = p.EndAt
		e.AvailableAt = p.EndAt
		e.DecisionAt = p.EndAt
	})
	want := jlm1503ReplayFixture(t, p, a, b, c)
	got := jlm1503ReplayFixture(t, p, a, b, c, boundary)
	if !reflect.DeepEqual(want, got) {
		t.Fatal("coherent half-open boundary altered report")
	}
}
