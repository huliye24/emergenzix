package strategy

import (
	"fmt"
	"math"
)

// All costs are nonnegative work units from caller receipts, not elapsed time.
type KILPRN05Rule struct {
	ID              string
	Requires        []string
	IndependentPure bool
}
type KILPRN05Receipt struct {
	Candidate, Rule, Verdict string
	WorkKnown                bool
	Work                     uint64
}
type KILPRN05Plan struct {
	Candidates  []string
	Rules       []KILPRN05Rule
	Orders      [][]string
	ActualOrder int
	MaxWork     uint64
}
type KILPRN05OrderResult struct {
	IncrementalReject, IncrementalUnknown, IncrementalGuard []int
	Admitted                                                []string
	Work                                                    uint64
	WorkKnown                                               bool
}
type KILPRN05Result struct {
	// Overlap counts observed co-rejects, a lower bound whenever any verdict is UNKNOWN/GUARD.
	Overlap                         [][]int
	OverlapLowerBound               bool
	AmbiguousUnique, Unknown, Guard []int
	// Census is the immutable row-major copy of all candidate/rule receipts in frozen order.
	Census               []KILPRN05Receipt
	ActualOrder          int
	Unique               []int
	Orders               []KILPRN05OrderResult
	ActualWork           uint64
	ActualKnown          bool
	CostIsModeled        bool
	InvariantEstablished bool
}

// The actual measured work is a separate receipt, never derived from counterfactual sums.
func KILPRN05Audit(p KILPRN05Plan, receipts []KILPRN05Receipt, actualKnown bool, actualWork uint64) (KILPRN05Result, error) {
	bad := func() (KILPRN05Result, error) { return KILPRN05Result{}, fmt.Errorf("invalid frozen overlap evidence") }
	n, m, k := len(p.Candidates), len(p.Rules), len(p.Orders)
	if n < 1 || n > 4096 || m < 1 || m > 64 || k < 1 || k > 64 || len(receipts) != n*m || p.ActualOrder < 0 || p.ActualOrder >= k || p.MaxWork == 0 || (!actualKnown && actualWork != 0) || actualWork > p.MaxWork {
		return bad()
	}
	ci, ri := map[string]int{}, map[string]int{}
	for i, id := range p.Candidates {
		if id == "" || len(id) > 128 {
			return bad()
		}
		if _, ok := ci[id]; ok {
			return bad()
		}
		ci[id] = i
	}
	pure := true
	for i, r := range p.Rules {
		if r.ID == "" || len(r.ID) > 128 || len(r.Requires) > m {
			return bad()
		}
		if _, ok := ri[r.ID]; ok {
			return bad()
		}
		ri[r.ID] = i
		pure = pure && r.IndependentPure && len(r.Requires) == 0
	}
	orders := make([][]int, k)
	for i, o := range p.Orders {
		if len(o) != m {
			return bad()
		}
		seen := map[int]bool{}
		for _, id := range o {
			if len(id) == 0 || len(id) > 128 {
				return bad()
			}
			j, ok := ri[id]
			if !ok || seen[j] {
				return bad()
			}
			deps := map[int]bool{}
			for _, d := range p.Rules[j].Requires {
				if len(d) == 0 || len(d) > 128 {
					return bad()
				}
				h, ok := ri[d]
				if !ok || !seen[h] || deps[h] {
					return bad()
				}
				deps[h] = true
			}
			seen[j] = true
			orders[i] = append(orders[i], j)
		}
	}
	matrix := make([]KILPRN05Receipt, n*m)
	present := make([]bool, n*m)
	var total uint64
	complete := true
	for _, r := range receipts {
		if len(r.Candidate) == 0 || len(r.Candidate) > 128 || len(r.Rule) == 0 || len(r.Rule) > 128 {
			return bad()
		}
		i, ok := ci[r.Candidate]
		j, ok2 := ri[r.Rule]
		if !ok || !ok2 {
			return bad()
		}
		idx := i*m + j
		if present[idx] || (!r.WorkKnown && r.Work != 0) {
			return bad()
		}
		switch r.Verdict {
		case "PASS", "REJECT":
		case "UNKNOWN", "GUARD":
			complete = false
		default:
			return bad()
		}
		if r.WorkKnown {
			if math.MaxUint64-total < r.Work || r.Work > p.MaxWork-total {
				return bad()
			}
			total += r.Work
		}
		matrix[idx] = r
		present[idx] = true
	}
	out := KILPRN05Result{Overlap: make([][]int, m), Unique: make([]int, m), Orders: make([]KILPRN05OrderResult, k), ActualWork: actualWork, ActualKnown: actualKnown, CostIsModeled: true, InvariantEstablished: pure && complete, OverlapLowerBound: !complete, AmbiguousUnique: make([]int, m), Unknown: make([]int, m), Guard: make([]int, m), Census: matrix, ActualOrder: p.ActualOrder}
	for j := range out.Overlap {
		out.Overlap[j] = make([]int, m)
	}
	for i := 0; i < n; i++ {
		count, last := 0, 0
		unresolved := false
		for j := 0; j < m; j++ {
			if matrix[i*m+j].Verdict == "UNKNOWN" {
				out.Unknown[j]++
				unresolved = true
			}
			if matrix[i*m+j].Verdict == "GUARD" {
				out.Guard[j]++
				unresolved = true
			}
			if matrix[i*m+j].Verdict != "REJECT" {
				continue
			}
			count++
			last = j
			for h := 0; h < m; h++ {
				if matrix[i*m+h].Verdict == "REJECT" {
					out.Overlap[j][h]++
				}
			}
		}
		if count == 1 {
			if unresolved {
				out.AmbiguousUnique[last]++
			} else {
				out.Unique[last]++
			}
		}
	}
	for a, order := range orders {
		r := KILPRN05OrderResult{IncrementalReject: make([]int, m), IncrementalUnknown: make([]int, m), IncrementalGuard: make([]int, m), WorkKnown: true}
		for i, id := range p.Candidates {
			admit := true
			for _, j := range order {
				v := matrix[i*m+j]
				if v.WorkKnown {
					r.Work += v.Work
				} else {
					r.WorkKnown = false
				}
				switch v.Verdict {
				case "REJECT":
					r.IncrementalReject[j]++
					admit = false
				case "UNKNOWN":
					r.IncrementalUnknown[j]++
					admit = false
				case "GUARD":
					r.IncrementalGuard[j]++
					admit = false
				}
				if !admit {
					break
				}
			}
			if admit {
				r.Admitted = append(r.Admitted, id)
			}
		}
		out.Orders[a] = r
	}
	return out, nil
}
