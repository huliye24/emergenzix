package strategy

import "testing"

func TestKILNE19ApplySuccessiveHalving_basic(t *testing.T) {
	candidates := []KILNE19Candidate{}
	for i := 1; i <= 16; i++ {
		candidates = append(candidates, KILNE19Candidate{ID: string(rune('a' + i - 1)), Metric: float64(i)})
	}
	budgets := []int{16, 8, 4}
	n, err := KILNE19ApplySuccessiveHalving(budgets, candidates)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(n) != 3 {
		t.Fatalf("expected 3 stages, got %d", len(n))
	}
	// Stage 1 should promote all 16 in sorted order descending
	if len(n[0].Candidates) != 16 {
		t.Fatalf("stage1 expected 16, got %d", len(n[0].Candidates))
	}
	// Stage 2 should promote top 8 (metrics 16..9)
	for i, c := range n[1].Candidates {
		if c.Metric != float64(16-i) {
			t.Fatalf("stage2 candidate %d expected metric %f, got %f", i, float64(16-i), c.Metric)
		}
	}
	// Stage 3 should promote top 4 (metrics 16..13)
	for i, c := range n[2].Candidates {
		if c.Metric != float64(16-i) {
			t.Fatalf("stage3 candidate %d expected metric %f, got %f", i, float64(16-i), c.Metric)
		}
	}
}

func TestKILNE19ApplySuccessiveHalving_ties(t *testing.T) {
	candidates := []KILNE19Candidate{{"A", 10}, {"B", 10}, {"C", 5}}
	budgets := []int{2}
	res, err := KILNE19ApplySuccessiveHalving(budgets, candidates)
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	if len(res[0].Candidates) != 2 {
		t.Fatalf("expected 2 candidates, got %d", len(res[0].Candidates))
	}
	// tie rule: should keep order A before B
	if res[0].Candidates[0].ID != "A" || res[0].Candidates[1].ID != "B" {
		t.Fatalf("tie broken wrong: %v", res[0].Candidates)
	}
}

func TestKILNE19ApplySuccessiveHalving_unknown(t *testing.T) {
	candidates := []KILNE19Candidate{{"A", 10}, {"B", 0}, {"C", -1}}
	budgets := []int{2}
	res, err := KILNE19ApplySuccessiveHalving(budgets, candidates)
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	if len(res[0].Candidates) != 2 {
		t.Fatalf("expected 2, got %d", len(res[0].Candidates))
	}
	// Should promote known metric 10 and smallest ID among unknowns (B). tie break.
	if res[0].Candidates[0].ID != "A" || res[0].Candidates[1].ID != "B" {
		t.Fatalf("unknown promotion wrong: %v", res[0].Candidates)
	}
}
