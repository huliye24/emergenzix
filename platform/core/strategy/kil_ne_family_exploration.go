package strategy

import (
	"errors"
	"fmt"
	"sort"
)

// PlanFamilyExploration plans per-family search proposals given constraints.
// familyCost maps family name to cost per proposal.
// evidence maps family to prior evidence score (int). Families not present are UNKNOWN.
// Returns allocation map family->proposals.
// Allocation is deterministic: floors applied first, then remaining budget allocated to families sorted by descending evidence (UNKNOWN treated as 0) and name.
func KILNE23PlanFamilyExploration(familyCost map[string]int, evidence map[string]int, minFloor int, maxShare int, totalBudget int) (map[string]int, error) {
	if minFloor < 0 {
		return nil, errors.New("minFloor cannot be negative")
	}
	if maxShare < minFloor {
		return nil, errors.New("maxShare cannot be less than minFloor")
	}
	if totalBudget < 0 {
		return nil, errors.New("totalBudget cannot be negative")
	}
	// Ensure costs set for all families
	for fam := range familyCost {
		if _, ok := evidence[fam]; !ok {
			evidence[fam] = 0
		}
	}

	// Initial allocation with floor
	alloc := make(map[string]int, len(familyCost))
	usedCost := 0
	for fam, cost := range familyCost {
		if cost <= 0 {
			return nil, fmt.Errorf("invalid cost for family %s", fam)
		}
		alloc[fam] = minFloor
		usedCost += minFloor * cost
	}
	if usedCost > totalBudget {
		return nil, errors.New("budget insufficient for minimum floor allocations")
	}

	// Remaining budget
	budgetRem := totalBudget - usedCost

	// Sort families for deterministic allocation
	type fs struct {
		name  string
		score int
	}
	var list []fs
	for fam, score := range evidence {
		list = append(list, fs{fam, score})
	}
	sort.Slice(list, func(i, j int) bool {
		if list[i].score == list[j].score {
			return list[i].name < list[j].name
		}
		return list[i].score > list[j].score
	})

	// Allocate remaining budget greedily
	for budgetRem > 0 {
		allocated := false
		for _, item := range list {
			fam := item.name
			cost := familyCost[fam]
			curAlloc := alloc[fam]
			if curAlloc >= maxShare {
				continue
			}
			maxAdd := maxShare - curAlloc
			maxByBudget := budgetRem / cost
			want := maxAdd
			if maxByBudget < want {
				want = maxByBudget
			}
			if want <= 0 {
				continue
			}
			alloc[fam] += want
			budgetRem -= want * cost
			allocated = true
			if budgetRem == 0 {
				break
			}
		}
		if !allocated {
			break
		}
	}

	return alloc, nil
}

// Helper to retrieve allocation (may be used by tests)
func KILNE23AllocationSummary(alloc map[string]int) string {
	return fmt.Sprintf("%v", alloc)
}
