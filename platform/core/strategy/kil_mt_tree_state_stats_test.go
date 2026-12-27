package strategy

import (
	"testing"
)

func TestKILMT05NodeIdentityDifferentPool(t *testing.T) {
	n1 := KILMT05NewNode("state", "prog", "gram", "poolA", "dataX", "rew1", "pol1", "phase1", 5, false)
	n2 := KILMT05NewNode("state", "prog", "gram", "poolB", "dataX", "rew1", "pol1", "phase1", 5, false)
	if n1.ID() == n2.ID() {
		t.Errorf("node IDs should differ when pool version changes: %s == %s", n1.ID(), n2.ID())
	}
}

func TestKILMT05AddDuplicateEdge(t *testing.T) {
	parent := KILMT05NewNode("stateP", "progP", "gramP", "pool", "dv", "rv", "pv", "phase", 3, false)
	child := KILMT05NewNode("stateC", "progC", "gramC", "pool", "dv", "rv", "pv", "phase", 2, false)
	if err := parent.AddEdge("action1", child, 0.5); err != nil {
		t.Fatalf("unexpected error adding first edge: %v", err)
	}
	if err := parent.AddEdge("action1", child, 0.5); err == nil {
		t.Fatalf("expected duplicate edge error, got nil")
	}
}

func TestKILMT05EdgeCountOverflow(t *testing.T) {
	parent := KILMT05NewNode("s", "p", "g", "pv", "dv", "rv", "pv", "phase", 1, false)
	child := KILMT05NewNode("c", "p", "g", "pv", "dv", "rv", "pv", "phase", 1, false)
	if err := parent.AddEdge("a", child, 0.1); err != nil {
		t.Fatalf("add edge failed: %v", err)
	}
	edge := parent.EdgeByAction("a")
	// set visit count near KILMT05MaxCount
	edge.visitCount = KILMT05MaxCount - 1
	if err := edge.AddStats(2, 0); err == nil {
		t.Fatalf("expected overflow error, got nil")
	}
}

func TestKILMT05TerminalNodeEdgeAddition(t *testing.T) {
	terminal := KILMT05NewNode("ts", "p", "g", "pv", "dv", "rv", "pv", "phase", 1, true)
	child := KILMT05NewNode("c", "p", "g", "pv", "dv", "rv", "pv", "phase", 1, false)
	if err := terminal.AddEdge("act", child, 0.3); err == nil {
		t.Fatalf("expected error adding edge to terminal node, got nil")
	}
}

func TestKILMT05RootAncestorCycle(t *testing.T) {
	root := KILMT05NewNode("root", "p", "g", "pv", "dv", "rv", "pv", "phase", 2, false)
	mid := KILMT05NewNode("mid", "p", "g", "pv", "dv", "rv", "pv", "phase", 1, false)
	leaf := KILMT05NewNode("leaf", "p", "g", "pv", "dv", "rv", "pv", "phase", 0, false)
	if err := root.AddEdge("toMid", mid, 0.2); err != nil {
		t.Fatalf("add edge root->mid err: %v", err)
	}
	if err := mid.AddEdge("toLeaf", leaf, 0.2); err != nil {
		t.Fatalf("add edge mid->leaf err: %v", err)
	}
	// try to add root as child of leaf, should be cycle
	if err := leaf.AddEdge("backToRoot", root, 0.5); err == nil {
		t.Fatalf("expected cycle error, got nil")
	}
}

func TestKILMT05IdempotentStatsUpdate(t *testing.T) {
	n := KILMT05NewNode("s", "p", "g", "pv", "dv", "rv", "pv", "phase", 1, false)
	if err := n.AddStats(5, 10.0); err != nil {
		t.Fatalf("AddStats failed: %v", err)
	}
	if n.VisitCount() != 5 || n.RewardSum() != 10.0 {
		t.Fatalf("unexpected stats: visit=%d sum=%f", n.VisitCount(), n.RewardSum())
	}
	if n.Q() != 2.0 {
		t.Fatalf("expected Q=2.0, got %f", n.Q())
	}
}

func TestKILMT05EdgeStatsUpdate(t *testing.T) {
	n := KILMT05NewNode("s", "p", "g", "pv", "dv", "rv", "pv", "phase", 1, false)
	child := KILMT05NewNode("c", "p", "g", "pv", "dv", "rv", "pv", "phase", 1, false)
	if err := n.AddEdge("act", child, 0.25); err != nil {
		t.Fatalf("add edge err: %v", err)
	}
	e := n.EdgeByAction("act")
	if e == nil {
		t.Fatal("edge nil")
	}
	if err := e.AddStats(3, 9.0); err != nil {
		t.Fatalf("edge stats fail: %v", err)
	}
	if e.VisitCount() != 3 || e.RewardSum() != 9.0 || e.Q() != 3.0 {
		t.Fatalf("edge stats incorrect: visits=%d reward=%f Q=%f", e.VisitCount(), e.RewardSum(), e.Q())
	}
}
