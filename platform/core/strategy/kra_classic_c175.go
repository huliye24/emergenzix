package strategy

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"strings"
)

const C175DayMillis int64 = 86400000
const C175MaxRows = 4096
const C175MaxBP int64 = 1000000

type C175Identity struct{ Scope, Dataset, Version, Instrument, Venue, Source, ReturnUnit, CostPolicy, RuleVersion string }
type C175Window struct{ StartMillis, EndMillis int64 } // daily UTC boundary, half-open; wrap allowed
type C175Plan struct {
	Identity                           C175Identity
	FrozenAt, FirstStart, Step, Cutoff int64
	Expected                           int
	Asia, Europe, America              C175Window
	CostDescription                    string
}
type C175Outcome struct {
	Identity                              C175Identity
	Start, AvailableAt                    int64
	Status                                string
	Known                                 bool
	GrossBP, FeeBP, FundingBP, SlippageBP int64
	PlanSHA                               string
}
type C175Metrics struct{ NetSumBP, MaxDrawdownBP, WorstPeriodBP int64 }
type C175Group struct {
	Mask                                                                           int
	Label                                                                          string
	Expected, Due, Pending, Known, Missing, Failed, Unknown, Flat, NoFill, Delayed int
	Metrics                                                                        *C175Metrics
}
type C175Row struct {
	Start, End int64
	Mask       int
	Status     string
}
type C175Report struct {
	Plan                                                C175Plan
	Identity                                            C175Identity
	Groups                                              [8]C175Group
	Rows                                                []C175Row
	Expected, Due, Pending, Known                       int
	Evidence, Economics, Execution, PlanSHA, CostStatus string
	ActualVerified                                      bool
}

func c175Token(s string) bool { return len(s) > 0 && len(s) <= 128 && strings.TrimSpace(s) == s }
func c175WindowOK(w C175Window, step int64) bool {
	return w.StartMillis >= 0 && w.StartMillis < C175DayMillis && w.EndMillis >= 0 && w.EndMillis < C175DayMillis && w.StartMillis != w.EndMillis && w.StartMillis%step == 0 && w.EndMillis%step == 0
}
func c175Contains(w C175Window, ms int64) bool {
	if w.StartMillis < w.EndMillis {
		return ms >= w.StartMillis && ms < w.EndMillis
	}
	return ms >= w.StartMillis || ms < w.EndMillis
}
func c175Mask(p C175Plan, at int64) int {
	ms := at % C175DayMillis
	mask := 0
	for i, w := range [3]C175Window{p.Asia, p.Europe, p.America} {
		if c175Contains(w, ms) {
			mask |= 1 << i
		}
	}
	return mask
}

// EvaluateC175 audits frozen caller-supplied UTC windows, including wrap and
// all exclusive overlap masks, not a claim of exchange sessions, DST or
// fixed Tokyo opens. Each slot is wholly in one mask because windows and
// slot grid align. Outcomes are caller-supplied synthetic fixed-notional
// BP only, measured cumulatively within each cohort, no simulated fills.
// C175PlanSHA pins the full fixed windows, slot schedule, cost policy and
// declared cost description but not the reporting cutoff. Costs themselves
// are variable caller-supplied evidence under that policy, not computed fees.
func C175PlanSHA(p C175Plan) string {
	id := p.Identity
	if id.Scope != "SYNTHETIC_HOLDOUT" || id.ReturnUnit != "FIXED_NOTIONAL_BP" {
		return ""
	}
	for _, s := range []string{id.Dataset, id.Version, id.Instrument, id.Venue, id.Source, id.CostPolicy, id.RuleVersion, p.CostDescription} {
		if !c175Token(s) {
			return ""
		}
	}
	if p.FrozenAt <= 0 || p.FirstStart < p.FrozenAt || p.Cutoff < p.FrozenAt || p.Step <= 0 || p.Step > C175DayMillis || C175DayMillis%p.Step != 0 || p.FirstStart%p.Step != 0 || p.Expected <= 0 || p.Expected > C175MaxRows || !c175WindowOK(p.Asia, p.Step) || !c175WindowOK(p.Europe, p.Step) || !c175WindowOK(p.America, p.Step) || int64(p.Expected) > (math.MaxInt64-p.FirstStart)/p.Step {
		return ""
	}
	p.Cutoff = 0
	b, e := json.Marshal(p)
	if e != nil {
		return ""
	}
	h := sha256.Sum256(append([]byte("C175/frozen-plan/v1\x00"), b...))
	return hex.EncodeToString(h[:])
}
func EvaluateC175(p C175Plan, v []C175Outcome) (C175Report, error) {
	var z C175Report
	id := p.Identity
	sha := C175PlanSHA(p)
	if sha == "" || len(v) > C175MaxRows {
		return z, fmt.Errorf("invalid frozen C175 plan")
	}
	lastEnd := p.FirstStart + int64(p.Expected)*p.Step
	by := map[int64]C175Outcome{}
	for _, x := range v {
		if x.AvailableAt > p.Cutoff {
			continue
		}
		if x.Identity != id || x.PlanSHA != sha || x.Start < p.FirstStart || x.Start >= lastEnd || (x.Start-p.FirstStart)%p.Step != 0 || x.AvailableAt < x.Start+p.Step {
			return z, fmt.Errorf("invalid visible outcome identity/time")
		}
		if _, ok := by[x.Start]; ok {
			return z, fmt.Errorf("duplicate visible outcome")
		}
		by[x.Start] = x
	}
	r := C175Report{Plan: p, Identity: id, PlanSHA: sha, CostStatus: "CALLER_VARIABLE_COSTS_UNDER_FROZEN_POLICY_NOT_COMPUTED", Expected: p.Expected, Evidence: "UNVERIFIED_SYNTHETIC_WINDOWS_NO_DST_CLAIM", Economics: "SYNTHETIC_FIXED_NOTIONAL_BP_ONLY", Execution: "NO_EXECUTION"}
	labels := [8]string{"OUTSIDE", "ASIA", "EUROPE", "ASIA_EUROPE", "AMERICA", "ASIA_AMERICA", "EUROPE_AMERICA", "ALL_THREE"}
	var sums [8]C175Metrics
	var peaks [8]int64
	for i := range r.Groups {
		r.Groups[i] = C175Group{Mask: i, Label: labels[i]}
	}
	for i := 0; i < p.Expected; i++ {
		start := p.FirstStart + int64(i)*p.Step
		end := start + p.Step
		mask := c175Mask(p, start)
		g := &r.Groups[mask]
		g.Expected++
		q := C175Row{start, end, mask, "MISSING"}
		if end > p.Cutoff {
			q.Status = "NOT_DUE"
			g.Pending++
			r.Pending++
			r.Rows = append(r.Rows, q)
			continue
		}
		g.Due++
		r.Due++
		x, ok := by[start]
		if !ok {
			g.Missing++
			r.Rows = append(r.Rows, q)
			continue
		}
		if x.AvailableAt > end {
			g.Delayed++
		}
		q.Status = x.Status
		if x.Status != "MARK" && x.Status != "FLAT" && x.Status != "NO_FILL" && x.Status != "FAILED" && x.Status != "UNKNOWN" {
			return z, fmt.Errorf("invalid outcome status")
		}
		if !x.Known {
			if x.GrossBP != 0 || x.FeeBP != 0 || x.FundingBP != 0 || x.SlippageBP != 0 {
				return z, fmt.Errorf("unknown carries payload")
			}
			if x.Status == "FAILED" {
				g.Failed++
			} else {
				g.Unknown++
				q.Status = "UNKNOWN"
			}
		} else {
			if x.Status == "FAILED" || x.Status == "UNKNOWN" || x.GrossBP < -C175MaxBP || x.GrossBP > C175MaxBP || x.FeeBP < 0 || x.FeeBP > C175MaxBP || x.FundingBP < -C175MaxBP || x.FundingBP > C175MaxBP || x.SlippageBP < 0 || x.SlippageBP > C175MaxBP {
				return z, fmt.Errorf("invalid known outcome")
			}
			if x.Status != "MARK" && (x.GrossBP != 0 || x.FeeBP != 0 || x.FundingBP != 0 || x.SlippageBP != 0) {
				return z, fmt.Errorf("flat/no-fill carries PnL")
			}
			if x.Status == "FLAT" {
				g.Flat++
			}
			if x.Status == "NO_FILL" {
				g.NoFill++
			}
			net := x.GrossBP - x.FeeBP - x.FundingBP - x.SlippageBP
			m := &sums[mask]
			m.NetSumBP += net
			if g.Known == 0 || net < m.WorstPeriodBP {
				m.WorstPeriodBP = net
			}
			if m.NetSumBP > peaks[mask] {
				peaks[mask] = m.NetSumBP
			}
			if dd := peaks[mask] - m.NetSumBP; dd > m.MaxDrawdownBP {
				m.MaxDrawdownBP = dd
			}
			g.Known++
			r.Known++
		}
		r.Rows = append(r.Rows, q)
	}
	for i := range r.Groups {
		g := &r.Groups[i]
		if g.Expected > 0 && g.Known == g.Expected {
			m := sums[i]
			g.Metrics = &m
		}
	}
	return r, nil
}
