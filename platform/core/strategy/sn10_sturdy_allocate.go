package strategy

import (
	"errors"
	"sort"
)

// Segment defines an incremental allocation step with an associated
// marginal benefit expressed in basis points (bp).
// IncrementalCapacity is the budget amount that can be allocated to this
// segment. MarginalBP is assumed to be non‑negative for profitable
// segments; negative values are disregarded during allocation.
//
// Segments are specified in non‑increasing MarginalBP order.

type Segment struct {
	IncrementalCapacity int
	MarginalBP          int
}

// Pool models a single allocation target.
// ID must be unique across one AllocateSturdyBudget call.
// MinCapacity and MaxCapacity are measured in the same units as the total budget.
// Whenever the pool's MinCapacity exceeds MaxCapacity the allocation fails.
// Segments may be empty which limits the pool to its minimum.
//
// Example:
//  pool := Pool{ID: "A", MinCapacity: 10, MaxCapacity: 30, Segments: []Segment{{5, 200}, {10, 100}}}
//  means pool A starts with 10, can take up to 30, taking up to 5 at 200 bp then up to 10 at 100 bp.

type Pool struct {
	ID          string
	MinCapacity int
	MaxCapacity int
	Segments    []Segment
}

// AllocateSturdyBudget distributes totalBudget among pools respecting
// minimums, maximums, and marginal benefits. One global cashReserve is kept
// aside. Allocation proceeds in two phases:
//  1. Assign each pool its MinCapacity.
//  2. Allocate remaining budget to pool segments in order of decreasing
//     MarginalBP, breaking ties lexicographically by pool ID. Only
//     segments with positive MarginalBP are considered.
//
// The function returns a map describing per‑pool allocations, the final
// cash amount, and a slice of explanatory strings. Errors are returned when
// validation fails (duplicate IDs, min>max, insufficient global budget,
// oversized allocations).
func AllocateSturdyBudget(pools []Pool, totalBudget, cashReserve int) (map[string]int, int, []string, error) {
	if len(pools) == 0 {
		return nil, 0, nil, errors.New("no pools supplied")
	}

	// Validation: unique IDs and min<=max
	idSeen := make(map[string]struct{})
	for _, p := range pools {
		if p.ID == "" {
			return nil, 0, nil, errors.New("pool ID cannot be empty")
		}
		if _, ok := idSeen[p.ID]; ok {
			return nil, 0, nil, errors.New("duplicate pool ID: " + p.ID)
		}
		idSeen[p.ID] = struct{}{}
		if p.MinCapacity > p.MaxCapacity {
			return nil, 0, nil, errors.New("min > max for pool: " + p.ID)
		}
	}

	// Allocate minimums
	allocations := make(map[string]int, len(pools))
	totalMin := 0
	for _, p := range pools {
		allocations[p.ID] = p.MinCapacity
		totalMin += p.MinCapacity
	}

	// Check global budget sufficiency
	required := totalMin + cashReserve
	if totalBudget < required {
		return nil, 0, nil, errors.New("insufficient total budget for minimums and cash reserve")
	}
	remaining := totalBudget - required

	// Prepare sortable list of potential incremental allocations
	type allocItem struct {
		poolID string
		incCap int
		bp     int
	}
	items := make([]allocItem, 0)
	for _, p := range pools {
		for _, s := range p.Segments {
			if s.MarginalBP <= 0 {
				continue
			}
			items = append(items, allocItem{poolID: p.ID, incCap: s.IncrementalCapacity, bp: s.MarginalBP})
		}
	}

	sort.Slice(items, func(i, j int) bool {
		if items[i].bp != items[j].bp {
			return items[i].bp > items[j].bp
		}
		return items[i].poolID < items[j].poolID
	})

	reasons := []string{}
	// Track whether we have already allocated a segment to a pool
	allocatedSegment := make(map[string]bool)

	// Perform allocation iteratively
	for _, it := range items {
		if remaining <= 0 {
			break
		}
		if allocatedSegment[it.poolID] {
			// Only allow one segment per pool
			continue
		}
		// find pool object
		var pool *Pool
		for idx, p := range pools {
			if p.ID == it.poolID {
				pool = &pools[idx]
				break
			}
		}
		if pool == nil {
			continue
		}
		available := pool.MaxCapacity - allocations[it.poolID]
		if available <= 0 {
			reasons = append(reasons, "pool "+it.poolID+" is at max capacity")
			continue
		}
		grant := it.incCap
		if grant > available {
			grant = available
		}
		if grant > remaining {
			grant = remaining
		}
		if grant <= 0 {
			continue
		}
		allocations[it.poolID] += grant
		remaining -= grant
		allocatedSegment[it.poolID] = true
	}

	// Final sanity: no over‑max
	for _, p := range pools {
		if allocations[p.ID] > p.MaxCapacity {
			return nil, 0, nil, errors.New("allocation exceeded max for pool " + p.ID)
		}
	}

	cash := cashReserve + remaining
	return allocations, cash, reasons, nil
}
