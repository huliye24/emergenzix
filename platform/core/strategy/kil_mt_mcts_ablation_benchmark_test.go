package strategy

import "testing"

func TestKILMT14BenchmarkMCTS(t *testing.T) {
	seed := 1
	params := KILMT14SearchParams{Prune: false, ModelPrior: false, TopK: 0}
	res := KILMT14BenchmarkMCTS(params, 21, seed)
	if res.Nodes != 7 {
		t.Fatalf("expected 7 nodes, got %d", res.Nodes)
	}
	if res.Attempts != 4 {
		t.Fatalf("expected 4 attempts, got %d", res.Attempts)
	}
	if !res.MatchedOptimal {
		t.Fatalf("expected matched optimal")
	}

	params = KILMT14SearchParams{Prune: true, ModelPrior: true, TopK: 0}
	res = KILMT14BenchmarkMCTS(params, 21, seed)
	if res.Nodes != 4 {
		t.Fatalf("expected 4 nodes with prune+modelprior, got %d", res.Nodes)
	}
	if res.Pruned != 2 {
		t.Fatalf("expected 2 pruned, got %d", res.Pruned)
	}
	if res.Attempts != 2 {
		t.Fatalf("expected 2 attempts, got %d", res.Attempts)
	}
}
