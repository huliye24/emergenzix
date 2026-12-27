package strategy

import (
	"math"
	"testing"
)

func TestKILMT08BackupPathSimple(t *testing.T) {
	tree := NewKILMT08MCTSTree()
	if err := tree.AddNode("root", ""); err != nil {
		t.Fatalf("add root: %v", err)
	}
	if err := tree.AddNode("A", "root"); err != nil {
		t.Fatalf("add A: %v", err)
	}
	if err := tree.AddNode("B", "A"); err != nil {
		t.Fatalf("add B: %v", err)
	}
	edges := []KILMT08PathEdge{{NodeID: "root", EdgeReward: 1.0}, {NodeID: "A", EdgeReward: 1.0}, {NodeID: "B", EdgeReward: 1.0}}
	if err := tree.BackupPath(edges, 10.0, 0.9); err != nil {
		t.Fatalf("backup failed: %v", err)
	}
	for _, id := range []string{"root", "A", "B"} {
		n := tree.NodeFromID(id)
		if n == nil {
			t.Fatalf("node %s missing", id)
		}
		if n.Visits != 1 {
			t.Fatalf("node %s visits expected 1 got %d", id, n.Visits)
		}
		if n.Sum != 10.0 {
			t.Fatalf("node %s sum expected 10 got %v", id, n.Sum)
		}
	}
}

func TestKILMT08BackupPathDuplicateNode(t *testing.T) {
	tree := NewKILMT08MCTSTree()
	if err := tree.AddNode("root", ""); err != nil {
		t.Fatalf("add root: %v", err)
	}
	if err := tree.AddNode("A", "root"); err != nil {
		t.Fatalf("add A: %v", err)
	}
	edges := []KILMT08PathEdge{{NodeID: "A", EdgeReward: 1.0}, {NodeID: "A", EdgeReward: 1.0}}
	if err := tree.BackupPath(edges, 5.0, 0.9); err == nil {
		t.Fatalf("expected error for duplicate node, got nil")
	}
}

func TestKILMT08BackupPathMissingNode(t *testing.T) {
	tree := NewKILMT08MCTSTree()
	if err := tree.AddNode("root", ""); err != nil {
		t.Fatalf("add root: %v", err)
	}
	edges := []KILMT08PathEdge{{NodeID: "Missing", EdgeReward: 1.0}}
	if err := tree.BackupPath(edges, 5.0, 0.9); err == nil {
		t.Fatalf("expected error for missing node, got nil")
	}
}

func TestKILMT08BackupPathIdempotence(t *testing.T) {
	tree := NewKILMT08MCTSTree()
	if err := tree.AddNode("root", ""); err != nil {
		t.Fatalf("add root: %v", err)
	}
	if err := tree.AddNode("A", "root"); err != nil {
		t.Fatalf("add A: %v", err)
	}
	if err := tree.AddNode("B", "A"); err != nil {
		t.Fatalf("add B: %v", err)
	}
	edges := []KILMT08PathEdge{{NodeID: "root", EdgeReward: 1.0}, {NodeID: "A", EdgeReward: 1.0}, {NodeID: "B", EdgeReward: 1.0}}
	if err := tree.BackupPath(edges, 10.0, 0.9); err != nil {
		t.Fatalf("first backup error: %v", err)
	}
	if err := tree.BackupPath(edges, 10.0, 0.9); err != nil {
		t.Fatalf("second backup error: %v", err)
	}
	for _, id := range []string{"root", "A", "B"} {
		n := tree.NodeFromID(id)
		if n == nil {
			t.Fatalf("node %s missing", id)
		}
		if n.Visits != 2 {
			t.Fatalf("node %s visits expected 2 got %d", id, n.Visits)
		}
		if math.Abs(n.Sum-20.0) > 1e-9 {
			t.Fatalf("node %s sum expected 20 got %v", id, n.Sum)
		}
	}
}

func TestKILMT08BackupPathNegativeReward(t *testing.T) {
	tree := NewKILMT08MCTSTree()
	if err := tree.AddNode("root", ""); err != nil {
		t.Fatalf("add root: %v", err)
	}
	if err := tree.AddNode("A", "root"); err != nil {
		t.Fatalf("add A: %v", err)
	}
	edges := []KILMT08PathEdge{{NodeID: "A", EdgeReward: -2.0}}
	if err := tree.BackupPath(edges, -5.0, 0.9); err != nil {
		t.Fatalf("negative reward backup error: %v", err)
	}
	n := tree.NodeFromID("A")
	if n == nil || n.Sum != -6.5 {
		t.Fatalf("node A got %v, expected -6.5", n.Sum)
	}
}

func TestKILMT08BackupPathZeroDepthTerminal(t *testing.T) {
	tree := NewKILMT08MCTSTree()
	if err := tree.AddNode("root", ""); err != nil {
		t.Fatalf("add root: %v", err)
	}
	edges := []KILMT08PathEdge{{NodeID: "root", EdgeReward: 0.0}}
	if err := tree.BackupPath(edges, 7.0, 0.9); err != nil {
		t.Fatalf("zero-depth backup error: %v", err)
	}
	n := tree.NodeFromID("root")
	if n == nil || n.Visits != 1 || n.Sum != 6.3 {
		t.Fatalf("root node state wrong after zero-depth backup: visits %d sum %v", n.Visits, n.Sum)
	}
}

func TestKILMT08BackupRollbackOnError(t *testing.T) {
	tree := NewKILMT08MCTSTree()
	if err := tree.AddNode("root", ""); err != nil {
		t.Fatalf("add root: %v", err)
	}
	edges := []KILMT08PathEdge{{NodeID: "root", EdgeReward: 1.0}}
	if err := tree.BackupPath(edges, 1.0, 1.0); err != nil {
		t.Fatalf("first backup failed: %v", err)
	}
	bad := []KILMT08PathEdge{{NodeID: "root", EdgeReward: 1.0}, {NodeID: "root", EdgeReward: 1.0}}
	if err := tree.BackupPath(bad, 1.0, 1.0); err == nil {
		t.Fatalf("expected error for duplicate node in second backup")
	}
	n := tree.NodeFromID("root")
	if n.Visits != 1 || n.Sum != 2.0 {
		t.Fatalf("rollback failed; root visits %d sum %v", n.Visits, n.Sum)
	}
}
