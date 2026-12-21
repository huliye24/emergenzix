package arena

import (
    "sort"
    "testing"
)

func expectedAllocation(seatIDs []string, totalBudget int) map[string]int {
    n := len(seatIDs)
    base := totalBudget / n
    rem := totalBudget % n
    sorted := make([]string, n)
    copy(sorted, seatIDs)
    sort.Strings(sorted)
    alloc := make(map[string]int, n)
    for _, id := range sorted {
        alloc[id] = base
    }
    for i := 0; i < rem; i++ {
        alloc[sorted[i]]++
    }
    return alloc
}

func expectedRealized(seatIDs []string, totalBudget int, adoption int) (int, int) {
    n := len(seatIDs)
    alloc := expectedAllocation(seatIDs, totalBudget)
    k := n * adoption / 100
    perm := seededPerm(n)
    realized := 0
    for i := 0; i < k; i++ {
        id := seatIDs[perm[i]]
        realized += alloc[id]
    }
    return k, realized
}

func TestRivalBudgetAllocate(t *testing.T) {
    seatIDs := []string{"seatA", "seatB", "seatC", "seatD"}
    total := 101

    // Base test: zero adoption.
    alloc, adopted, realized, err := RivalBudgetAllocate(seatIDs, total, 0)
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }
    if len(alloc) != len(seatIDs) {
        t.Fatalf("allocation size mismatch: got %d, want %d", len(alloc), len(seatIDs))
    }
    // Sum should equal total.
    sum := 0
    for _, v := range alloc {
        sum += v
    }
    if sum != total {
        t.Fatalf("allocation sum %d != total %d", sum, total)
    }
    if adopted != 0 || realized != 0 {
        t.Fatalf("expected adopted 0 and realized 0, got %d, %d", adopted, realized)
    }

    // Full adoption.
    alloc, adopted, realized, err = RivalBudgetAllocate(seatIDs, total, 100)
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }
    if adopted != len(seatIDs) {
        t.Fatalf("expected adopted %d, got %d", len(seatIDs), adopted)
    }
    if realized != total {
        t.Fatalf("expected realized %d, got %d", total, realized)
    }

    // Duplicate rejection.
    dup := []string{"seatX", "seatY", "seatX"}
    _, _, _, err = RivalBudgetAllocate(dup, 50, 25)
    if err == nil {
        t.Fatalf("expected error for duplicate seatIDs, got none")
    }

    // Permutation invariance.
    perm := []string{"seatB", "seatC", "seatA", "seatD"}
    alloc1, _, _, _ := RivalBudgetAllocate(seatIDs, total, 50)
    alloc2, _, _, _ := RivalBudgetAllocate(perm, total, 50)
    if !mapsEqual(alloc1, alloc2) {
        t.Fatalf("allocation differs for permuted input")
    }

    // Test nested cohorts across adoption percent.
    for _, p := range []int{0, 25, 50, 75, 100} {
        alloc, adopted, realized, err := RivalBudgetAllocate(seatIDs, total, p)
        if err != nil {
            t.Fatalf("unexpected error for p=%d: %v", p, err)
        }
        if adopted != len(seatIDs)*p/100 {
            t.Fatalf("for p=%d expected adopted %d got %d", p, len(seatIDs)*p/100, adopted)
        }
        expectedAlloc := expectedAllocation(seatIDs, total)
        if !mapsEqual(alloc, expectedAlloc) {
            t.Fatalf("allocation mismatch for p=%d", p)
        }
        // realized should be sum of budgets of first k adopted seats.
        realSum := 0
        sorted := make([]string, len(seatIDs))
        copy(sorted, seatIDs)
        sort.Strings(sorted)
        perm2 := seededPerm(len(seatIDs))
        for i := 0; i < adopted; i++ {
            id := sorted[perm2[i]]
            realSum += alloc[id]
        }
        if realized != realSum {
            t.Fatalf("realized mismatch for p=%d: expected %d got %d", p, realSum, realized)
        }
    }
}

func mapsEqual(a, b map[string]int) bool {
    if len(a) != len(b) {
        return false
    }
    for k, va := range a {
        vb, ok := b[k]
        if !ok || va != vb {
            return false
        }
    }
    return true
}
