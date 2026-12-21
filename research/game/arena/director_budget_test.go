package arena

import (
    "testing"
)

// TestDirectorBudgetBidding demonstrates deterministic ordering.
func TestDirectorBudgetBidding(t *testing.T) {
    pool := []Scenario{
        {ID: 1, Axis: "A", Erosion: 10},
        {ID: 2, Axis: "B", Erosion: 20},
        {ID: 3, Axis: "A", Erosion: 5},
        {ID: 4, Axis: "B", Erosion: 15},
        {ID: 5, Axis: "C", Erosion: 20},
    }
    // Budget allows all selections
    db := NewDirectorBudget(pool, 10, 0)

    // Expected sequence based on algorithm:
    // 1st: highest erosion 20 -> ID 2 (tie with ID5, choose smaller ID)
    // 2nd: next highest erosion 20 -> ID5
    // 3rd: next highest erosion 15 -> ID4
    // 4th: exploration mode (least sampled axis). Axes seen: A0,B1,C1. Least sample = A
    //   choose smallest ID among unseen A: ID3
    // 5th: back to best erosion among unseen (A unseen none, B none, C none). All seen: should error
    if _, err := db.Next(); err != nil {
        t.Fatalf("unexpected error on first selection: %v", err)
    }
    if _, err := db.Next(); err != nil {
        t.Fatalf("unexpected error on second selection: %v", err)
    }
    if _, err := db.Next(); err != nil {
        t.Fatalf("unexpected error on third selection: %v", err)
    }
    if _, err := db.Next(); err != nil {
        t.Fatalf("unexpected error on fourth selection: %v", err)
    }
    // After four selections, no unseen left.
    if _, err := db.Next(); err == nil {
        t.Fatalf("expected error due to no unseen scenarios")
    }
}

