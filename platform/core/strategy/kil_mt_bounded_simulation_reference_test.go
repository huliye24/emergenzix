package strategy

import (
	"errors"
	"testing"
)

func TestKILMT10KilMT10MCTSSmallTree(t *testing.T) {
	// Define a small deterministic tree.
	// 0 -> [1, 2]
	// 1 is a leaf with value 10.
	// 2 -> [3]
	// 3 is a leaf with value -5.
	tree := map[int][]int{0: []int{1, 2}, 1: []int{}, 2: []int{3}, 3: []int{}}

	// Evaluation function.
	evalFunc := func(id int) (float64, error) {
		switch id {
		case 1:
			return 10.0, nil
		case 3:
			return -5.0, nil
		default:
			return 0.0, errors.New("unknown leaf")
		}
	}

	cfg := KILMT10SimulationConfig{Budget: 4, RootID: 0, EvalFunc: evalFunc, Tree: tree}
	result, err := KILMT10MCTS(cfg)
	if err != nil {
		t.Fatalf("MCTS returned error: %v", err)
	}

	if result.DistinctTerminals != 2 {
		t.Errorf("distinct terminals expected 2, got %d", result.DistinctTerminals)
	}
	if result.CacheHits != 2 {
		t.Errorf("cache hits expected 2, got %d", result.CacheHits)
	}
	if result.Revisits == 0 {
		t.Errorf("expected revisits due to repeats, got %d", result.Revisits)
	}
	// Verify node visits through result.Nodes.
	rnodes := result.Nodes
	if rnodes[0].Visits != 4 { // root visited on every simulation
		t.Errorf("root visits expected 4, got %d", rnodes[0].Visits)
	}
	if rnodes[1].Visits == 0 || rnodes[3].Visits == 0 {
		t.Errorf("leaf nodes should have been visited at least once")
	}
}
