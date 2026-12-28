package strategy

import (
	"fmt"
	"math"
	"strings"
)

// C165 compares three predeclared synthetic exit diagnostics for already-open
// one-unit positions. Exit is the next observed mark after the trigger, not
// the trigger price or an actual fill. No source-strategy recreation,
// executable trade decision, current market claim or live order is produced.
const C165MaxRows = 16384

type C165Plan struct {
	Scope, Dataset, Version, Source, Instrument, Venue, Split, PriceUnit, IndexUnit, TimeUnit string
	FrozenAt, Cutoff, Step, DecisionLag                                                       int64
	TimeSteps, MaxHoldSteps                                                                   int
	RecoveryAbs, TrailBP, Fee, Slippage, Funding                                              int64
	Cases                                                                                     []C165Case
}
type C165Case struct {
	ID                                                           string
	EntryAt, EntryPrice, EntryIndex, EntryAvailableAt, Direction int64
}
type C165Mark struct {
	CaseID, Dataset, Version, Instrument, Venue, Split, Receipt string
	End, AvailableAt, Price, Index                              int64
	Known                                                       bool
}
type C165Row struct {
	CaseID, Policy, Status, TriggerReason                                        string
	TriggerAt, ExitAt, ExitPrice, NetTicks, WorstOpenTicks, MaxOpenDrawdownTicks int64
}
type C165Summary struct {
	Policy                                              string
	Expected, Known, Unknown, Loss                      int
	TotalNetTicks, WorstNetTicks, RealizedDrawdownTicks int64
	MetricsKnown                                        bool
}
type C165Report struct {
	Rows                           []C165Row
	Summaries                      [3]C165Summary
	CompleteCases, IncompleteCases int
	CommonNetTicks                 [3]int64
	Economics                      string
}

func c165Token(s string) bool { return len(s) > 0 && len(s) <= 128 && strings.TrimSpace(s) == s }
func c165Price(x int64) bool  { return x > 0 && x <= 1e9 }
func c165Index(x int64) bool  { return x >= -1e9 && x <= 1e9 }
func c165Abs(x int64) int64 {
	if x < 0 {
		return -x
	}
	return x
}

// EvaluateC165 uses a fixed regular synthetic mark grid. A missing or late
// observation before a policy's exit censors that path; no forward fill and no
// use of a later sample to retrospectively trigger a previous exit. Mark PnL
// charges explicitly frozen synthetic costs once. The signed Funding is a
// charge (negative is a credit), not estimated from absent market data.
func EvaluateC165(p C165Plan, input []C165Mark) (C165Report, error) {
	var z C165Report
	bad := func() (C165Report, error) { return z, fmt.Errorf("invalid C165 synthetic frozen exit fixture") }
	if p.Scope != "SYNTHETIC_ENGINEERING" || p.PriceUnit != "INTEGER_PRICE_TICKS" || p.IndexUnit != "SIGNED_INDEX_TICKS" || p.TimeUnit != "UTC_UNIX_MS" ||
		!c165Token(p.Dataset) || !c165Token(p.Version) || !c165Token(p.Source) || !c165Token(p.Instrument) || !strings.HasPrefix(p.Instrument, "SYNTH-") || !c165Token(p.Venue) || !c165Token(p.Split) ||
		p.FrozenAt <= 0 || p.Cutoff < p.FrozenAt || p.Step <= 0 || p.Step > 86400000 || p.DecisionLag < 0 || p.DecisionLag >= p.Step || p.TimeSteps <= 0 || p.MaxHoldSteps < p.TimeSteps || p.MaxHoldSteps > 256 ||
		p.RecoveryAbs < 0 || p.RecoveryAbs >= 1e9 || p.TrailBP <= 0 || p.TrailBP > 10000 || p.Fee < 0 || p.Fee > 1e9 || p.Slippage < 0 || p.Slippage > 1e9 || p.Funding < -1e9 || p.Funding > 1e9 ||
		len(p.Cases) == 0 || len(p.Cases) > C165MaxRows/(p.MaxHoldSteps+1) || len(input) > len(p.Cases)*(p.MaxHoldSteps+1) {
		return bad()
	}
	cases := map[string]C165Case{}
	var prevEnd int64
	for _, c := range p.Cases {
		if !c165Token(c.ID) || c.EntryAt <= p.FrozenAt || c.EntryAt <= prevEnd || c.EntryAt%p.Step != 0 || c.EntryAt > math.MaxInt64-int64(p.MaxHoldSteps+1)*p.Step-p.DecisionLag ||
			c.EntryAvailableAt != c.EntryAt || !c165Price(c.EntryPrice) || !c165Index(c.EntryIndex) || c165Abs(c.EntryIndex) <= p.RecoveryAbs || (c.Direction != 1 && c.Direction != -1) {
			return bad()
		}
		if _, ok := cases[c.ID]; ok {
			return bad()
		}
		cases[c.ID] = c
		prevEnd = c.EntryAt + int64(p.MaxHoldSteps+1)*p.Step + p.DecisionLag
		if prevEnd > p.Cutoff {
			return bad()
		}
	}
	type key struct {
		id   string
		step int
	}
	by := map[key]C165Mark{}
	seen := map[string]bool{}
	for _, m := range input {
		if !c165Token(m.CaseID) {
			return bad()
		}
		c, ok := cases[m.CaseID]
		if !ok {
			return bad()
		}
		if m.End <= c.EntryAt || m.End > c.EntryAt+int64(p.MaxHoldSteps+1)*p.Step || (m.End-c.EntryAt)%p.Step != 0 {
			return bad()
		}
		if m.AvailableAt > m.End+p.DecisionLag {
			continue
		}
		if m.Dataset != p.Dataset || m.Version != p.Version || m.Instrument != p.Instrument || m.Venue != p.Venue || m.Split != p.Split {
			return bad()
		}
		k := key{m.CaseID, int((m.End - c.EntryAt) / p.Step)}
		if _, ok := by[k]; ok {
			return bad()
		}
		if !m.Known {
			if m.AvailableAt != 0 || m.Price != 0 || m.Index != 0 || m.Receipt != "" {
				return bad()
			}
		} else {
			if !c165Token(m.Receipt) || seen[m.Receipt] || m.AvailableAt < m.End || !c165Price(m.Price) || !c165Index(m.Index) {
				return bad()
			}
			seen[m.Receipt] = true
		}
		by[k] = m
	}
	r := C165Report{Economics: "HYPOTHETICAL_NEXT_MARK_NET_TICKS_NOT_REAL_EXECUTION"}
	names := [3]string{"INDEX_RESTORATION", "TIME_EXIT", "BOUNDED_TRAILING"}
	var peaks [3]int64
	for i, n := range names {
		r.Summaries[i].Policy = n
	}
	for _, c := range p.Cases {
		complete := true
		var rows [3]C165Row
		for i, n := range names {
			q := C165Row{CaseID: c.ID, Policy: n, Status: "UNKNOWN_PATH"}
			extreme := c.EntryPrice
			var peak int64
			pending := false
			for step := 1; step <= p.MaxHoldSteps+1; step++ {
				m, ok := by[key{c.ID, step}]
				if !ok || !m.Known {
					break
				}
				open := c.Direction * (m.Price - c.EntryPrice)
				if open < q.WorstOpenTicks {
					q.WorstOpenTicks = open
				}
				if open > peak {
					peak = open
				}
				if dd := peak - open; dd > q.MaxOpenDrawdownTicks {
					q.MaxOpenDrawdownTicks = dd
				}
				if pending {
					q.ExitAt = m.End
					q.ExitPrice = m.Price
					q.NetTicks = open - p.Fee - p.Slippage - p.Funding
					q.Status = "HYPOTHETICAL_EXIT_MARK"
					break
				}
				if c.Direction*(m.Price-extreme) > 0 {
					extreme = m.Price
				}
				var reason string
				switch i {
				case 0:
					if c165Abs(m.Index) <= p.RecoveryAbs || (m.Index > 0) != (c.EntryIndex > 0) {
						reason = "INDEX_RECOVERED_OR_CROSSED"
					}
				case 1:
					if step >= p.TimeSteps {
						reason = "FROZEN_TIME"
					}
				case 2:
					if c.Direction*(extreme-m.Price)*10000 >= extreme*p.TrailBP {
						reason = "TRAIL_DRAWDOWN"
					}
				}
				if reason == "" && step >= p.MaxHoldSteps {
					reason = "MAX_HOLD"
				}
				if reason != "" {
					q.TriggerAt = m.End + p.DecisionLag
					q.TriggerReason = reason
					pending = true
				}
			}
			rows[i] = q
			r.Rows = append(r.Rows, q)
			s := &r.Summaries[i]
			s.Expected++
			if q.Status != "HYPOTHETICAL_EXIT_MARK" {
				s.Unknown++
				complete = false
				continue
			}
			s.Known++
			s.TotalNetTicks += q.NetTicks
			if q.NetTicks < 0 {
				s.Loss++
			}
			if s.Known == 1 || q.NetTicks < s.WorstNetTicks {
				s.WorstNetTicks = q.NetTicks
			}
			if s.TotalNetTicks > peaks[i] {
				peaks[i] = s.TotalNetTicks
			}
			if d := peaks[i] - s.TotalNetTicks; d > s.RealizedDrawdownTicks {
				s.RealizedDrawdownTicks = d
			}
		}
		if complete {
			r.CompleteCases++
			for i, x := range rows {
				r.CommonNetTicks[i] += x.NetTicks
			}
		} else {
			r.IncompleteCases++
		}
	}
	for i := range r.Summaries {
		s := &r.Summaries[i]
		s.MetricsKnown = s.Unknown == 0 && s.Known > 0
	}
	return r, nil
}
