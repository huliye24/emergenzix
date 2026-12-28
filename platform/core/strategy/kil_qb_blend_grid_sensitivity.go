package strategy

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"math/big"
	"sort"
	"strings"
)

// KILQB02 is retrospective sensitivity of a frozen synthetic/development
// reward census, not an MCTS rerun, policy-path change or coefficient chooser.
const KILQB02MaxNodes = 32
const KILQB02MaxCells = 64
const KILQB02MaxAttempts = 4096

type KILQB02Identity struct{ Scope, Dataset, Source, Evaluator, RewardVersion string }
type KILQB02Config struct {
	Beta float64
	K    int
}
type KILQB02Opportunity struct {
	AttemptID string
	At        int64
}
type KILQB02NodePlan struct {
	NodeID, StateSHA string
	BaseReward       float64
	Opportunities    []KILQB02Opportunity
}
type KILQB02Plan struct {
	Identity         KILQB02Identity
	FrozenAt, Cutoff int64
	MinSupport       int
	Grid             []KILQB02Config
	Nodes            []KILQB02NodePlan
}
type KILQB02Receipt struct {
	Identity                                                 KILQB02Identity
	PlanSHA, NodeID, StateSHA, AttemptID, TerminalID, Status string
	AvailableAt                                              int64
	Reward                                                   float64
}
type KILQB02NodeResult struct {
	NodeID, StateSHA                                                     string
	Expected, Known, Invalid, Failed, Unknown, Missing, DuplicateRetries int
	ObservedIDs                                                          []string
	FullMeanKnown                                                        bool
	FullMeanReference                                                    float64
}
type KILQB02Cell struct {
	NodeID                 string
	Config                 KILQB02Config
	EffectiveK             int
	Status                 string
	ScoreKnown, RankKnown  bool
	Score, TopMean, TopMax float64
	ExactScore             string
	Rank                   int
}
type KILQB02Sensitivity struct {
	NodeID                    string
	KnownCells, ExpectedCells int
	RangeKnown                bool
	ScoreRange                float64
}
type KILQB02Pair struct {
	A, B                                              string
	Compared, Expected                                int
	ReversalObserved, TieTransitionObserved, Complete bool
}
type KILQB02Report struct {
	Identity                        KILQB02Identity
	PlanSHA, Status, Interpretation string
	Nodes                           []KILQB02NodeResult
	Cells                           []KILQB02Cell
	Sensitivity                     []KILQB02Sensitivity
	Pairs                           []KILQB02Pair
}

func KILQB02Token(s string) bool   { return len(s) > 0 && len(s) <= 128 && strings.TrimSpace(s) == s }
func KILQB02Finite(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) && math.Abs(v) <= 1e6 }
func KILQB02PlanDigest(p KILQB02Plan) string {
	id := p.Identity
	if (id.Scope != "SYNTHETIC" && id.Scope != "OFFLINE_DEVELOPMENT") || !KILQB02Token(id.Dataset) || !KILQB02Token(id.Source) || !KILQB02Token(id.Evaluator) || !KILQB02Token(id.RewardVersion) || p.FrozenAt < 0 || p.Cutoff <= p.FrozenAt || p.MinSupport < 1 || p.MinSupport > KILQB02MaxAttempts || len(p.Grid) < 1 || len(p.Grid) > KILQB02MaxCells || len(p.Nodes) < 1 || len(p.Nodes) > KILQB02MaxNodes {
		return ""
	}
	cells := map[KILQB02Config]bool{}
	for _, g := range p.Grid {
		if !KILQB02Finite(g.Beta) || g.Beta < 0 || g.Beta > 1 || g.K < 1 || g.K > KILQB02MaxAttempts || cells[g] {
			return ""
		}
		cells[g] = true
	}
	nodes := map[string]bool{}
	attempts := map[string]bool{}
	total := 0
	for _, n := range p.Nodes {
		if !KILQB02Token(n.NodeID) || !KILQB02Token(n.StateSHA) || !KILQB02Finite(n.BaseReward) || nodes[n.NodeID] || len(n.Opportunities) > KILQB02MaxAttempts-total {
			return ""
		}
		nodes[n.NodeID] = true
		total += len(n.Opportunities)
		last := int64(0)
		for _, a := range n.Opportunities {
			if !KILQB02Token(a.AttemptID) || attempts[a.AttemptID] || a.At <= p.FrozenAt || a.At > p.Cutoff || a.At < last {
				return ""
			}
			last = a.At
			attempts[a.AttemptID] = true
		}
	}
	body, e := json.Marshal(p)
	if e != nil {
		return ""
	}
	h := sha256.Sum256(append([]byte("KILQB02-frozen-grid-v1\x00"), body...))
	return hex.EncodeToString(h[:])
}
func kILQB02rat(v float64) *big.Rat { return new(big.Rat).SetFloat64(v) }
func kILQB02float(q *big.Rat) (float64, bool) {
	v, _ := q.Float64()
	return v, !math.IsNaN(v) && !math.IsInf(v, 0) && (v != 0 || q.Sign() == 0)
}
func KILQB02AuditGrid(p KILQB02Plan, receipts []KILQB02Receipt) (KILQB02Report, error) {
	var z KILQB02Report
	planSHA := KILQB02PlanDigest(p)
	if planSHA == "" || len(receipts) > 2*KILQB02MaxAttempts {
		return z, fmt.Errorf("invalid frozen grid")
	}
	nodes := map[string]KILQB02NodePlan{}
	slots := map[string]map[string]KILQB02Opportunity{}
	for _, n := range p.Nodes {
		nodes[n.NodeID] = n
		slots[n.NodeID] = map[string]KILQB02Opportunity{}
		for _, a := range n.Opportunities {
			slots[n.NodeID][a.AttemptID] = a
		}
	}
	by := map[string]map[string]KILQB02Receipt{}
	dups := map[string]int{}
	terminals := map[[2]string]bool{}
	for _, a := range receipts {
		// Future receipts are indistinguishable from omitted history.
		if a.AvailableAt > p.Cutoff {
			continue
		}
		n, ok := nodes[a.NodeID]
		op, exists := slots[a.NodeID][a.AttemptID]
		if !ok || !exists || a.Identity != p.Identity || a.PlanSHA != planSHA || a.StateSHA != n.StateSHA || a.AvailableAt < op.At {
			return z, fmt.Errorf("invalid grid receipt identity/time")
		}
		m := by[a.NodeID]
		if m == nil {
			m = map[string]KILQB02Receipt{}
			by[a.NodeID] = m
		}
		if old, exists := m[a.AttemptID]; exists {
			if old != a {
				return z, fmt.Errorf("conflicting retry")
			}
			dups[a.NodeID]++
			continue
		}
		switch a.Status {
		case "KNOWN", "FAILED":
			key := [2]string{a.NodeID, a.TerminalID}
			if !KILQB02Token(a.TerminalID) || terminals[key] {
				return z, fmt.Errorf("duplicate terminal or absent identity")
			}
			terminals[key] = true
		case "INVALID", "UNKNOWN":
			if a.TerminalID != "" {
				return z, fmt.Errorf("unexpected terminal")
			}
		default:
			return z, fmt.Errorf("invalid receipt status")
		}
		if !KILQB02Finite(a.Reward) || (a.Status != "KNOWN" && a.Reward != 0) {
			return z, fmt.Errorf("invalid reward")
		}
		m[a.AttemptID] = a
	}
	r := KILQB02Report{Identity: p.Identity, PlanSHA: planSHA, Status: "COMPLETE_RETROSPECTIVE_GRID", Interpretation: "NO_SEARCH_RERUN_NO_POLICY_OR_PRODUCTION_SELECTION"}
	nn := append([]KILQB02NodePlan(nil), p.Nodes...)
	sort.Slice(nn, func(i, j int) bool { return nn[i].NodeID < nn[j].NodeID })
	// A node's one deduplicated reward set is shared by every grid cell.
	// Failed/invalid/unknown/missing rows remain denominators and keep cells
	// UNKNOWN rather than silently selecting a known-success-only distribution.
	rewards := make([][]float64, len(nn))
	prefix := make([][]*big.Rat, len(nn))
	for i, n := range nn {
		q := KILQB02NodeResult{NodeID: n.NodeID, StateSHA: n.StateSHA, Expected: len(n.Opportunities), DuplicateRetries: dups[n.NodeID]}
		for _, op := range n.Opportunities {
			a, ok := by[n.NodeID][op.AttemptID]
			if !ok {
				q.Missing++
				continue
			}
			q.ObservedIDs = append(q.ObservedIDs, a.AttemptID)
			switch a.Status {
			case "KNOWN":
				q.Known++
				rewards[i] = append(rewards[i], a.Reward)
			case "FAILED":
				q.Failed++
			case "INVALID":
				q.Invalid++
			case "UNKNOWN":
				q.Unknown++
			}
		}
		sort.Slice(rewards[i], func(a, b int) bool { return rewards[i][a] > rewards[i][b] })
		prefix[i] = make([]*big.Rat, len(rewards[i])+1)
		prefix[i][0] = new(big.Rat)
		for j, v := range rewards[i] {
			prefix[i][j+1] = new(big.Rat).Add(prefix[i][j], kILQB02rat(v))
		}
		if q.Known == q.Expected && q.Known >= p.MinSupport {
			mean := new(big.Rat).Quo(prefix[i][q.Known], big.NewRat(int64(q.Known), 1))
			mean.Add(mean, kILQB02rat(n.BaseReward))
			var ok bool
			q.FullMeanReference, ok = kILQB02float(mean)
			if !ok {
				return z, fmt.Errorf("unrepresentable reference")
			}
			q.FullMeanKnown = true
		}
		r.Nodes = append(r.Nodes, q)
	}
	type kILQB02ExactCell struct {
		q     KILQB02Cell
		score *big.Rat
	}
	all := make([][]kILQB02ExactCell, len(p.Grid))
	for g, config := range p.Grid {
		all[g] = make([]kILQB02ExactCell, len(nn))
		known := []int{}
		for i, n := range nn {
			q := KILQB02Cell{NodeID: n.NodeID, Config: config, EffectiveK: config.K, Status: "UNKNOWN_INCOMPLETE_CENSUS_OR_SUPPORT"}
			nr := r.Nodes[i]
			if q.EffectiveK > nr.Known {
				q.EffectiveK = nr.Known
			}
			if nr.FullMeanKnown && nr.Known >= config.K {
				mean := new(big.Rat).Quo(prefix[i][config.K], big.NewRat(int64(config.K), 1))
				max := kILQB02rat(rewards[i][0])
				beta := kILQB02rat(config.Beta)
				score := new(big.Rat).Add(new(big.Rat).Mul(beta, mean), new(big.Rat).Mul(new(big.Rat).Sub(big.NewRat(1, 1), beta), max))
				score.Add(score, kILQB02rat(n.BaseReward))
				var ok bool
				q.Score, ok = kILQB02float(score)
				if !ok {
					return z, fmt.Errorf("unrepresentable score")
				}
				q.TopMean, ok = kILQB02float(mean)
				if !ok {
					return z, fmt.Errorf("unrepresentable mean")
				}
				q.TopMax = rewards[i][0]
				q.ExactScore = score.RatString()
				q.ScoreKnown = true
				q.Status = "RETROSPECTIVE_ONLY"
				all[g][i].score = score
				known = append(known, i)
			} else {
				r.Status = "PARTIAL_OR_UNKNOWN_GRID"
			}
			all[g][i].q = q
		}
		if len(known) == len(nn) {
			sort.Slice(known, func(i, j int) bool { return all[g][known[i]].score.Cmp(all[g][known[j]].score) > 0 })
			rank := 1
			for j, i := range known {
				if j > 0 && all[g][known[j-1]].score.Cmp(all[g][i].score) != 0 {
					rank = j + 1
				}
				all[g][i].q.RankKnown = true
				all[g][i].q.Rank = rank
			}
		}
		for _, cell := range all[g] {
			r.Cells = append(r.Cells, cell.q)
		}
	}
	for i, n := range nn {
		q := KILQB02Sensitivity{NodeID: n.NodeID, ExpectedCells: len(p.Grid)}
		var low, high *big.Rat
		for g := range all {
			v := all[g][i].score
			if v == nil {
				continue
			}
			q.KnownCells++
			if low == nil || v.Cmp(low) < 0 {
				low = v
			}
			if high == nil || v.Cmp(high) > 0 {
				high = v
			}
		}
		if q.KnownCells == q.ExpectedCells {
			var ok bool
			q.ScoreRange, ok = kILQB02float(new(big.Rat).Sub(high, low))
			if !ok {
				return z, fmt.Errorf("unrepresentable sensitivity")
			}
			q.RangeKnown = true
		}
		r.Sensitivity = append(r.Sensitivity, q)
	}
	for i := 0; i < len(nn); i++ {
		for j := i + 1; j < len(nn); j++ {
			q := KILQB02Pair{A: nn[i].NodeID, B: nn[j].NodeID, Expected: len(p.Grid)}
			pos, neg, tie := false, false, false
			for g := range all {
				a, b := all[g][i].score, all[g][j].score
				if a == nil || b == nil {
					continue
				}
				q.Compared++
				d := a.Cmp(b)
				pos = pos || d > 0
				neg = neg || d < 0
				tie = tie || d == 0
			}
			q.ReversalObserved = pos && neg
			q.TieTransitionObserved = tie && (pos || neg)
			q.Complete = q.Compared == q.Expected
			r.Pairs = append(r.Pairs, q)
		}
	}
	return r, nil
}
