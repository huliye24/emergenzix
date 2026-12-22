package strategy

import "testing"

func TestMutationExhaustion(t *testing.T) {
	tbl := makeTable(map[int]map[string]int{})
	m := NewMotifSearchMutator(tbl, "d3", 42, 0)
	_, err := m.Mutate()
	if err == nil {
		t.Fatalf("expected error when no mutation possible, got none")
	}
}
