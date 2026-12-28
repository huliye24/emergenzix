package strategy

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"strings"
)

// KILQB03 audits matched opportunity counts only. It neither evaluates
// financial rewards nor computes or selects a new search value.
const KILQB03MaxAttempts = 4096
const KILQB03MaxNodes = 32

type KILQB03Identity struct{ Scope, Dataset, Source, EvaluationVersion, RewardContract string }
type KILQB03Opportunity struct {
	Key, AttemptID string
	At             int64
}
type KILQB03NodePlan struct {
	NodeID, StateSHA                           string
	WindowStart, WindowEnd, Cutoff, CostBudget int64
	DepthBudget                                int
	Opportunities                              []KILQB03Opportunity // frozen chronological eligibility, not only successful visits
}
type KILQB03Plan struct {
	Identity         KILQB03Identity
	FrozenAt, Cutoff int64
	Quota, K         int
	Mode             string // MATCHED_PREFIX or SEEDED_MATCHED_SUBSAMPLE
	Seed             uint64
	Nodes            []KILQB03NodePlan
}
type KILQB03Attempt struct {
	Identity                                                      KILQB03Identity
	PlanSHA, NodeID, StateSHA, Key, AttemptID, TerminalID, Status string
	AvailableAt, Cost                                             int64
	Depth                                                         int
	Reward                                                        float64
}
type KILQB03NodeReport struct {
	NodeID, StateSHA, Status                                                               string
	Expected, DistinctTerminal, Known, Invalid, Failed, Unknown, Missing, DuplicateRetries int
	MatchedExpected, MatchedKnown, MatchedCensored                                         int
	Cost, MatchedCost                                                                      int64
	MatchedAttemptIDs                                                                      []string // all planned selections, including missing
	MatchedKnownIDs                                                                        []string
	FullMaxKnown, MatchedMaxKnown                                                          bool
	FullMax, MatchedMax                                                                    float64
}
type KILQB03Report struct {
	Identity               KILQB03Identity
	PlanSHA                string
	FrozenAt, Cutoff       int64
	Quota, K               int
	Mode                   string
	Seed                   uint64
	Status, Interpretation string
	MatchedOpportunityKeys []string
	Nodes                  []KILQB03NodeReport
	Comparable             bool
}

func KILQB03Token(s string) bool  { return len(s) > 0 && len(s) <= 128 && strings.TrimSpace(s) == s }
func KILQB03Bound(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) && math.Abs(v) <= 1e6 }
func KILQB03Order(seed uint64, key string) [32]byte {
	var b [8]byte
	binary.BigEndian.PutUint64(b[:], seed)
	return sha256.Sum256(append(b[:], []byte(key)...))
}

// Canonical caller plan digest binds seed, matching rule, quotas, windows and ordered opportunity census; not source authentication.
func KILQB03PlanDigest(p KILQB03Plan) string {
	if len(p.Nodes) > KILQB03MaxNodes {
		return ""
	}
	total := 0
	for _, n := range p.Nodes {
		if len(n.Opportunities) > KILQB03MaxAttempts-total || !KILQB03Token(n.NodeID) || !KILQB03Token(n.StateSHA) {
			return ""
		}
		total += len(n.Opportunities)
		for _, a := range n.Opportunities {
			if !KILQB03Token(a.Key) || !KILQB03Token(a.AttemptID) {
				return ""
			}
		}
	}
	id := p.Identity
	if !KILQB03Token(id.Scope) || !KILQB03Token(id.Dataset) || !KILQB03Token(id.Source) || !KILQB03Token(id.EvaluationVersion) || !KILQB03Token(id.RewardContract) || !KILQB03Token(p.Mode) {
		return ""
	}
	b, e := json.Marshal(p)
	if e != nil {
		return ""
	}
	h := sha256.Sum256(append([]byte("KILQB03-matched-plan-v1\x00"), b...))
	return hex.EncodeToString(h[:])
}
func KILQB03AuditMatched(p KILQB03Plan, attempts []KILQB03Attempt) (KILQB03Report, error) {
	var z KILQB03Report
	id := p.Identity
	if (id.Scope != "SYNTHETIC" && id.Scope != "OFFLINE_DEVELOPMENT") || !KILQB03Token(id.Dataset) || !KILQB03Token(id.Source) || !KILQB03Token(id.EvaluationVersion) || !KILQB03Token(id.RewardContract) || p.FrozenAt < 0 || p.Cutoff <= p.FrozenAt || p.Quota < 1 || p.Quota > KILQB03MaxAttempts || p.K < 1 || p.K > KILQB03MaxAttempts || (p.Mode != "MATCHED_PREFIX" && p.Mode != "SEEDED_MATCHED_SUBSAMPLE") || len(p.Nodes) < 2 || len(p.Nodes) > KILQB03MaxNodes || len(attempts) > 2*KILQB03MaxAttempts {
		return z, fmt.Errorf("invalid matched plan")
	}
	nodes := map[string]KILQB03NodePlan{}
	byPlan := map[string]map[string]KILQB03Opportunity{}
	allAttempts := map[string]bool{}
	total := 0
	for _, n := range p.Nodes {
		if !KILQB03Token(n.NodeID) || !KILQB03Token(n.StateSHA) || n.WindowStart <= p.FrozenAt || n.WindowEnd < n.WindowStart || n.Cutoff < n.WindowEnd || n.Cutoff > p.Cutoff || n.CostBudget <= 0 || n.CostBudget > 1e12 || n.DepthBudget <= 0 || n.DepthBudget > 1024 || len(n.Opportunities) > KILQB03MaxAttempts-total {
			return z, fmt.Errorf("invalid node budget/window")
		}
		total += len(n.Opportunities)
		if _, ok := nodes[n.NodeID]; ok {
			return z, fmt.Errorf("duplicate node")
		}
		nodes[n.NodeID] = n
		m := map[string]KILQB03Opportunity{}
		last := int64(0)
		for _, a := range n.Opportunities {
			if !KILQB03Token(a.Key) || !KILQB03Token(a.AttemptID) || allAttempts[a.AttemptID] || a.At < n.WindowStart || a.At > n.WindowEnd || a.At < last {
				return z, fmt.Errorf("invalid predeclared opportunity")
			}
			if _, ok := m[a.Key]; ok {
				return z, fmt.Errorf("duplicate opportunity")
			}
			allAttempts[a.AttemptID] = true
			m[a.Key] = a
			last = a.At
		}
		byPlan[n.NodeID] = m
	}
	planSHA := KILQB03PlanDigest(p)
	if planSHA == "" {
		return z, fmt.Errorf("invalid plan digest")
	}
	by := map[string]map[string]KILQB03Attempt{}
	terminals := map[[2]string]bool{}
	dups := map[string]int{}
	for _, a := range attempts {
		// Omit future receipts before any payload or census validation. Node identity is
		// used only to select its predeclared cutoff; unmatched identities use plan cutoff.
		if a.AvailableAt > p.Cutoff {
			continue
		}
		n, ok := nodes[a.NodeID]
		if ok && a.AvailableAt > n.Cutoff {
			continue
		}
		v, exists := byPlan[a.NodeID][a.Key]
		if !ok || !exists || a.Identity != id || a.PlanSHA != planSHA || a.StateSHA != n.StateSHA || a.AttemptID != v.AttemptID || a.AvailableAt < v.At || a.Cost < 0 || a.Cost > 1e9 || a.Depth < 0 || a.Depth > n.DepthBudget {
			return z, fmt.Errorf("invalid receipt identity/budget")
		}
		m := by[a.NodeID]
		if m == nil {
			m = map[string]KILQB03Attempt{}
			by[a.NodeID] = m
		}
		if old, exists := m[a.Key]; exists {
			if old != a {
				return z, fmt.Errorf("conflicting retry")
			}
			dups[a.NodeID]++
			continue
		}
		switch a.Status {
		case "KNOWN", "FAILED":
			if !KILQB03Token(a.TerminalID) || terminals[[2]string{a.NodeID, a.TerminalID}] {
				return z, fmt.Errorf("duplicate or absent terminal evaluation")
			}
			terminals[[2]string{a.NodeID, a.TerminalID}] = true
		case "INVALID", "UNKNOWN":
			if a.TerminalID != "" {
				return z, fmt.Errorf("nonterminal receipt claims terminal identity")
			}
		default:
			return z, fmt.Errorf("invalid status")
		}
		if !KILQB03Bound(a.Reward) || (a.Status != "KNOWN" && a.Reward != 0) {
			return z, fmt.Errorf("invalid observed reward")
		}
		m[a.Key] = a
	}
	nn := append([]KILQB03NodePlan(nil), p.Nodes...)
	sort.Slice(nn, func(i, j int) bool { return nn[i].NodeID < nn[j].NodeID })
	r := KILQB03Report{Identity: id, PlanSHA: planSHA, FrozenAt: p.FrozenAt, Cutoff: p.Cutoff, Quota: p.Quota, K: p.K, Mode: p.Mode, Seed: p.Seed, Status: "INCOMPARABLE_OR_CENSORED", Interpretation: "OPPORTUNITY_SUPPORT_DIAGNOSTIC_NOT_DISTRIBUTIONAL_OR_SEARCH_VALUE_PROOF"}
	base := nn[0]
	same := true
	for _, n := range nn[1:] {
		if n.WindowStart != base.WindowStart || n.WindowEnd != base.WindowEnd || n.Cutoff != base.Cutoff || n.CostBudget != base.CostBudget || n.DepthBudget != base.DepthBudget {
			same = false
		}
	}
	// Select from frozen plans, never from known outcomes. Prefix requires
	// exact shared first keys/times; seeded mode uses only common planned keys.
	matched := []KILQB03Opportunity{}
	if p.Mode == "MATCHED_PREFIX" {
		for i, v := range base.Opportunities {
			if i >= p.Quota {
				break
			}
			ok := true
			for _, n := range nn[1:] {
				if i >= len(n.Opportunities) || n.Opportunities[i].Key != v.Key || n.Opportunities[i].At != v.At {
					ok = false
					break
				}
			}
			if !ok {
				break
			}
			matched = append(matched, v)
		}
	} else {
		for _, v := range base.Opportunities {
			ok := true
			for _, n := range nn[1:] {
				a, exists := byPlan[n.NodeID][v.Key]
				if !exists || a.At != v.At {
					ok = false
					break
				}
			}
			if ok {
				matched = append(matched, v)
			}
		}
		sort.Slice(matched, func(i, j int) bool {
			a, b := KILQB03Order(p.Seed, matched[i].Key), KILQB03Order(p.Seed, matched[j].Key)
			return string(a[:]) < string(b[:]) || a == b && matched[i].Key < matched[j].Key
		})
		if len(matched) > p.Quota {
			matched = matched[:p.Quota]
		}
	}
	for _, v := range matched {
		r.MatchedOpportunityKeys = append(r.MatchedOpportunityKeys, v.Key)
	}
	complete := same && len(matched) == p.Quota && p.K <= p.Quota
	var firstCost int64
	firstMatchedCosts := map[string][2]int64{}
	for j, n := range nn {
		q := KILQB03NodeReport{NodeID: n.NodeID, StateSHA: n.StateSHA, Expected: len(n.Opportunities), MatchedExpected: len(matched), DuplicateRetries: dups[n.NodeID], Status: "UNKNOWN_OR_INSUFFICIENT"}
		for _, v := range n.Opportunities {
			a, ok := by[n.NodeID][v.Key]
			if !ok {
				q.Missing++
				continue
			}
			q.Cost += a.Cost
			switch a.Status {
			case "KNOWN":
				q.Known++
				q.DistinctTerminal++
				if !q.FullMaxKnown || a.Reward > q.FullMax {
					q.FullMaxKnown = true
					q.FullMax = a.Reward
				}
			case "FAILED":
				q.Failed++
				q.DistinctTerminal++
			case "INVALID":
				q.Invalid++
			case "UNKNOWN":
				q.Unknown++
			}
		}
		if q.Cost > n.CostBudget {
			return z, fmt.Errorf("aggregate budget exceeded")
		}
		for _, v := range matched {
			plan := byPlan[n.NodeID][v.Key]
			q.MatchedAttemptIDs = append(q.MatchedAttemptIDs, plan.AttemptID)
			a, ok := by[n.NodeID][v.Key]
			if ok {
				q.MatchedCost += a.Cost
				vCost := [2]int64{a.Cost, int64(a.Depth)}
				if j == 0 {
					firstMatchedCosts[v.Key] = vCost
				} else if old, ok := firstMatchedCosts[v.Key]; !ok || old != vCost {
					complete = false
				}
				if a.Status == "KNOWN" {
					q.MatchedKnown++
					q.MatchedKnownIDs = append(q.MatchedKnownIDs, a.AttemptID)
					if !q.MatchedMaxKnown || a.Reward > q.MatchedMax {
						q.MatchedMaxKnown = true
						q.MatchedMax = a.Reward
					}
				}
			}
		}
		q.MatchedCensored = q.MatchedExpected - q.MatchedKnown
		if q.MatchedKnown == p.Quota && p.K <= q.MatchedKnown && q.MatchedCost > 0 {
			q.Status = "MATCHED_SUPPORT_ONLY"
		} else {
			complete = false
		}
		if j == 0 {
			firstCost = q.MatchedCost
		} else if q.MatchedCost != firstCost {
			complete = false
		}
		r.Nodes = append(r.Nodes, q)
	}
	r.Comparable = complete
	if complete {
		r.Status = "COMPARABLE_MATCHED_SUPPORT_ONLY"
	}
	return r, nil
}
