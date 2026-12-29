package strategy

import (
	"errors"
	"fmt"
	"sort"
	"strings"
	"unicode/utf8"
)

// Segment is marginal additional capacity above the pool minimum;
// capacities are nonnegative and marginal benefits non-increasing.
type Segment struct {
	IncrementalCapacity int
	MarginalBP          int
}
type Pool struct {
	ID                       string
	MinCapacity, MaxCapacity int
	Segments                 []Segment
}

const sn10MaxPools = 1024
const sn10MaxSegments = 32768

func sn10ValidPoolID(id string) bool {
	if len(id) == 0 || len(id) > 128 || strings.TrimSpace(id) != id || !utf8.ValidString(id) {
		return false
	}
	for _, r := range id {
		if r < 32 || r == 127 {
			return false
		}
	}
	return true
}

// AllocateSturdyBudget first satisfies all mandatory minima and cash floor,
// then fills every positive marginal segment by benefit descending, ties
// by pool ID then original segment index. Segments are incremental capacity;
// declared maximum clips the final grant. Unspent capacity remains cash.
// Budget units are synthetic integer amounts, not real allocation advice.
func AllocateSturdyBudget(pools []Pool, totalBudget, cashReserve int) (map[string]int, int, []string, error) {
	invalid := func() (map[string]int, int, []string, error) {
		return nil, 0, nil, errors.New("invalid allocation budget, segment or pool declaration")
	}
	if len(pools) == 0 || len(pools) > sn10MaxPools || totalBudget < 0 || cashReserve < 0 || cashReserve > totalBudget {
		return invalid()
	}
	type item struct {
		pool           string
		index, cap, bp int
	}
	maxInt := int(^uint(0) >> 1)
	remaining := totalBudget - cashReserve
	alloc := make(map[string]int, len(pools))
	maxByID := make(map[string]int, len(pools))
	items := make([]item, 0)
	count := 0
	for _, p := range pools {
		if !sn10ValidPoolID(p.ID) || p.MinCapacity < 0 || p.MaxCapacity < p.MinCapacity || len(p.Segments) > sn10MaxSegments-count {
			return invalid()
		}
		if _, ok := alloc[p.ID]; ok {
			return invalid()
		}
		if p.MinCapacity > remaining {
			return invalid()
		}
		remaining -= p.MinCapacity
		alloc[p.ID] = p.MinCapacity
		maxByID[p.ID] = p.MaxCapacity
		count += len(p.Segments)
		sumCap := 0
		for j, s := range p.Segments {
			if s.IncrementalCapacity < 0 || s.IncrementalCapacity > maxInt-sumCap || (j > 0 && s.MarginalBP > p.Segments[j-1].MarginalBP) {
				return invalid()
			}
			sumCap += s.IncrementalCapacity
			if s.MarginalBP > 0 && s.IncrementalCapacity > 0 {
				items = append(items, item{p.ID, j, s.IncrementalCapacity, s.MarginalBP})
			}
		}
	}
	sort.Slice(items, func(i, j int) bool {
		a, b := items[i], items[j]
		if a.bp != b.bp {
			return a.bp > b.bp
		}
		if a.pool != b.pool {
			return a.pool < b.pool
		}
		return a.index < b.index
	})
	reasons := make([]string, 0)
	for _, it := range items {
		if remaining == 0 {
			break
		}
		available := maxByID[it.pool] - alloc[it.pool]
		grant := it.cap
		if grant > available {
			grant = available
		}
		if grant > remaining {
			grant = remaining
		}
		if grant > 0 {
			alloc[it.pool] += grant
			remaining -= grant
			reasons = append(reasons, fmt.Sprintf("pool %s segment %d grant %d", it.pool, it.index, grant))
		}
	}
	// All arithmetic is bounded by the original budget or per-pool maximum,
	// hence reserve+remaining cannot overflow. Verify conservation with subtraction.
	cash := cashReserve + remaining
	left := totalBudget - cash
	for _, v := range alloc {
		if v > left {
			return invalid()
		}
		left -= v
	}
	if left != 0 {
		return invalid()
	}
	return alloc, cash, reasons, nil
}
