package arena

import "testing"

func TestSelectionTrapSimulate(t *testing.T) {
    expected := []struct {
        active int
        cand   int
        rivals []int
    }{
        {0, 8, nil},
        {1, 5, []int{3}},
        {2, 2, []int{3, 3}},
        {3, -1, []int{3, 3, 3}},
        {4, -4, []int{3, 3, 3, 3}},
    }

    for _, exp := range expected {
        cand, r, err := SelectionTrapSimulate(exp.active)
        if err != nil {
            t.Fatalf("simulation with %d active rivals returned error: %v", exp.active, err)
        }
        if cand != exp.cand {
            t.Errorf("active %d: expected candidate %d, got %d", exp.active, exp.cand, cand)
        }
        if len(r) != len(exp.rivals) {
            t.Errorf("active %d: expected %d rival totals, got %d", exp.active, len(exp.rivals), len(r))
            continue
        }
        for i, v := range exp.rivals {
            if r[i] != v {
                t.Errorf("active %d: rival %d expected %d, got %d", exp.active, i, v, r[i])
            }
        }
    }
}
