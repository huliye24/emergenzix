// Package arena implements fixed-budget allocation logic for arena seats.
//
// The allocation assigns equal budgets to each seat, distributing any
// remainder deterministically by seat ID (lexicographically). It also
// selects a deterministic set of seats that adopt adaptive strategy
// based on the adoption percentage.
//
// All public identifiers have the prefix "RivalBudget" as required by
// the project guidelines.
//
// The function returns the allocation mapping, the adopted seat
// count, the realized capital share, and an error if any.
package arena

import (
    "errors"
    "sort"
    "math"
    "math/rand"
)

// AdoptionPercentValues defines the set of valid adoption percentages.
var AdoptionPercentValues = map[int]bool{0: true, 25: true, 50: true, 75: true, 100: true}

// RivalBudgetAllocate assigns budgets to seats based on the provided
// total risk budget and adoption percentage.
//
// seatIDs must be unique and can be in any order – the function will
// treat them deterministically by sorting.
//
// Returns:
//   - allocation map of seatID to budget
//   - number of seats that adopt adaptive strategy
//   - realized capital share (sum of budgets of adopted seats)
//   - error if input is invalid
func RivalBudgetAllocate(seatIDs []string, totalBudget int, adoption int) (map[string]int, int, int, error) {
    if !AdoptionPercentValues[adoption] {
        return nil, 0, 0, errors.New("adoption must be one of 0,25,50,75,100")
    }
    if len(seatIDs) == 0 {
        return map[string]int{}, 0, 0, nil
    }

    // Check for duplicates.
    seen := make(map[string]struct{}, len(seatIDs))
    for _, id := range seatIDs {
        if _, ok := seen[id]; ok {
            return nil, 0, 0, errors.New("duplicate seatID detected")
        }
        seen[id] = struct{}{}
    }

    n := len(seatIDs)
    baseBudget := totalBudget / n
    remainder := totalBudget % n

    // Prepare deterministic order for remainder distribution.
    sortedIDs := make([]string, n)
    copy(sortedIDs, seatIDs)
    sort.Strings(sortedIDs)

    allocation := make(map[string]int, n)
    for _, id := range sortedIDs {
        allocation[id] = baseBudget
    }
    // Distribute remainder deterministically by ID.
    for i := 0; i < remainder; i++ {
        allocation[sortedIDs[i]]++
    }

    // Determine adopted seats.
    // Number of seats to adopt.
    k := int(math.Floor(float64(n) * float64(adoption) / 100.0))
    // Seed‑fixed permutation of indices.
    perm := seededPerm(n)
    adopted := make([]string, 0, k)
    for i := 0; i < k; i++ {
        adoptedIdx := perm[i]
        adopted = append(adopted, sortedIDs[adoptedIdx])
    }
    // Compute realized capital share.
    realized := 0
    for _, id := range adopted {
        realized += allocation[id]
    }

    return allocation, k, realized, nil
}

// seededPerm returns a permutation of [0, n) using a fixed seed for deterministic behavior.
func seededPerm(n int) []int {
    r := rand.New(rand.NewSource(42))
    return r.Perm(n)
}

