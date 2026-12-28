package strategy

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"sort"
)

const KILSN08Max = 2048

type KILSN08Context struct {
	Scope, DataSHA, SplitSHA, EvaluatorSHA, RewardSHA, WindowSHA string
	WindowStart, WindowEnd                                       int64
}
type KILSN08Run struct {
	ID, Algorithm, PolicySHA, Family, Version, OriginSHA string
	Budget                                               uint64
}
type KILSN08Plan struct {
	FrozenAt, Cutoff int64
	Contexts         []KILSN08Context
	Runs             []KILSN08Run
}
type KILSN08Proposal struct {
	ID, AttemptID, RunID, ExpressionSHA, ContextSHA, Status, EvalID string
	Parents                                                         []string
	At                                                              int64
	Work                                                            uint64
}
type KILSN08Eval struct {
	ID, ProposalID, ExpressionSHA, ContextSHA, ResultSHA, CheckerSHA, ReceiptSHA, PlanSHA, ProposalSHA string
	AvailableAt                                                                                        int64
	Work                                                                                               uint64
}
type KILSN08Pin struct {
	EvalID, ReceiptSHA, CheckerSHA string
	CheckedAt                      int64
}
type KILSN08RunCount struct {
	RunID                                                       string
	Proposed, Invalid, Unique, Duplicate, Evaluated, CacheReuse int
	ProposalWork, EvaluationWork, Budget                        uint64
}
type KILSN08Report struct {
	Status, PlanSHA                                             string
	RunManifest                                                 []KILSN08Run
	ContextManifest                                             []KILSN08Context
	Proposed, Invalid, Unique, Duplicate, Evaluated, CacheReuse int
	Runs                                                        []KILSN08RunCount
	Proposals                                                   []KILSN08Proposal
	Evaluations                                                 []KILSN08Eval
	Pins                                                        []KILSN08Pin
	ActualVerified                                              bool
}

func kILSN08SHA(s string) bool {
	if len(s) != 64 || s == "0000000000000000000000000000000000000000000000000000000000000000" {
		return false
	}
	b, e := hex.DecodeString(s)
	return e == nil && hex.EncodeToString(b) == s
}
func kILSN08Token(s string) bool {
	if len(s) == 0 || len(s) > 128 {
		return false
	}
	for _, c := range s {
		if !(c >= 'A' && c <= 'Z' || c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c == '_' || c == '-') {
			return false
		}
	}
	return true
}
func kILSN08Hash(v any) string {
	b, _ := json.Marshal(v)
	h := sha256.Sum256(append([]byte("KILSN08-v1\x00"), b...))
	return hex.EncodeToString(h[:])
}
func KILSN08ContextSHA(c KILSN08Context) string {
	if (c.Scope != "SYNTHETIC_TRAIN" && c.Scope != "SYNTHETIC_DEVELOPMENT") || c.WindowStart <= 0 || c.WindowEnd <= c.WindowStart {
		return ""
	}
	for _, v := range []string{c.DataSHA, c.SplitSHA, c.EvaluatorSHA, c.RewardSHA, c.WindowSHA} {
		if !kILSN08SHA(v) {
			return ""
		}
	}
	return kILSN08Hash(c)
}

// Canonical frozen context/run manifest; receipt verification never trusts
// a mutable user-provided run name as its entire context.
func KILSN08PlanSHA(p KILSN08Plan) string {
	if p.FrozenAt <= 0 || p.Cutoff < p.FrozenAt || len(p.Contexts) < 1 || len(p.Contexts) > KILSN08Max || len(p.Runs) < 1 || len(p.Runs) > KILSN08Max {
		return ""
	}
	contexts := map[string]bool{}
	for _, c := range p.Contexts {
		h := KILSN08ContextSHA(c)
		if h == "" || contexts[h] || c.WindowEnd > p.FrozenAt {
			return ""
		}
		contexts[h] = true
	}
	runs := map[string]bool{}
	for _, r := range p.Runs {
		if !kILSN08SHA(r.ID) || !kILSN08SHA(r.OriginSHA) || !kILSN08SHA(r.PolicySHA) || !kILSN08Token(r.Algorithm) || !kILSN08Token(r.Family) || !kILSN08Token(r.Version) || r.Budget == 0 || r.Budget > 1000000000000 || runs[r.ID] {
			return ""
		}
		runs[r.ID] = true
	}
	p.Contexts = append([]KILSN08Context(nil), p.Contexts...)
	p.Runs = append([]KILSN08Run(nil), p.Runs...)
	sort.Slice(p.Runs, func(i, j int) bool { return p.Runs[i].ID < p.Runs[j].ID })
	sort.Slice(p.Contexts, func(i, j int) bool { return KILSN08ContextSHA(p.Contexts[i]) < KILSN08ContextSHA(p.Contexts[j]) })
	return kILSN08Hash(p)
}
func KILSN08ProposalSHA(plan string, v KILSN08Proposal) string {
	if !kILSN08SHA(plan) || v.At <= 0 || v.Work > 1000000000000 || len(v.Parents) > 16 {
		return ""
	}
	for _, h := range []string{v.ID, v.AttemptID, v.RunID, v.ExpressionSHA, v.ContextSHA} {
		if !kILSN08SHA(h) {
			return ""
		}
	}
	for _, h := range v.Parents {
		if !kILSN08SHA(h) {
			return ""
		}
	}
	if v.Status != "EVALUATED" || !kILSN08SHA(v.EvalID) {
		return ""
	}
	// Nil/empty parent roster is semantically identical.
	if len(v.Parents) == 0 {
		v.Parents = nil
	}
	return kILSN08Hash(struct {
		Plan     string
		Proposal KILSN08Proposal
	}{plan, v})
}
func KILSN08EvalSHA(e KILSN08Eval) string {
	for _, v := range []string{e.ID, e.ProposalID, e.ExpressionSHA, e.ContextSHA, e.ResultSHA, e.CheckerSHA, e.PlanSHA, e.ProposalSHA} {
		if !kILSN08SHA(v) {
			return ""
		}
	}
	if e.AvailableAt <= 0 || e.Work > 1000000000000 {
		return ""
	}
	e.ReceiptSHA = ""
	return kILSN08Hash(e)
}

// Source-bound caller pins are structural synthetic assertions, not actual
// independent validation. A changed expression/context can never inherit
// another key's evaluation; duplicate discovery and actual work are separate.
func KILSN08Audit(p KILSN08Plan, props []KILSN08Proposal, evals []KILSN08Eval, pins []KILSN08Pin) (KILSN08Report, error) {
	bad := func() (KILSN08Report, error) {
		return KILSN08Report{}, fmt.Errorf("INVALID synthetic proposal/evidence ledger")
	}
	if p.FrozenAt <= 0 || p.Cutoff < p.FrozenAt || len(p.Contexts) < 1 || len(p.Contexts) > KILSN08Max || len(p.Runs) < 1 || len(p.Runs) > KILSN08Max || len(props) > KILSN08Max || len(evals) > KILSN08Max || len(pins) > KILSN08Max {
		return bad()
	}
	planSHA := KILSN08PlanSHA(p)
	if planSHA == "" {
		return bad()
	}
	ctx := map[string]bool{}
	for _, c := range p.Contexts {
		h := KILSN08ContextSHA(c)
		if h == "" || ctx[h] || c.WindowEnd > p.FrozenAt {
			return bad()
		}
		ctx[h] = true
	}
	run := map[string]*KILSN08RunCount{}
	runSpec := map[string]KILSN08Run{}
	for _, r := range p.Runs {
		if !kILSN08SHA(r.ID) || !kILSN08SHA(r.PolicySHA) || !kILSN08Token(r.Algorithm) || !kILSN08Token(r.Family) || !kILSN08Token(r.Version) || r.Budget == 0 || r.Budget > 1000000000000 || run[r.ID] != nil {
			return bad()
		}
		run[r.ID] = &KILSN08RunCount{RunID: r.ID, Budget: r.Budget}
		runSpec[r.ID] = r
	}
	pinmap := map[string]KILSN08Pin{}
	for _, v := range pins {
		if !kILSN08SHA(v.EvalID) || !kILSN08SHA(v.ReceiptSHA) || !kILSN08SHA(v.CheckerSHA) || v.CheckedAt <= 0 || v.CheckedAt > p.Cutoff {
			return bad()
		}
		if _, ok := pinmap[v.EvalID]; ok {
			return bad()
		}
		pinmap[v.EvalID] = v
	}
	pm := map[string]KILSN08Proposal{}
	attempt := map[string]bool{}
	ordered := append([]KILSN08Proposal(nil), props...)
	for _, v := range ordered {
		if !kILSN08SHA(v.ID) || !kILSN08SHA(v.AttemptID) || !kILSN08SHA(v.RunID) || run[v.RunID] == nil || !kILSN08SHA(v.ExpressionSHA) || !kILSN08SHA(v.ContextSHA) || !ctx[v.ContextSHA] || v.At < p.FrozenAt || v.At > p.Cutoff || len(v.Parents) > 16 || attempt[v.AttemptID] {
			return bad()
		}
		if _, ok := pm[v.ID]; ok {
			return bad()
		}
		pm[v.ID] = v
		attempt[v.AttemptID] = true
	}
	for _, v := range ordered {
		seen := map[string]bool{}
		for _, id := range v.Parents {
			if !kILSN08SHA(id) || seen[id] {
				return bad()
			}
			q, ok := pm[id]
			if !ok || q.At >= v.At {
				return bad()
			}
			seen[id] = true
		}
	}
	sort.Slice(ordered, func(i, j int) bool {
		if ordered[i].At == ordered[j].At {
			return ordered[i].ID < ordered[j].ID
		}
		return ordered[i].At < ordered[j].At
	})
	type key struct{ Expression, Context string }
	em := map[string]KILSN08Eval{}
	result := map[key]string{}
	origin := map[string]bool{}
	for _, e := range evals {
		if !kILSN08SHA(e.ReceiptSHA) || KILSN08EvalSHA(e) != e.ReceiptSHA {
			return bad()
		}
		if _, ok := em[e.ID]; ok {
			return bad()
		}
		v, ok := pm[e.ProposalID]
		pin, pok := pinmap[e.ID]
		if !ok || !pok || e.PlanSHA != planSHA || e.ProposalSHA != KILSN08ProposalSHA(planSHA, v) || e.CheckerSHA == v.RunID || e.CheckerSHA == runSpec[v.RunID].OriginSHA || e.CheckerSHA == runSpec[v.RunID].PolicySHA || v.Status != "EVALUATED" || origin[v.ID] || v.EvalID != e.ID || e.ExpressionSHA != v.ExpressionSHA || e.ContextSHA != v.ContextSHA || e.AvailableAt < v.At || e.AvailableAt > p.Cutoff || pin.CheckedAt < e.AvailableAt || pin.ReceiptSHA != e.ReceiptSHA || pin.CheckerSHA != e.CheckerSHA {
			return bad()
		}
		k := key{e.ExpressionSHA, e.ContextSHA}
		if x, ok := result[k]; ok && x != e.ResultSHA {
			return bad()
		}
		result[k] = e.ResultSHA
		origin[v.ID] = true
		em[e.ID] = e
	}
	if len(pinmap) != len(em) {
		return bad()
	}
	out := KILSN08Report{Status: "SYNTHETIC_LINEAGE_ONLY", RunManifest: append([]KILSN08Run(nil), p.Runs...), ContextManifest: append([]KILSN08Context(nil), p.Contexts...)}
	sort.Slice(out.RunManifest, func(i, j int) bool { return out.RunManifest[i].ID < out.RunManifest[j].ID })
	sort.Slice(out.ContextManifest, func(i, j int) bool {
		return KILSN08ContextSHA(out.ContextManifest[i]) < KILSN08ContextSHA(out.ContextManifest[j])
	})
	out.PlanSHA = planSHA
	seen := map[key]bool{}
	for _, v := range ordered {
		r := run[v.RunID]
		if v.Work > r.Budget-r.ProposalWork-r.EvaluationWork {
			return bad()
		}
		r.ProposalWork += v.Work
		r.Proposed++
		out.Proposed++
		k := key{v.ExpressionSHA, v.ContextSHA}
		prior := seen[k]
		if v.Status == "INVALID" {
			if v.EvalID != "" {
				return bad()
			}
			r.Invalid++
			out.Invalid++
		} else {
			if prior {
				r.Duplicate++
				out.Duplicate++
			} else {
				r.Unique++
				out.Unique++
				seen[k] = true
			}
			switch v.Status {
			case "PROPOSED":
				if prior || v.EvalID != "" {
					return bad()
				}
			case "DUPLICATE":
				if !prior || v.EvalID != "" {
					return bad()
				}
			case "EVALUATED":
				if !kILSN08SHA(v.EvalID) {
					return bad()
				}
				e, ok := em[v.EvalID]
				if !ok || e.ProposalID != v.ID || e.Work > r.Budget-r.ProposalWork-r.EvaluationWork {
					return bad()
				}
				r.EvaluationWork += e.Work
				r.Evaluated++
				out.Evaluated++
			case "CACHE_REUSE":
				if !kILSN08SHA(v.EvalID) || !prior {
					return bad()
				}
				e, ok := em[v.EvalID]
				if !ok || e.ExpressionSHA != v.ExpressionSHA || e.ContextSHA != v.ContextSHA || pinmap[e.ID].CheckedAt > v.At {
					return bad()
				}
				r.CacheReuse++
				out.CacheReuse++
			default:
				return bad()
			}
		}
		v.Parents = append([]string(nil), v.Parents...)
		out.Proposals = append(out.Proposals, v)
	}
	for _, v := range p.Runs {
		out.Runs = append(out.Runs, *run[v.ID])
	}
	sort.Slice(out.Runs, func(i, j int) bool { return out.Runs[i].RunID < out.Runs[j].RunID })
	out.Evaluations = append([]KILSN08Eval(nil), evals...)
	sort.Slice(out.Evaluations, func(i, j int) bool { return out.Evaluations[i].ID < out.Evaluations[j].ID })
	out.Pins = append([]KILSN08Pin(nil), pins...)
	sort.Slice(out.Pins, func(i, j int) bool { return out.Pins[i].EvalID < out.Pins[j].EvalID })
	return out, nil
}
