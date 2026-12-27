package strategy

import (
	"errors"
	"fmt"
	"sort"
)

const KILMT03MaxCandidates = 512

type KILMT03Register struct {
	Name    string
	Dim     string
	Version int
}

type KILMT03Signature struct {
	Name        string
	Op          string
	ArgDims     []string
	ResultDim   string
	LiteralOnly bool
	// ZeroDivisorGuaranteed must be true for a div signature to be emitted:
	// dimensional compatibility alone never proves a non-zero denominator.
	ZeroDivisorGuaranteed bool
}

type KILMT03Input struct {
	Version       int
	Registers     []KILMT03Register
	Signatures    []KILMT03Signature
	Literals      []float64
	Windows       []int
	Budget        int
	MaxCandidates int
}

type KILMT03Candidate struct {
	ActionID  string
	Op        string
	Registers []string
	Literal   *float64
	Window    *int
	ResultDim string
}

type KILMT03Result struct {
	Status     string
	Candidates []KILMT03Candidate
	Attempted  int
	Used       int
	Pruned     map[string]int
	Reasons    []string
}

func kiltmt03IntPtr(v int) *int { return &v }

// KILMT03Generate enumerates deterministic, dimension/arity-valid candidates
// before expensive evaluation. It is pure and does not mutate input slices.
func KILMT03Generate(in KILMT03Input) (KILMT03Result, error) {
	out := KILMT03Result{Status: "OK", Pruned: map[string]int{}}
	if in.Version < 0 || in.Budget <= 0 || in.MaxCandidates < 0 || len(in.Registers) > 256 || len(in.Signatures) > 64 {
		return out, errors.New("invalid bounds or version")
	}
	regsByDim := map[string][]KILMT03Register{}
	seenRegs := map[string]bool{}
	for _, r := range in.Registers {
		if r.Name == "" || r.Dim == "" || r.Version != in.Version || seenRegs[r.Name] {
			out.Pruned["undefined_or_stale_register"]++
			continue
		}
		seenRegs[r.Name] = true
		regsByDim[r.Dim] = append(regsByDim[r.Dim], r)
	}
	for dim := range regsByDim {
		sort.Slice(regsByDim[dim], func(i, j int) bool { return regsByDim[dim][i].Name < regsByDim[dim][j].Name })
	}
	sigs := append([]KILMT03Signature(nil), in.Signatures...)
	sort.Slice(sigs, func(i, j int) bool {
		if sigs[i].ResultDim != sigs[j].ResultDim {
			return sigs[i].ResultDim < sigs[j].ResultDim
		}
		return sigs[i].Name < sigs[j].Name
	})
	for _, sig := range sigs {
		if sig.Name == "" || sig.Op == "" || sig.ResultDim == "" || len(sig.ArgDims) > 2 {
			out.Pruned["invalid_signature"]++
			continue
		}
		if sig.Op == "div" && !sig.ZeroDivisorGuaranteed {
			out.Pruned["zero_denominator_not_guaranteed"]++
			continue
		}
		if len(sig.ArgDims) == 0 || sig.LiteralOnly {
			if !sig.LiteralOnly {
				out.Pruned["nonliteral_arity_zero"]++
				continue
			}
			for _, lit := range in.Literals {
				out.Attempted++
				c := KILMT03Candidate{ActionID: "", Op: sig.Op, ResultDim: sig.ResultDim, Literal: &lit}
				c.ActionID = fmt.Sprintf("%s|lit=%.17g|%s", sig.Name, lit, sig.ResultDim)
				if out.Used++; out.Used > in.Budget {
					out.Pruned["budget_exhausted"]++
					break
				}
				out.Candidates = append(out.Candidates, c)
			}
			if sig.LiteralOnly {
				continue
			}
			for _, w := range in.Windows {
				out.Attempted++
				c := KILMT03Candidate{ActionID: "", Op: sig.Op, ResultDim: sig.ResultDim, Window: kiltmt03IntPtr(w)}
				c.ActionID = fmt.Sprintf("%s|win=%d|%s", sig.Name, w, sig.ResultDim)
				if out.Used++; out.Used > in.Budget {
					out.Pruned["budget_exhausted"]++
					break
				}
				out.Candidates = append(out.Candidates, c)
			}
			continue
		}
		hasAll := true
		for _, dim := range sig.ArgDims {
			if len(regsByDim[dim]) == 0 {
				out.Pruned["undefined_or_stale_register"]++
				hasAll = false
				out.Reasons = append(out.Reasons, "incomplete_candidate:"+sig.Name)
				break
			}
		}
		if !hasAll {
			continue
		}
		if len(sig.ArgDims) == 1 {
			for _, r := range regsByDim[sig.ArgDims[0]] {
				out.Attempted++
				c := KILMT03Candidate{ActionID: fmt.Sprintf("%s|%s|%s", sig.Name, r.Name, sig.ResultDim), Op: sig.Op, Registers: []string{r.Name}, ResultDim: sig.ResultDim}
				out.Used++
				if out.Used > in.Budget {
					out.Pruned["budget_exhausted"]++
					break
				}
				out.Candidates = append(out.Candidates, c)
			}
		} else if len(sig.ArgDims) == 2 {
			for _, a := range regsByDim[sig.ArgDims[0]] {
				for _, b := range regsByDim[sig.ArgDims[1]] {
					out.Attempted++
					c := KILMT03Candidate{ActionID: fmt.Sprintf("%s|%s,%s|%s", sig.Name, a.Name, b.Name, sig.ResultDim), Op: sig.Op, Registers: []string{a.Name, b.Name}, ResultDim: sig.ResultDim}
					out.Used++
					if out.Used > in.Budget {
						out.Pruned["budget_exhausted"]++
						break
					}
					out.Candidates = append(out.Candidates, c)
				}
			}
		}
	}
	if in.MaxCandidates > 0 && len(out.Candidates) > in.MaxCandidates {
		out.Pruned["max_candidates"] += len(out.Candidates) - in.MaxCandidates
		out.Candidates = out.Candidates[:in.MaxCandidates]
	}
	if len(out.Candidates) > KILMT03MaxCandidates {
		out.Pruned["max_candidates"] += len(out.Candidates) - KILMT03MaxCandidates
		out.Candidates = out.Candidates[:KILMT03MaxCandidates]
	}
	sort.Slice(out.Candidates, func(i, j int) bool { return out.Candidates[i].ActionID < out.Candidates[j].ActionID })
	if len(out.Candidates) == 0 {
		out.Status = "UNKNOWN"
		if len(out.Pruned) > 0 {
			out.Status = "HOLD"
		}
	}
	return out, nil
}
