package strategy

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math/big"
	"sort"
)

const KILSN07MaxGroups = 32
const KILSN07MaxAtom int64 = 1000000000000

type KILSN07Window struct {
	ID         string
	Start, End int64
}
type KILSN07Plan struct {
	Scope, Candidate, Baseline, DatasetSHA, MetricSHA, CostSHA, Unit, Weighting string
	Seeds                                                                       []string
	Windows                                                                     []KILSN07Window
	FrozenAt, Cutoff                                                            int64
	MinSeeds, MinWindows                                                        int
}
type KILSN07Receipt struct {
	PlanSHA, Seed, Window, Arm, Status string
	AvailableAt, LossAtoms, CostAtoms  int64
}
type KILSN07Cell struct {
	Seed, Window                    string
	CandidateStatus, BaselineStatus string
	Known                           bool
	Lift                            int64
}
type KILSN07Sensitivity struct {
	Group, ID, MeanLift, Change string
	SignChanged                 bool
	Support                     int
}
type KILSN07Report struct {
	PlanSHA, Status, MeanLift, MedianLift                                                                    string
	ExpectedCells, KnownCells, UnknownCells, FailedArms, MissingArms, ExplicitUnknownArms                    int
	WorstLift                                                                                                int64
	SeedReversals, SeedComparablePairs, SeedTiePairs, WindowReversals, WindowComparablePairs, WindowTiePairs int
	SeedReversalRate, WindowReversalRate                                                                     string
	SharedWindowDependence, OverlapWindowDependence, RepeatedSeedDependence, ActualVerified                  bool
	Cells                                                                                                    []KILSN07Cell
	LeaveOneOut                                                                                              []KILSN07Sensitivity
}

func KILSN07DigestOK(s string) bool {
	if len(s) != 64 {
		return false
	}
	b, e := hex.DecodeString(s)
	return e == nil && hex.EncodeToString(b) == s && s != "0000000000000000000000000000000000000000000000000000000000000000"
}
func KILSN07Token(s string) bool {
	if len(s) == 0 || len(s) > 64 {
		return false
	}
	for _, c := range s {
		if !(c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '_') {
			return false
		}
	}
	return true
}
func KILSN07Digest(p KILSN07Plan) string {
	if p.Scope != "SYNTHETIC_DEVELOPMENT" || !KILSN07DigestOK(p.Candidate) || !KILSN07DigestOK(p.Baseline) || p.Candidate == p.Baseline || !KILSN07DigestOK(p.DatasetSHA) || !KILSN07DigestOK(p.MetricSHA) || !KILSN07DigestOK(p.CostSHA) || !KILSN07Token(p.Unit) || p.Weighting != "EQUAL_CELL" || p.FrozenAt <= 0 || p.Cutoff < p.FrozenAt || p.MinSeeds < 2 || p.MinWindows < 2 || p.MinSeeds > KILSN07MaxGroups || p.MinWindows > KILSN07MaxGroups || len(p.Seeds) == 0 || len(p.Windows) == 0 || len(p.Seeds) > KILSN07MaxGroups || len(p.Windows) > KILSN07MaxGroups {
		return ""
	}
	m := map[string]bool{}
	for _, s := range p.Seeds {
		if !KILSN07Token(s) || m[s] {
			return ""
		}
		m[s] = true
	}
	m = map[string]bool{}
	for _, w := range p.Windows {
		if !KILSN07Token(w.ID) || m[w.ID] || w.Start <= p.FrozenAt || w.End <= w.Start {
			return ""
		}
		m[w.ID] = true
	}
	b, _ := json.Marshal(p)
	h := sha256.Sum256(append([]byte("KILSN07/plan/v1\x00"), b...))
	return hex.EncodeToString(h[:])
}
func kilSN07Sign(v int64) int {
	if v > 0 {
		return 1
	}
	if v < 0 {
		return -1
	}
	return 0
}
func kilSN07Ratio(a, b int64) string {
	if b <= 0 {
		return ""
	}
	return big.NewRat(a, b).RatString()
}
func kilSN07Pairs(a, b int64, rev, comparable, ties *int) {
	x, y := kilSN07Sign(a), kilSN07Sign(b)
	if x == 0 || y == 0 {
		*ties++
		return
	}
	*comparable++
	if x != y {
		*rev++
	}
}

// Evaluate a frozen complete candidate/baseline grid, lower loss plus
// nonnegative declared cost in one common unit. All stability quantities
// are descriptive equal-cell statistics, not independent-sample inference.
func KILSN07Audit(p KILSN07Plan, receipts []KILSN07Receipt) (KILSN07Report, error) {
	fail := func() (KILSN07Report, error) { return KILSN07Report{}, fmt.Errorf("INVALID synthetic stability grid") }
	h := KILSN07Digest(p)
	if h == "" || len(receipts) > 2*KILSN07MaxGroups*KILSN07MaxGroups {
		return fail()
	}
	s, w := map[string]int{}, map[string]int{}
	for i, id := range p.Seeds {
		s[id] = i
	}
	for i, v := range p.Windows {
		w[v.ID] = i
	}
	n, m := len(p.Seeds), len(p.Windows)
	by := map[[3]int]KILSN07Receipt{}
	for _, v := range receipts {
		if v.AvailableAt > p.Cutoff {
			continue
		}
		if !KILSN07Token(v.Seed) || !KILSN07Token(v.Window) || v.PlanSHA != h {
			return fail()
		}
		i, ok := s[v.Seed]
		j, ok2 := w[v.Window]
		if !ok || !ok2 {
			return fail()
		}
		arm := 0
		if v.Arm == p.Baseline {
			arm = 1
		} else if v.Arm != p.Candidate {
			return fail()
		}
		key := [3]int{i, j, arm}
		// No-receipt placeholders cannot reserve the cell or collide with
		// an actually visible observation, regardless of transport order.
		if v.Status == "UNKNOWN" && v.AvailableAt == 0 {
			if v.LossAtoms != 0 || v.CostAtoms != 0 {
				return fail()
			}
			continue
		}
		if _, ok := by[key]; ok {
			return fail()
		}
		if v.AvailableAt < p.Windows[j].End {
			return fail()
		}
		switch v.Status {
		case "KNOWN":
			if v.LossAtoms < 0 || v.LossAtoms > KILSN07MaxAtom || v.CostAtoms < 0 || v.CostAtoms > KILSN07MaxAtom {
				return fail()
			}
		case "FAILED", "UNKNOWN":
			if v.LossAtoms != 0 || v.CostAtoms != 0 {
				return fail()
			}
		default:
			return fail()
		}
		by[key] = v
	}
	r := KILSN07Report{PlanSHA: h, Status: "UNKNOWN_INCOMPLETE_GRID", ExpectedCells: n * m, SharedWindowDependence: n > 1, RepeatedSeedDependence: m > 1}
	for i := 0; i < m; i++ {
		for j := 0; j < i; j++ {
			a, b := p.Windows[i], p.Windows[j]
			if a.Start < b.End && b.Start < a.End {
				r.OverlapWindowDependence = true
			}
		}
	}
	lifts := make([]int64, n*m)
	var sum int64
	for i, id := range p.Seeds {
		for j, win := range p.Windows {
			a, ao := by[[3]int{i, j, 0}]
			b, bo := by[[3]int{i, j, 1}]
			q := KILSN07Cell{Seed: id, Window: win.ID, CandidateStatus: "MISSING", BaselineStatus: "MISSING"}
			if ao {
				q.CandidateStatus = a.Status
			}
			if bo {
				q.BaselineStatus = b.Status
			}
			for _, st := range []string{q.CandidateStatus, q.BaselineStatus} {
				switch st {
				case "MISSING":
					r.MissingArms++
				case "FAILED":
					r.FailedArms++
				case "UNKNOWN":
					r.ExplicitUnknownArms++
				}
			}
			if ao && bo && a.Status == "KNOWN" && b.Status == "KNOWN" {
				q.Known = true
				q.Lift = b.LossAtoms + b.CostAtoms - a.LossAtoms - a.CostAtoms
				lifts[i*m+j] = q.Lift
				sum += q.Lift
				r.KnownCells++
			} else {
				r.UnknownCells++
			}
			r.Cells = append(r.Cells, q)
		}
	}
	if n < p.MinSeeds || m < p.MinWindows {
		r.Status = "UNKNOWN_INSUFFICIENT_DECLARED_GROUPS"
		return r, nil
	}
	if r.UnknownCells != 0 {
		return r, nil
	}
	r.Status = "COMPLETE_SYNTHETIC_STABILITY"
	r.MeanLift = kilSN07Ratio(sum, int64(n*m))
	sorted := append([]int64(nil), lifts...)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i] < sorted[j] })
	r.WorstLift = sorted[0]
	r.MedianLift = kilSN07Ratio(sorted[(len(sorted)-1)/2]+sorted[len(sorted)/2], 2)
	for j := 0; j < m; j++ {
		for i := 0; i < n; i++ {
			for k := i + 1; k < n; k++ {
				kilSN07Pairs(lifts[i*m+j], lifts[k*m+j], &r.SeedReversals, &r.SeedComparablePairs, &r.SeedTiePairs)
			}
		}
	}
	for i := 0; i < n; i++ {
		for j := 0; j < m; j++ {
			for k := j + 1; k < m; k++ {
				kilSN07Pairs(lifts[i*m+j], lifts[i*m+k], &r.WindowReversals, &r.WindowComparablePairs, &r.WindowTiePairs)
			}
		}
	}
	r.SeedReversalRate = kilSN07Ratio(int64(r.SeedReversals), int64(r.SeedComparablePairs))
	r.WindowReversalRate = kilSN07Ratio(int64(r.WindowReversals), int64(r.WindowComparablePairs))
	full := big.NewRat(sum, int64(n*m))
	add := func(group, id string, removed int64, count int) {
		v := big.NewRat(sum-removed, int64(count))
		r.LeaveOneOut = append(r.LeaveOneOut, KILSN07Sensitivity{group, id, v.RatString(), new(big.Rat).Sub(v, full).RatString(), v.Sign() != full.Sign(), count})
	}
	for i, id := range p.Seeds {
		var removed int64
		for j := 0; j < m; j++ {
			removed += lifts[i*m+j]
		}
		add("SEED", id, removed, (n-1)*m)
	}
	for j, v := range p.Windows {
		var removed int64
		for i := 0; i < n; i++ {
			removed += lifts[i*m+j]
		}
		add("WINDOW", v.ID, removed, n*(m-1))
	}
	return r, nil
}
