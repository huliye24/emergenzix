package arena

import (
    "testing"
)

func TestEvolvePool(t *testing.T) {
    agents := []*Agent{
        {ID: 1, Generation: 0, ImitationLag: 5, Memory: 3, NetBP: 100, DrawdownPenalty: 10},
        {ID: 2, Generation: 0, ImitationLag: 2, Memory: 6, NetBP: 120, DrawdownPenalty: 5},
        {ID: 3, Generation: 0, ImitationLag: 4, Memory: 4, NetBP: 80, DrawdownPenalty: 0},
        {ID: 4, Generation: 0, ImitationLag: 7, Memory: 1, NetBP: 110, DrawdownPenalty: 0},
    }
    newPop, err := EvolvePool(agents, 42)
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }
    if len(newPop) != 4 {
        t.Fatalf("expected population size 4, got %d", len(newPop))
    }
    if newPop[0].ID != 2 || newPop[1].ID != 4 {
        t.Errorf("sorted order incorrect: %+v", newPop)
    }
    for i := 2; i < 4; i++ {
        c := newPop[i]
        if c.Generation != 1 {
            t.Errorf("child generation incorrect: %v", c)
        }
        if c.Parent == nil {
            t.Errorf("child parent nil")
        }
        if c.ID <= 4 {
            t.Errorf("child ID not unique: %v", c)
        }
    }
}

func TestEvolvePoolErrors(t *testing.T) {
    _, err := EvolvePool([]*Agent{{ID: 1, Generation: 0}}, 0)
    if err == nil {
        t.Errorf("expected ErrUnevenPopulation")
    }
    _, err = EvolvePool([]*Agent{{ID: 1, Generation: 0}, {ID: 2, Generation: 1}}, 0)
    if err == nil {
        t.Errorf("expected ErrMixedGeneration")
    }
}
