package strategy

import (
	"errors"
	"math"
	"math/big"
	"strings"

	"github.com/huliye24/emergenzix/platform/core/domain"
)

const c030MaxRows = 8192
const c030MaxPeriod = 512

func c030Finite(x float64) bool  { return !math.IsNaN(x) && !math.IsInf(x, 0) }
func c030Rat(x float64) *big.Rat { return new(big.Rat).SetFloat64(x) }
func c030Float(x *big.Rat) (float64, bool) {
	v, _ := x.Float64()
	if !c030Finite(v) || (v == 0 && x.Sign() != 0) {
		return 0, false
	}
	return v, true
}
func c030Token(s string) bool {
	return len(s) > 0 && len(s) <= 128 && strings.TrimSpace(s) == s && !strings.ContainsAny(s, "\x00\r\n\t")
}
func c030Valid(h, l, c, v float64) bool {
	return c030Finite(h) && c030Finite(l) && c030Finite(c) && c030Finite(v) && l > 0 && h >= l && c >= l && c <= h && v >= 0
}
func c030LegacyWindow(bars []domain.Bar, period int) bool {
	if period < 1 || period > c030MaxPeriod || len(bars) <= period || len(bars) > c030MaxRows {
		return false
	}
	for i, b := range bars {
		if !c030Valid(b.High, b.Low, b.Close, b.Volume) || b.Instrument != bars[0].Instrument || b.Interval != bars[0].Interval {
			return false
		}
		if i > 0 && ((b.CloseTime != 0 || bars[i-1].CloseTime != 0) && b.CloseTime <= bars[i-1].CloseTime) {
			return false
		}
	}
	return true
}
func c030Bounds(bars []domain.Bar) (float64, float64) {
	hi, lo := bars[0].High, bars[0].Low
	for _, b := range bars[1:] {
		hi = math.Max(hi, b.High)
		lo = math.Min(lo, b.Low)
	}
	return hi, lo
}

// Legacy ordinal helpers are arithmetic-only; false includes UNKNOWN.
func T900x343DonchianBreakout(bars []domain.Bar, period int) (bool, string) {
	if !c030LegacyWindow(bars, period) {
		return false, ""
	}
	n := len(bars)
	hi, lo := c030Bounds(bars[n-period-1 : n-1])
	c := bars[n-1].Close
	if c > hi {
		return true, "up"
	}
	if c < lo {
		return true, "down"
	}
	return false, ""
}
func T900x343VolumeAboveHistoricalAverage(bars []domain.Bar, period int) bool {
	if !c030LegacyWindow(bars, period) {
		return false
	}
	var sum big.Rat
	n := len(bars)
	for _, b := range bars[n-period-1 : n-1] {
		sum.Add(&sum, c030Rat(b.Volume))
	}
	return sum.Sign() > 0 && new(big.Rat).Mul(c030Rat(bars[n-1].Volume), big.NewRat(int64(period), 1)).Cmp(&sum) > 0
}
func T900x343BreakoutConfirmed(bars []domain.Bar, period int) bool {
	ok, _ := T900x343DonchianBreakout(bars, period)
	return ok && T900x343VolumeAboveHistoricalAverage(bars, period)
}
func T900x343ChannelRange(bars []domain.Bar, period int) float64 {
	if !c030LegacyWindow(bars, period) {
		return math.NaN()
	}
	n := len(bars)
	hi, lo := c030Bounds(bars[n-period-1 : n-1])
	return hi - lo
}

type C030Identity struct{ Scope, Dataset, Version, Source, Instrument, PriceUnit, VolumeUnit, TimeUnit string }
type C030Plan struct {
	Identity                              C030Identity
	FrozenAt, FirstEnd, Step, Lag, Cutoff int64
	Count, Period, Horizon                int
	// Fixed modeled round-trip fee+slippage in basis points. Not observed costs.
	RoundTripCostBP int64
}
type C030Bar struct {
	Identity                 C030Identity
	End, AvailableAt         int64
	High, Low, Close, Volume float64
	Known                    bool
}
type C030Row struct {
	End, DecisionAt, OutcomeEnd                                     int64
	Bare, Confirmed                                                 string
	PriorHigh, PriorLow, PriorVolumeMean                            float64
	VolumeKnown, OutcomeKnown, CommonKnown                          bool
	RawForwardReturn, BareHypotheticalNet, ConfirmedHypotheticalNet float64
}
type C030Summary struct {
	Eligible, Missing, BareBreakouts, ConfirmedBreakouts, RejectedBreakouts, NoBreakout int
	BareMeanNet, ConfirmedMeanNet, IncrementMeanNet                                     float64
	MeanKnown                                                                           bool
}
type C030Report struct {
	Expected, Observed, Missing                   int
	Rows                                          []C030Row
	Summary                                       C030Summary
	Status, Execution, Costs, Drawdown, Empirical string
}

func c030Direction(v, hi, lo float64) string {
	if v > hi {
		return "UP"
	}
	if v < lo {
		return "DOWN"
	}
	return "NONE"
}
func c030Unit(z C030Identity) bool {
	q, b, ok := strings.Cut(z.PriceUnit, "/")
	return ok && c030Token(q) && c030Token(b) && q != b && b == z.VolumeUnit && !strings.Contains(q, "/") && !strings.Contains(b, "/")
}
func C030Audit(p C030Plan, in []C030Bar) (C030Report, error) {
	bad := C030Report{Status: "INVALID", Execution: "NOT_EVALUATED", Costs: "MODELED_NOT_ACTUAL", Drawdown: "NOT_EVALUATED", Empirical: "HOLD"}
	z := p.Identity
	if z.Scope != "SYNTHETIC_ONLY" || !c030Token(z.Dataset) || !c030Token(z.Version) || !c030Token(z.Source) || !c030Token(z.Instrument) || !c030Unit(z) || z.TimeUnit != "UTC-ms" ||
		p.Count < 1 || p.Count > c030MaxRows || p.Period < 1 || p.Period > c030MaxPeriod || p.Horizon < 1 || p.Horizon > c030MaxPeriod || p.Count > 1000000/p.Period || p.RoundTripCostBP < 0 || p.RoundTripCostBP > 10000 || p.Step <= 0 || p.Lag < 0 || p.Lag >= p.Step || p.FrozenAt < 0 || p.FirstEnd <= p.FrozenAt || p.Cutoff < p.FirstEnd || (p.Cutoff-p.FirstEnd)/p.Step != int64(p.Count-1) || len(in) > p.Count {
		return bad, errors.New("invalid frozen C030 plan")
	}
	rows := make([]C030Bar, p.Count)
	last := -1
	known := 0
	for _, b := range in {
		if b.Identity != z || b.End < p.FirstEnd || b.End > p.Cutoff || (b.End-p.FirstEnd)%p.Step != 0 {
			return bad, errors.New("C030 identity/grid")
		}
		i := int((b.End - p.FirstEnd) / p.Step)
		if i <= last || i >= p.Count {
			return bad, errors.New("C030 duplicate/order")
		}
		last = i
		if !b.Known {
			if b.AvailableAt != 0 || b.High != 0 || b.Low != 0 || b.Close != 0 || b.Volume != 0 {
				return bad, errors.New("C030 missing payload")
			}
			continue
		}
		if b.AvailableAt < b.End || b.AvailableAt > p.Cutoff || b.AvailableAt-b.End > p.Lag || !c030Valid(b.High, b.Low, b.Close, b.Volume) {
			return bad, errors.New("C030 invalid/late bar")
		}
		rows[i] = b
		known++
	}
	out := C030Report{Expected: p.Count, Observed: known, Missing: p.Count - known, Status: "UNKNOWN", Execution: "NOT_EVALUATED", Costs: "MODELED_NOT_ACTUAL", Drawdown: "NOT_EVALUATED", Empirical: "HOLD"}
	var sumBare, sumConfirmed, sumInc big.Rat
	fee := big.NewRat(p.RoundTripCostBP, 10000)
	for i := range rows {
		at := p.FirstEnd + int64(i)*p.Step
		r := C030Row{End: at, Bare: "UNKNOWN", Confirmed: "UNKNOWN"}
		if p.Lag <= p.Cutoff-at {
			r.DecisionAt = at + p.Lag
		}
		if i >= p.Period && rows[i].Known && r.DecisionAt != 0 {
			hi, lo := rows[i-p.Period].High, rows[i-p.Period].Low
			all := true
			var vs big.Rat
			for _, b := range rows[i-p.Period : i] {
				if !b.Known {
					all = false
					break
				}
				hi = math.Max(hi, b.High)
				lo = math.Min(lo, b.Low)
				vs.Add(&vs, c030Rat(b.Volume))
			}
			if all {
				r.PriorHigh, r.PriorLow = hi, lo
				r.Bare = c030Direction(rows[i].Close, hi, lo)
				if vs.Sign() > 0 {
					r.PriorVolumeMean, r.VolumeKnown = c030Float(new(big.Rat).Quo(&vs, big.NewRat(int64(p.Period), 1)))
					if r.VolumeKnown {
						r.Confirmed = "NONE"
						if new(big.Rat).Mul(c030Rat(rows[i].Volume), big.NewRat(int64(p.Period), 1)).Cmp(&vs) > 0 {
							r.Confirmed = r.Bare
						}
					}
				}
			}
		}
		if i >= p.Period && i+p.Horizon < p.Count {
			out.Summary.Eligible++
			j := i + p.Horizon
			r.OutcomeEnd = p.FirstEnd + int64(j)*p.Step
			var ret big.Rat
			if rows[i].Known && rows[j].Known && r.DecisionAt != 0 && r.OutcomeEnd > r.DecisionAt {
				ret.Quo(new(big.Rat).Sub(c030Rat(rows[j].Close), c030Rat(rows[i].Close)), c030Rat(rows[i].Close))
				r.RawForwardReturn, r.OutcomeKnown = c030Float(&ret)
			}
			if r.OutcomeKnown && r.Bare != "UNKNOWN" && r.Confirmed != "UNKNOWN" {
				net := func(d string) *big.Rat {
					if d == "NONE" {
						return new(big.Rat)
					}
					v := new(big.Rat).Set(&ret)
					if d == "DOWN" {
						v.Neg(v)
					}
					return v.Sub(v, fee)
				}
				b, c := net(r.Bare), net(r.Confirmed)
				var bok, cok bool
				r.BareHypotheticalNet, bok = c030Float(b)
				r.ConfirmedHypotheticalNet, cok = c030Float(c)
				if bok && cok {
					r.CommonKnown = true
					sumBare.Add(&sumBare, b)
					sumConfirmed.Add(&sumConfirmed, c)
					sumInc.Add(&sumInc, new(big.Rat).Sub(c, b))
					if r.Bare == "NONE" {
						out.Summary.NoBreakout++
					} else {
						out.Summary.BareBreakouts++
						if r.Confirmed == "NONE" {
							out.Summary.RejectedBreakouts++
						} else {
							out.Summary.ConfirmedBreakouts++
						}
					}
				}
			}
			if !r.CommonKnown {
				out.Summary.Missing++
			}
		}
		out.Rows = append(out.Rows, r)
	}
	// Use the common known matched opportunities only. If any expected cell is
	// missing, omit aggregate means rather than silently select on future data.
	if out.Summary.Eligible > 0 && out.Summary.Missing == 0 {
		den := big.NewRat(int64(out.Summary.Eligible), 1)
		var a, b, c bool
		out.Summary.BareMeanNet, a = c030Float(new(big.Rat).Quo(&sumBare, den))
		out.Summary.ConfirmedMeanNet, b = c030Float(new(big.Rat).Quo(&sumConfirmed, den))
		out.Summary.IncrementMeanNet, c = c030Float(new(big.Rat).Quo(&sumInc, den))
		out.Summary.MeanKnown = a && b && c
		if out.Summary.MeanKnown {
			out.Status = "SYNTHETIC_COMPARISON_ONLY"
		} else {
			out.Summary.BareMeanNet, out.Summary.ConfirmedMeanNet, out.Summary.IncrementMeanNet = 0, 0, 0
		}
	}
	return out, nil
}
