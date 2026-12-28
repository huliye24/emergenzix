package strategy

import (
	"fmt"
	"math"
	"strings"
)

// T900x330KRAClassicC020 preserves the original lightweight diagnostic API.
// A symmetric slope recognizes both positive and negative trends. This helper
// accepts price history only; temporal and economic comparisons use the
// explicitly frozen synthetic protocol below.
type T900x330KRAClassicC020 struct {
	TrendThreshold      float64
	MeanReversionWindow int
}

func c020Finite(x float64) bool { return !math.IsNaN(x) && !math.IsInf(x, 0) }
func T900x330NewKRAClassicC020(threshold float64, window int) (*T900x330KRAClassicC020, error) {
	if !c020Finite(threshold) || threshold <= 0 || window <= 1 || window > 4096 {
		return nil, fmt.Errorf("invalid C020 parameters")
	}
	return &T900x330KRAClassicC020{threshold, window}, nil
}
func (k *T900x330KRAClassicC020) Evaluate(prices []float64) (string, error) {
	if k == nil || !c020Finite(k.TrendThreshold) || k.TrendThreshold <= 0 || k.MeanReversionWindow <= 1 || k.MeanReversionWindow > 4096 || len(prices) < k.MeanReversionWindow || len(prices) > 4096 {
		return "", fmt.Errorf("invalid C020 history")
	}
	for _, p := range prices {
		if !c020Finite(p) || p <= 0 || p > 1e100 {
			return "", fmt.Errorf("invalid price")
		}
	}
	win := 5
	if len(prices) < win {
		win = len(prices)
	}
	last := prices[len(prices)-1]
	slope := (last - prices[len(prices)-win]) / float64(win-1)
	if math.Abs(slope) >= k.TrendThreshold {
		return "trend", nil
	}
	slice := prices[len(prices)-k.MeanReversionWindow:]
	// Centered variance avoids catastrophic cancellation of E[x^2]-E[x]^2.
	var mean float64
	for _, x := range slice {
		mean += x / float64(len(slice))
	}
	var varSum float64
	for _, x := range slice {
		d := x - mean
		varSum += d * d / float64(len(slice))
	}
	if varSum > 0 && math.Abs(last-mean) > 2*math.Sqrt(varSum)+1e-9 {
		return "trend", nil
	}
	return "mr", nil
}

type C020Plan struct {
	Scope, Dataset, Version, Source, Instrument, Venue, Split, TimeUnit, PriceUnit string
	FrozenAt, Cutoff, Step, TrendThresholdTicks, Fee, Slippage, Funding            int64
	Window, HoldingSteps                                                           int
	Cases                                                                          []C020Case
}
type C020Case struct {
	ID         string
	DecisionAt int64
}
type C020Mark struct {
	End, AvailableAt, Price int64
	Known                   bool
}
type C020Observation struct {
	CaseID, Dataset, Version, Instrument, Venue, Split string
	History                                            []C020Mark
	Entry, Exit                                        C020Mark
}
type C020Row struct {
	CaseID, State, Status string
	DecisionAt            int64
	Directions, NetTicks  [3]int64 // switched, fixed trend, fixed mean-reversion
}
type C020Report struct {
	Expected, StateKnown, Comparable, Unknown int
	TrendStates, MeanStates                   int
	Rows                                      []C020Row
	NetTicks, WorstTicks, DrawdownTicks       [3]int64
	Flat, Loss                                [3]int
	CompleteEconomics                         bool
	Economics                                 string
}

func c020Token(s string) bool { return len(s) > 0 && len(s) <= 128 && strings.TrimSpace(s) == s }
func c020Sign(x int64) int64 {
	if x < 0 {
		return -1
	}
	if x > 0 {
		return 1
	}
	return 0
}

// C020Compare evaluates all three models on the same caller-frozen synthetic
// decision roster. State and directions are determined from timely historical
// marks only, never from the subsequent exit mark. Entry and exit are fixed
// next/holding marks, not actual fills. Partial comparisons remain explicit.
func C020Compare(p C020Plan, in []C020Observation) (C020Report, error) {
	var z C020Report
	bad := func() (C020Report, error) { return z, fmt.Errorf("invalid C020 frozen synthetic protocol") }
	if p.Scope != "SYNTHETIC_ENGINEERING" || p.PriceUnit != "INTEGER_PRICE_TICKS" || p.TimeUnit != "UTC_UNIX_MS" ||
		!c020Token(p.Dataset) || !c020Token(p.Version) || !c020Token(p.Source) || !c020Token(p.Instrument) || !strings.HasPrefix(p.Instrument, "SYNTH-") || len(p.Instrument) <= 6 || !c020Token(p.Venue) || !c020Token(p.Split) ||
		p.FrozenAt <= 0 || p.Cutoff < p.FrozenAt || p.Step <= 0 || p.Step > 86400000 || p.Window < 2 || p.Window > 256 || p.HoldingSteps < 1 || p.HoldingSteps > 256 ||
		p.TrendThresholdTicks < 1 || p.TrendThresholdTicks > 1e9 || p.Fee < 0 || p.Fee > 1e9 || p.Slippage < 0 || p.Slippage > 1e9 || p.Funding < -1e9 || p.Funding > 1e9 ||
		len(p.Cases) == 0 || len(p.Cases) > 16384/p.Window || len(in) > len(p.Cases) {
		return bad()
	}
	roster := map[string]C020Case{}
	var prevEnd int64
	for _, c := range p.Cases {
		if !c020Token(c.ID) || c.DecisionAt <= int64(p.Window)*p.Step || c.DecisionAt-int64(p.Window)*p.Step <= p.FrozenAt || c.DecisionAt-int64(p.Window)*p.Step <= prevEnd ||
			c.DecisionAt > math.MaxInt64-int64(p.HoldingSteps+1)*p.Step || c.DecisionAt%p.Step != 0 {
			return bad()
		}
		if _, ok := roster[c.ID]; ok {
			return bad()
		}
		roster[c.ID] = c
		prevEnd = c.DecisionAt + int64(p.HoldingSteps+1)*p.Step
		if prevEnd > p.Cutoff {
			return bad()
		}
	}
	by := map[string]C020Observation{}
	for _, x := range in {
		if !c020Token(x.CaseID) {
			return bad()
		}
		if _, ok := roster[x.CaseID]; !ok {
			return bad()
		}
		if _, ok := by[x.CaseID]; ok {
			return bad()
		}
		if x.Dataset != p.Dataset || x.Version != p.Version || x.Instrument != p.Instrument || x.Venue != p.Venue || x.Split != p.Split || len(x.History) != p.Window {
			return bad()
		}
		by[x.CaseID] = x
	}
	check := func(m C020Mark, end, deadline int64) (bool, bool) {
		if !m.Known {
			return false, m.End == end && m.AvailableAt == 0 && m.Price == 0
		}
		if m.End != end || m.AvailableAt < end {
			return false, false
		}
		if m.AvailableAt > deadline {
			return false, true
		}
		return true, m.Price > 0 && m.Price <= 1e9
	}
	r := C020Report{Expected: len(p.Cases), Economics: "HYPOTHETICAL_MARK_TICKS_REAL_EXECUTION_UNKNOWN"}
	var peaks [3]int64
	for _, c := range p.Cases {
		q := C020Row{CaseID: c.ID, DecisionAt: c.DecisionAt, State: "UNKNOWN", Status: "UNKNOWN"}
		x, ok := by[c.ID]
		if !ok {
			r.Unknown++
			r.Rows = append(r.Rows, q)
			continue
		}
		timely := true
		var sum int64
		for i, m := range x.History {
			known, valid := check(m, c.DecisionAt-int64(p.Window-i)*p.Step, c.DecisionAt)
			if !valid {
				return bad()
			}
			if !known {
				timely = false
			} else {
				sum += m.Price
			}
		}
		entryAt := c.DecisionAt + p.Step
		exitAt := entryAt + int64(p.HoldingSteps)*p.Step
		entry, valid := check(x.Entry, entryAt, p.Cutoff)
		if !valid {
			return bad()
		}
		exit, valid := check(x.Exit, exitAt, p.Cutoff)
		if !valid {
			return bad()
		}
		if !timely {
			r.Unknown++
			r.Rows = append(r.Rows, q)
			continue
		}
		r.StateKnown++
		last := x.History[p.Window-1].Price
		delta := last - x.History[0].Price
		trend := c020Sign(delta)
		mr := c020Sign(sum - int64(p.Window)*last)
		q.State = "MEAN_REVERSION"
		chosen := mr
		if delta >= p.TrendThresholdTicks || delta <= -p.TrendThresholdTicks {
			q.State = "TREND"
			chosen = trend
			r.TrendStates++
		} else {
			r.MeanStates++
		}
		q.Directions = [3]int64{chosen, trend, mr}
		if !entry || !exit {
			r.Unknown++
			r.Rows = append(r.Rows, q)
			continue
		}
		r.Comparable++
		q.Status = "HYPOTHETICAL_MARK_COMPARISON"
		for i, d := range q.Directions {
			if d == 0 {
				r.Flat[i]++
			} else {
				q.NetTicks[i] = d*(x.Exit.Price-x.Entry.Price) - p.Fee - p.Slippage - p.Funding
			}
			n := q.NetTicks[i]
			r.NetTicks[i] += n
			if n < 0 {
				r.Loss[i]++
			}
			if r.Comparable == 1 || n < r.WorstTicks[i] {
				r.WorstTicks[i] = n
			}
			if r.NetTicks[i] > peaks[i] {
				peaks[i] = r.NetTicks[i]
			}
			if dd := peaks[i] - r.NetTicks[i]; dd > r.DrawdownTicks[i] {
				r.DrawdownTicks[i] = dd
			}
		}
		r.Rows = append(r.Rows, q)
	}
	r.CompleteEconomics = r.Unknown == 0 && r.Comparable > 0
	return r, nil
}
