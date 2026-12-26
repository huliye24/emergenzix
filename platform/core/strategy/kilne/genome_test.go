package kilne

import (
	"errors"
	"math"
	"strings"
	"testing"
)

func sampleGenome() Genome {
	return Genome{
		SchemaVersion: GenomeSchemaVersion,
		GenomeID:      "g-sample",
		ParentIDs:     []string{"parent-a"},
		Generation:    1,
		Features:      []FeatureRef{{ID: "trend"}, {ID: "vol"}},
		Nodes: []Node{
			{ID: "input_trend", Kind: NodeInput, FeatureID: "trend"},
			{ID: "input_vol", Kind: NodeInput, FeatureID: "vol"},
			{ID: "lin", Kind: NodeLinear, Bias: 0.2},
			{ID: "lin2", Kind: NodeLinear, Bias: 0.0},
			{ID: "act", Kind: NodeActivation, Activation: ActivationTanh},
			{ID: OutputDirectionID, Kind: NodeOutput, OutputType: TypeDirection},
			{ID: OutputConfidenceID, Kind: NodeOutput, OutputType: TypeConfidence},
			{ID: OutputAbstainID, Kind: NodeOutput, OutputType: TypeAbstain},
		},
		Edges: []Edge{
			{ID: "e1", From: "input_trend", To: "lin", Weight: 1.0},
			{ID: "e2", From: "input_vol", To: "lin", Weight: -0.5},
			{ID: "e3", From: "lin", To: "act", Weight: 1.0},
			{ID: "e4", From: "act", To: OutputDirectionID, Weight: 1.0},
			{ID: "e5", From: "act", To: OutputConfidenceID, Weight: 1.0},
			{ID: "e6", From: "input_vol", To: OutputAbstainID, Weight: 1.0},
			{ID: "e7", From: "input_trend", To: "lin2", Weight: 0.5},
		},
	}
}

func sampleSnapshot(decision int64) FeatureSnapshot {
	return FeatureSnapshot{
		DecisionTime: decision,
		Values: map[string]FeatureValue{
			"trend": {Value: 1.0, KnownAt: decision - 1},
			"vol":   {Value: 0.2, KnownAt: decision},
		},
	}
}

func TestGenomeCanonicalHashAndValidation(t *testing.T) {
	g := sampleGenome()
	if err := g.Validate(); err != nil {
		t.Fatal(err)
	}
	h1, err := g.Hash()
	if err != nil {
		t.Fatal(err)
	}
	shuffled := g.Clone()
	shuffled.Features[0], shuffled.Features[1] = shuffled.Features[1], shuffled.Features[0]
	shuffled.Nodes[0], shuffled.Nodes[1] = shuffled.Nodes[1], shuffled.Nodes[0]
	shuffled.Edges[0], shuffled.Edges[1] = shuffled.Edges[1], shuffled.Edges[0]
	h2, err := shuffled.Hash()
	if err != nil {
		t.Fatal(err)
	}
	if h1 != h2 || len(h1) != 64 {
		t.Fatalf("canonical hash mismatch: %s vs %s", h1, h2)
	}
	other := g.Clone()
	other.GenomeID = "g-other"
	h3, _ := other.Hash()
	if h1 == h3 {
		t.Fatal("genome id must be part of identity")
	}
}

func TestGenomeRejectsCycleUnknownNonFiniteAndOverLimit(t *testing.T) {
	g := sampleGenome()
	g.Edges = append(g.Edges, Edge{ID: "cycle", From: "act", To: "lin", Weight: 1})
	if err := g.Validate(); err == nil {
		t.Fatal("cycle accepted")
	}
	g = sampleGenome()
	g.Nodes[0].Kind = "unknown"
	if err := g.Validate(); err == nil {
		t.Fatal("unknown node accepted")
	}
	g = sampleGenome()
	g.Edges[0].Weight = math.NaN()
	if err := g.Validate(); err == nil {
		t.Fatal("NaN weight accepted")
	}
	g = sampleGenome()
	g.Generation = MaxGeneration + 1
	if err := g.Validate(); err == nil {
		t.Fatal("over-limit generation accepted")
	}
	g = sampleGenome()
	g.Nodes[0].FeatureID = "missing"
	if err := g.Validate(); err == nil {
		t.Fatal("undeclared feature accepted")
	}
}

func TestEvaluateForwardAndAbstain(t *testing.T) {
	g := sampleGenome()
	ev, err := Evaluate(g, sampleSnapshot(100))
	if err != nil {
		t.Fatal(err)
	}
	if ev.Status != "OK" || ev.Abstain {
		t.Fatalf("unexpected abstain: %+v", ev)
	}
	if ev.Direction <= 0.5 || ev.Confidence <= 0.5 || ev.Confidence > 1 {
		t.Fatalf("unexpected outputs: %+v", ev)
	}
	if len(ev.UsedFeatures) != 2 || ev.NodeCount != 8 || ev.EdgeCount != 7 {
		t.Fatalf("missing metadata: %+v", ev)
	}
	ev2, err := Evaluate(g, sampleSnapshot(100))
	if err != nil {
		t.Fatal(err)
	}
	h1, _ := ev.EvidenceHash()
	h2, _ := ev2.EvidenceHash()
	if h1 == "" || h1 != h2 {
		t.Fatalf("evaluation hash not deterministic: %s vs %s", h1, h2)
	}

	missing := sampleSnapshot(100)
	missing.Values = map[string]FeatureValue{"vol": {Value: 0.2, KnownAt: 100}}
	evMissing, err := Evaluate(g, missing)
	if err != nil {
		t.Fatal(err)
	}
	if !evMissing.Abstain || evMissing.Status != "ABSTAIN" || len(evMissing.MissingFeatures) != 1 || evMissing.MissingFeatures[0] != "trend" {
		t.Fatalf("missing feature must abstain: %+v", evMissing)
	}
}

func TestEvaluateRejectsFutureDataAtDecisionBoundary(t *testing.T) {
	g := sampleGenome()
	// KnownAt is after the decision but before any hypothetical label end.
	// The old split_firewall only checked label-window end; this must fail.
	snap := sampleSnapshot(100)
	snap.Values["trend"] = FeatureValue{Value: 1, KnownAt: 101}
	if _, err := Evaluate(g, snap); !errors.Is(err, ErrTemporalLeak) {
		t.Fatalf("expected temporal leak, got %v", err)
	}
	// Exact decision-time availability is permitted.
	snap = sampleSnapshot(100)
	snap.Values["trend"] = FeatureValue{Value: 1, KnownAt: 100}
	if _, err := Evaluate(g, snap); err != nil {
		t.Fatalf("decision-time observation should be available: %v", err)
	}
	// Extra unused future feature must also be rejected conservatively.
	snap = sampleSnapshot(100)
	snap.Values["extra"] = FeatureValue{Value: 9, KnownAt: 101}
	if _, err := Evaluate(g, snap); !errors.Is(err, ErrTemporalLeak) {
		t.Fatalf("expected extra future leak rejection, got %v", err)
	}
}

func TestEvaluateRejectsNonFiniteAndBadSnapshots(t *testing.T) {
	g := sampleGenome()
	snap := sampleSnapshot(100)
	snap.Values["vol"] = FeatureValue{Value: math.Inf(1), KnownAt: 100}
	if _, err := Evaluate(g, snap); !errors.Is(err, ErrNonFinite) {
		t.Fatalf("expected non-finite rejection, got %v", err)
	}
	snap = sampleSnapshot(100)
	snap.DecisionTime = 0
	if _, err := Evaluate(g, snap); err == nil {
		t.Fatal("zero decision time accepted")
	}
	snap = sampleSnapshot(100)
	snap.Values["trend"] = FeatureValue{Value: 1, Missing: true, KnownAt: 0}
	if ev, err := Evaluate(g, snap); err != nil || !ev.Abstain {
		t.Fatalf("explicit missing should abstain: %+v err=%v", ev, err)
	}
}

func TestGenomeCloneIsImmutable(t *testing.T) {
	g := sampleGenome()
	c := g.Clone()
	c.Nodes[0].FeatureID = "vol"
	c.Edges[0].Weight = 99
	if g.Nodes[0].FeatureID != "trend" || g.Edges[0].Weight != 1 {
		t.Fatal("clone mutated parent")
	}
	if strings.Contains(string(mustCanonical(t)), "99") {
		t.Fatal("unexpected weight in parent canonical bytes")
	}
}

func mustCanonical(t *testing.T) []byte {
	t.Helper()
	b, err := sampleGenome().CanonicalBytes()
	if err != nil {
		t.Fatal(err)
	}
	return b
}
