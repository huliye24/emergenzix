package historical

import (
	"reflect"
	"testing"
	"time"
)

func TestKILDA13RevisionIdentity(t *testing.T) {
	c := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	a := KILDA13Observation{DecisionID: "d", Instrument: "BTC", Venue: "synthetic", Contract: "spot", SourceEvent: "e", Timestamp: c.Add(-time.Minute), FeatureID: "f", EvaluatorVersion: "v1", StrategyVersion: "s1", DatasetRevision: "r1"}
	s, e := KILDA13BuildSnapshot([]KILDA13Observation{a}, c)
	if e != nil {
		return
	}
	a.DatasetRevision = "r2"
	b, e := KILDA13BuildSnapshot([]KILDA13Observation{a}, c)
	if e == nil && s.CanonicalHash == b.CanonicalHash {
		t.Fatal("dataset revision hashes alias", s.CanonicalHash)
	}
}

func KILDA13Fixture() (KILDA13Plan, []KILDA13Observation) {
	c := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	p := KILDA13Plan{DecisionID: "d", Instrument: "BTC", Venue: "synthetic", Contract: "spot", DatasetRevision: "r1", EvaluatorVersion: "eval", ModelVersion: "model", StrategyVersion: "strategy", Partition: "TRAIN", Usage: "SYNTHETIC_OFFLINE_RESEARCH", Cutoff: c, Features: []KILDA13Feature{{"bar", "BAR", "s1", 3600}, {"funding", "FUNDING", "s2", 3600}}}
	x := []KILDA13Observation{}
	for _, f := range p.Features {
		x = append(x, KILDA13Observation{DecisionID: p.DecisionID, Instrument: p.Instrument, Venue: p.Venue, Contract: p.Contract, SourceEvent: "event-" + f.FeatureID, Timestamp: c.Add(-time.Minute), FeatureID: f.FeatureID, EvaluatorVersion: p.EvaluatorVersion, StrategyVersion: p.StrategyVersion, DatasetRevision: p.DatasetRevision, AvailableAt: c.Add(-time.Second), ModelVersion: p.ModelVersion, Source: f.Source, Kind: f.Kind, Partition: p.Partition, Usage: p.Usage, Quality: "GOOD", EvidenceSHA: KILDA13Hash("evidence-" + f.FeatureID), ValueSHA: KILDA13Hash("value-" + f.FeatureID)})
	}
	return p, x
}
func TestKILDA13FrozenCompletenessAndOrder(t *testing.T) {
	p, x := KILDA13Fixture()
	h := KILDA13PlanSHA(p)
	a, e := KILDA13BuildBoundSnapshot(p, h, x)
	if e != nil || a.Status != "OK" || a.Complete != 2 || a.Missing != 0 || a.CanonicalHash == "" || a.PlanSHA != h {
		t.Fatal(a, e)
	}
	p.Features[0], p.Features[1] = p.Features[1], p.Features[0]
	x[0], x[1] = x[1], x[0]
	b, e := KILDA13BuildBoundSnapshot(p, h, x)
	if e != nil || !reflect.DeepEqual(a, b) || x[0].FeatureID != "funding" || p.Features[0].FeatureID != "funding" {
		t.Fatal(a, b, e)
	}
	x[1].ValueSHA = KILDA13Hash("mutation")
	if a.Observations[0].ValueSHA == x[1].ValueSHA {
		t.Fatal("caller alias")
	}
}
func TestKILDA13LateIsMissingNoFutureHash(t *testing.T) {
	p, x := KILDA13Fixture()
	h := KILDA13PlanSHA(p)
	x[0].AvailableAt = p.Cutoff.Add(time.Second)
	a, e := KILDA13BuildBoundSnapshot(p, h, x)
	b, e2 := KILDA13BuildBoundSnapshot(p, h, x[1:])
	if e != nil || e2 != nil || a.Status != "UNKNOWN" || a.Complete != 1 || a.Slots[0].Mask != "UNKNOWN" || a.CanonicalHash != b.CanonicalHash || len(a.Observations) != 1 || a.Observations[0].FeatureID != "funding" {
		t.Fatal(a, b, e, e2)
	}
	x[0].ValueSHA = KILDA13Hash("later correction")
	c, e := KILDA13BuildBoundSnapshot(p, h, x)
	if e != nil || c.CanonicalHash != a.CanonicalHash {
		t.Fatal(c, e)
	}
}
func TestKILDA13HashIdentityReference(t *testing.T) {
	p, x := KILDA13Fixture()
	base, e := KILDA13BuildBoundSnapshot(p, KILDA13PlanSHA(p), x)
	if e != nil {
		t.Fatal(e)
	}
	cases := []func(*KILDA13Plan, []KILDA13Observation){
		func(p *KILDA13Plan, x []KILDA13Observation) {
			p.DatasetRevision = "r2"
			for i := range x {
				x[i].DatasetRevision = p.DatasetRevision
			}
		},
		func(p *KILDA13Plan, x []KILDA13Observation) {
			p.ModelVersion = "model2"
			for i := range x {
				x[i].ModelVersion = p.ModelVersion
			}
		},
		func(p *KILDA13Plan, x []KILDA13Observation) {
			p.EvaluatorVersion = "eval2"
			for i := range x {
				x[i].EvaluatorVersion = p.EvaluatorVersion
			}
		},
		func(p *KILDA13Plan, x []KILDA13Observation) {
			p.StrategyVersion = "strategy2"
			for i := range x {
				x[i].StrategyVersion = p.StrategyVersion
			}
		},
		func(p *KILDA13Plan, x []KILDA13Observation) {
			p.DecisionID = "d2"
			for i := range x {
				x[i].DecisionID = p.DecisionID
			}
		},
		func(p *KILDA13Plan, x []KILDA13Observation) { p.Cutoff = p.Cutoff.Add(time.Second) },
		func(p *KILDA13Plan, x []KILDA13Observation) { x[0].SourceEvent = "corrected-event" },
		func(p *KILDA13Plan, x []KILDA13Observation) { x[0].AvailableAt = x[0].AvailableAt.Add(-time.Second) },
		func(p *KILDA13Plan, x []KILDA13Observation) { x[0].ValueSHA = KILDA13Hash("corrected-value") },
	}
	for i, f := range cases {
		p, x := KILDA13Fixture()
		f(&p, x)
		got, e := KILDA13BuildBoundSnapshot(p, KILDA13PlanSHA(p), x)
		if e != nil || got.Status != "OK" || got.CanonicalHash == base.CanonicalHash {
			t.Fatal(i, got, e)
		}
	}
}
func TestKILDA13MissingQualityStale(t *testing.T) {
	p, x := KILDA13Fixture()
	h := KILDA13PlanSHA(p)
	x[0].Timestamp = p.Cutoff.Add(-2 * time.Hour)
	x[1].Quality = "BAD"
	r, e := KILDA13BuildBoundSnapshot(p, h, x)
	if e != nil || r.Status != "UNKNOWN" || r.Complete != 0 || r.Missing != 2 || r.Slots[0].Mask != "STALE" || r.Slots[1].Mask != "BAD_QUALITY" || len(r.Observations) != 0 {
		t.Fatal(r, e)
	}
	p, x = KILDA13Fixture()
	x[0].EvidenceSHA = ""
	r, e = KILDA13BuildBoundSnapshot(p, h, x)
	if e != nil || r.Status != "UNKNOWN" || r.Complete != 1 || r.Slots[0].Mask != "UNKNOWN" {
		t.Fatal(r, e)
	}
}
func TestKILDA13RejectConflicts(t *testing.T) {
	for _, f := range []func(*KILDA13Observation){
		func(o *KILDA13Observation) { o.Instrument = "ETH" },
		func(o *KILDA13Observation) { o.DatasetRevision = "stale" },
		func(o *KILDA13Observation) { o.AvailableAt = o.Timestamp.Add(-time.Second) },
		func(o *KILDA13Observation) { o.Kind = "TARGET" },
		func(o *KILDA13Observation) { o.SourceEvent = "" },
		func(o *KILDA13Observation) { o.ValueSHA = "fake" },
	} {
		p, x := KILDA13Fixture()
		f(&x[0])
		r, e := KILDA13BuildBoundSnapshot(p, KILDA13PlanSHA(p), x)
		if e == nil || r.Status != "INVALID" || r.CanonicalHash != "" || len(r.Observations) > 0 {
			t.Fatal(r, e)
		}
	}
	p, x := KILDA13Fixture()
	h := KILDA13PlanSHA(p)
	x[1] = x[0]
	if r, e := KILDA13BuildBoundSnapshot(p, h, x); e == nil || r.Status != "INVALID" {
		t.Fatal(r, e)
	}
	p, x = KILDA13Fixture()
	p.Cutoff = p.Cutoff.Add(time.Second)
	if r, e := KILDA13BuildBoundSnapshot(p, h, x); e == nil || r.Status != "INVALID" {
		t.Fatal(r, e)
	}
}
func TestKILDA13BoundsAndUTC(t *testing.T) {
	p, x := KILDA13Fixture()
	h := KILDA13PlanSHA(p)
	if r, e := KILDA13BuildBoundSnapshot(p, "", x); e != nil || r.Status != "UNKNOWN" || r.CanonicalHash != "" {
		t.Fatal(r, e)
	}
	if r, e := KILDA13BuildBoundSnapshot(p, h, make([]KILDA13Observation, KILDA13MaxInputRows+1)); e == nil || r.Status != "INVALID" {
		t.Fatal(r, e)
	}
	p.Features = make([]KILDA13Feature, KILDA13MaxFeatures+1)
	if KILDA13PlanSHA(p) != "" {
		t.Fatal("cap")
	}
	p, x = KILDA13Fixture()
	p.Cutoff = p.Cutoff.In(time.FixedZone("offset", 3600))
	if KILDA13PlanSHA(p) != "" {
		t.Fatal("UTC required")
	}
}

func TestKILDA13ReviewerLateAppendInvisible(t *testing.T) {
	p, x := KILDA13Fixture()
	h := KILDA13PlanSHA(p)
	before, e := KILDA13BuildBoundSnapshot(p, h, x)
	if e != nil {
		t.Fatal(e)
	}
	late := x[0]
	late.AvailableAt = p.Cutoff.Add(time.Hour)
	late.DatasetRevision = "future"
	late.ValueSHA = "malformed"
	late.Source = "future"
	after, e := KILDA13BuildBoundSnapshot(p, h, append(x, late))
	if e != nil || !reflect.DeepEqual(before, after) {
		t.Fatalf("future revision altered prior decision: %+v %v", after, e)
	}
}

func TestKILDA13ReviewerPartitionAndDiagnostic(t *testing.T) {
	p, x := KILDA13Fixture()
	h := KILDA13PlanSHA(p)
	before, e := KILDA13BuildBoundSnapshot(p, h, x)
	if e != nil {
		t.Fatal(e)
	}
	held := x[0]
	held.Partition = "SEALED"
	held.ValueSHA = "malformed"
	future := x[0]
	future.AvailableAt = p.Cutoff.Add(time.Second)
	future.ValueSHA = "malformed"
	later := append(append([]KILDA13Observation(nil), x...), held, future)
	after, e := KILDA13BuildBoundSnapshot(p, h, later)
	if e != nil || !reflect.DeepEqual(before, after) {
		t.Fatal(after, e)
	}
	n, e := KILDA13AuditLateCount(p, later)
	if e != nil || n != 1 {
		t.Fatal(n, e)
	}
	x[0].ValueSHA = "0000000000000000000000000000000000000000000000000000000000000000"
	if r, e := KILDA13BuildBoundSnapshot(p, h, x); e == nil || r.Status != "INVALID" {
		t.Fatal(r, e)
	}
	p, x = KILDA13Fixture()
	x[0].Quality = "BAD"
	a, e := KILDA13BuildBoundSnapshot(p, h, x)
	if e != nil || a.Slots[0].DiagnosticSHA == "" || a.Complete != 1 || len(a.Observations) != 1 {
		t.Fatal(a, e)
	}
	x[0].SourceEvent = "changed"
	x[0].ValueSHA = KILDA13Hash("changed-but-ineligible")
	b, e := KILDA13BuildBoundSnapshot(p, h, x)
	if e != nil || a.CanonicalHash == b.CanonicalHash || a.Slots[0].DiagnosticSHA == b.Slots[0].DiagnosticSHA || len(b.Observations) != 1 {
		t.Fatal(b, e)
	}
	x[0].ValueSHA = KILDA13Hash("another-ineligible-value")
	c, e := KILDA13BuildBoundSnapshot(p, h, x)
	if e != nil || !reflect.DeepEqual(b, c) {
		t.Fatal(c, e)
	}
	p.Partition = "SEALED"
	if KILDA13PlanSHA(p) != "" {
		t.Fatal("sealed plan")
	}
}
