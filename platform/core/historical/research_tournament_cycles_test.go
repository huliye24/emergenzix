package historical

import (
	"reflect"
	"testing"
)

func TestH195_ThreeCycle(t *testing.T) {
	candidates := []string{"A", "B", "C"}
	// edges: A>B, B>C, C>A via sorted key A:C with winner C
	outcomes := map[string]string{"A:B": "A", "B:C": "B", "A:C": "C"}
	res, err := AnalyzeTournament(candidates, outcomes)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.CycleCount != 1 || res.AcyclicCount != 0 || res.TieCount != 0 || res.UnknownCount != 0 {
		t.Fatalf("unexpected counts: %+v", res)
	}
	expected := [][]string{{"A", "B", "C"}}
	if !reflect.DeepEqual(res.CycleTriples, expected) {
		t.Fatalf("expected %v, got %v", expected, res.CycleTriples)
	}
}

func TestH195_Transitive(t *testing.T) {
	candidates := []string{"A", "B", "C"}
	outcomes := map[string]string{"A:B": "A", "A:C": "A", "B:C": "B"}
	res, err := AnalyzeTournament(candidates, outcomes)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.CycleCount != 0 || res.AcyclicCount != 1 || res.TieCount != 0 || res.UnknownCount != 0 {
		t.Fatalf("unexpected counts: %+v", res)
	}
}

func TestH195_AllTies(t *testing.T) {
	candidates := []string{"A", "B", "C"}
	outcomes := map[string]string{"A:B": "Tie", "A:C": "Tie", "B:C": "Tie"}
	res, err := AnalyzeTournament(candidates, outcomes)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.TieCount != 1 || res.CycleCount != 0 || res.AcyclicCount != 0 || res.UnknownCount != 0 {
		t.Fatalf("unexpected counts: %+v", res)
	}
}

func TestH195_MissingEdges(t *testing.T) {
	candidates := []string{"A", "B", "C"}
	outcomes := map[string]string{"A:B": "A"}
	res, err := AnalyzeTournament(candidates, outcomes)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.UnknownCount != 1 || res.TieCount != 0 || res.CycleCount != 0 || res.AcyclicCount != 0 {
		t.Fatalf("unexpected counts: %+v", res)
	}
}

func TestH195_OverlappingCycles(t *testing.T) {
	candidates := []string{"A", "B", "C", "D"}
	outcomes := map[string]string{
		"A:B": "A", "B:C": "B", "A:C": "C", // cycle ABC: A>B, B>C, C>A via key A:C with winner C
		"B:D": "B", "A:D": "D", // edges: B>D, A>D, D>A represented by sorted key A:D with winner D
	}
	res, err := AnalyzeTournament(candidates, outcomes)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// cycles: ABC, ABD
	if res.CycleCount != 2 {
		t.Fatalf("expected 2 cycles, got %d", res.CycleCount)
	}
	expected := [][]string{{"A", "B", "C"}, {"A", "B", "D"}}
	if !reflect.DeepEqual(res.CycleTriples, expected) {
		t.Fatalf("expected %v, got %v", expected, res.CycleTriples)
	}
}

func TestH195_ConflictError(t *testing.T) {
	candidates := []string{"A", "B"}
	outcomes := map[string]string{"A:B": "A"}
	outcomes["B:A"] = "B"
	_, err := AnalyzeTournament(candidates, outcomes)
	if err == nil {
		t.Fatalf("expected error due to conflicting outcomes")
	}
}

func TestH195_ReorderInvariance(t *testing.T) {
	candidates1 := []string{"B", "A", "C"}
	outcomes1 := map[string]string{"A:B": "A", "A:C": "A", "B:C": "B"}
	res1, err := AnalyzeTournament(candidates1, outcomes1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	candidates2 := []string{"C", "B", "A"}
	outcomes2 := map[string]string{"A:B": "A", "A:C": "A", "B:C": "B"}
	res2, err := AnalyzeTournament(candidates2, outcomes2)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !reflect.DeepEqual(res1, res2) {
		t.Fatalf("results differ: %v vs %v", res1, res2)
	}
}

func TestTournamentContracts(t *testing.T) {
	id := []string{"A", "B", "C"}
	edges := []TournamentEdge{{"c", "B", "A", "A"}, {"c", "B", "C", "B"}, {"c", "A", "C", "C"}}
	r, e := TournamentCensus("c", id, edges)
	if e != nil || r.CycleCount != 1 {
		t.Fatal(r, e)
	}
	if _, e = TournamentCensus("c", id, append(edges, edges[0])); e == nil {
		t.Fatal("duplicate")
	}
	if _, e = TournamentCensus("x", id, edges); e == nil {
		t.Fatal("design")
	}
}
