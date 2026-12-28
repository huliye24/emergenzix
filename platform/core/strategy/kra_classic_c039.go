package strategy

import (
	"fmt"
	"math"
	"strings"
)

// T900x352ProtectiveHedge is a standalone analytical European put diagnostic.
// Price is a model, never a supplied quote or trade evidence. Invalid or
// unrepresentable inputs yield NaN; expiry is intrinsic payoff.
type T900x352ProtectiveHedge struct{ Spot, Strike, Years, RiskFree, Volatility float64 }

func c039Finite(x float64) bool { return !math.IsNaN(x) && !math.IsInf(x, 0) }
func (p T900x352ProtectiveHedge) Price() float64 {
	s, k, t, r, v := p.Spot, p.Strike, p.Years, p.RiskFree, p.Volatility
	for _, x := range []float64{s, k, t, r, v} {
		if !c039Finite(x) {
			return math.NaN()
		}
	}
	if s <= 0 || k <= 0 || t < 0 || t > 100 || math.Abs(r) > 10 || v < 0 || v > 10 {
		return math.NaN()
	}
	if t == 0 {
		return p.Payoff(s)
	}
	dk := k * math.Exp(-r*t)
	if !c039Finite(dk) || dk <= 0 {
		return math.NaN()
	}
	lower := math.Max(dk-s, 0)
	sd := v * math.Sqrt(t)
	if sd == 0 {
		return lower
	}
	d1 := (math.Log(s)-math.Log(k)+r*t)/sd + sd/2
	d2 := d1 - sd
	if !c039Finite(d1) || !c039Finite(d2) {
		return math.NaN()
	}
	out := dk*T900x352normalCDF(-d2) - s*T900x352normalCDF(-d1)
	if !c039Finite(out) {
		return math.NaN()
	}
	// Mathematical no-arbitrage bounds; avoid tiny cancellation negatives.
	return math.Min(dk, math.Max(lower, out))
}
func (p T900x352ProtectiveHedge) Payoff(finalSpot float64) float64 {
	if !c039Finite(finalSpot) || finalSpot < 0 || !c039Finite(p.Strike) || p.Strike <= 0 {
		return math.NaN()
	}
	return math.Max(p.Strike-finalSpot, 0)
}
func T900x352normalCDF(x float64) float64 { return .5 * math.Erfc(-x/math.Sqrt2) }

const c039MaxPaths = 128
const c039MaxSlots = 256
const c039MaxMoney int64 = 1000000000
const c039MaxQty int64 = 1000
const c039MaxTime int64 = 253402300799999

type C039Identity struct{ Scope, DatasetVersion, Instrument, Venue, QuoteUnit, OptionContract, SettlementStyle string }
type C039Plan struct {
	Identity                                                                                 C039Identity
	FrozenAt, Cutoff, Strike, Quantity, HedgeQuantity, GapThreshold                          int64
	Side                                                                                     int   // +1 long with put; -1 short with call. Cash settlement multiplier 1.
	UnderlyingFeePerUnit, UnderlyingSlippagePerUnit, OptionFeePerUnit, OptionSlippagePerUnit int64 // total round-trip/settlement charges
	Slots                                                                                    []int64
	PathIDs                                                                                  []string
}
type C039Mark struct {
	Identity                                                  C039Identity
	PathID                                                    string
	At, AvailableAt                                           int64
	SpotKnown, OptionMarkKnown, FundingKnown, SettlementKnown bool
	Spot, OptionMark, FundingPerUnit                          int64
	EntryStatus                                               string // first slot only: PAIRED_SYNTHETIC, NO_ENTRY, HEDGE_NO_FILL, UNKNOWN
	Premium                                                   int64  // only explicit PAIRED_SYNTHETIC; no BS-imputed quote
}
type C039Outcome struct {
	PathID, Status                                                                                      string
	Expected, Observed, Missing, QuoteMissing                                                           int
	BaselineKnown, HedgedKnown, Matched                                                                 bool
	BaselineNet, HedgedNet, BaselineDrawdown, HedgedDrawdown, ProtectionCost, Settlement, MaxAdverseGap int64
	GapCount                                                                                            int
}
type C039Report struct {
	Identity                                                                                       C039Identity
	Scope                                                                                          string
	Expected, Matched, Unknown, Flat, BaselineKnown, HedgedKnown, BaselineNegative, HedgedNegative int
	BaselineNetSum, HedgedNetSum, MatchedHedgedMinusBaseline, BaselineLeftTail, HedgedLeftTail     int64
	Outcomes                                                                                       []C039Outcome
	ActualVerified                                                                                 bool
}

func c039ID(s string) bool {
	return len(s) > 0 && len(s) <= 128 && strings.TrimSpace(s) == s && !strings.ContainsAny(s, "\x00\t\r\n")
}
func c039Time(t int64) bool  { return t > 0 && t <= c039MaxTime }
func c039Money(v int64) bool { return v >= 0 && v <= c039MaxMoney }
func c039Intrinsic(side int, strike, spot int64) int64 {
	v := int64(side) * (strike - spot)
	if v < 0 {
		return 0
	}
	return v
}

// C039ProtectivePath compares the same synthetic underlying mark path with
// and without an explicit premium receipt and caller-provided option marks.
// No actual fill/quote or settlement is inferred from an analytical price.
// Terminal European cash payoff requires a supplied settlement observation.
func C039ProtectivePath(p C039Plan, rows []C039Mark) (C039Report, error) {
	fail := func() (C039Report, error) {
		return C039Report{}, fmt.Errorf("C039 invalid frozen synthetic hedge evidence")
	}
	id := p.Identity
	for _, v := range []string{id.DatasetVersion, id.Instrument, id.Venue, id.QuoteUnit, id.OptionContract} {
		if !c039ID(v) {
			return fail()
		}
	}
	if id.Scope != "SYNTHETIC_OFFLINE" || id.SettlementStyle != "EUROPEAN_CASH_MULTIPLIER_ONE" || !c039Time(p.FrozenAt) || !c039Time(p.Cutoff) || p.FrozenAt >= p.Cutoff || !c039Money(p.Strike) || p.Strike == 0 || p.Quantity <= 0 || p.Quantity > c039MaxQty || p.HedgeQuantity <= 0 || p.HedgeQuantity > p.Quantity || (p.Side != 1 && p.Side != -1) || p.GapThreshold <= 0 || p.GapThreshold > c039MaxMoney || len(p.Slots) < 2 || len(p.Slots) > c039MaxSlots || len(p.PathIDs) == 0 || len(p.PathIDs) > c039MaxPaths || len(rows) > len(p.Slots)*len(p.PathIDs) {
		return fail()
	}
	for _, v := range []int64{p.UnderlyingFeePerUnit, p.UnderlyingSlippagePerUnit, p.OptionFeePerUnit, p.OptionSlippagePerUnit} {
		if !c039Money(v) {
			return fail()
		}
	}
	slot := map[int64]int{}
	prev := p.FrozenAt
	for i, t := range p.Slots {
		if !c039Time(t) || t <= prev || t > p.Cutoff {
			return fail()
		}
		prev = t
		slot[t] = i
	}
	ids := map[string]bool{}
	for _, v := range p.PathIDs {
		if !c039ID(v) || ids[v] {
			return fail()
		}
		ids[v] = true
	}
	type key struct {
		id string
		at int64
	}
	by := map[key]C039Mark{}
	for _, m := range rows {
		i, ok := slot[m.At]
		k := key{m.PathID, m.At}
		if !ok || !ids[m.PathID] || m.Identity != id || !c039Time(m.AvailableAt) || m.AvailableAt < m.At || m.AvailableAt > p.Cutoff {
			return fail()
		}
		if _, ok := by[k]; ok {
			return fail()
		}
		if m.SpotKnown {
			if !c039Money(m.Spot) {
				return fail()
			}
		} else if m.Spot != 0 {
			return fail()
		}
		if m.OptionMarkKnown {
			if !c039Money(m.OptionMark) {
				return fail()
			}
		} else if m.OptionMark != 0 {
			return fail()
		}
		if m.FundingPerUnit < -c039MaxMoney || m.FundingPerUnit > c039MaxMoney || (!m.FundingKnown && m.FundingPerUnit != 0) {
			return fail()
		}
		if i == 0 {
			if m.AvailableAt != m.At || m.FundingPerUnit != 0 || m.SettlementKnown || !c039Money(m.Premium) {
				return fail()
			}
			switch m.EntryStatus {
			case "PAIRED_SYNTHETIC":
				if !m.SpotKnown {
					return fail()
				}
			case "NO_ENTRY", "HEDGE_NO_FILL", "UNKNOWN":
				if m.Premium != 0 {
					return fail()
				}
			default:
				return fail()
			}
		} else if m.EntryStatus != "" || m.Premium != 0 {
			return fail()
		}
		if i != len(p.Slots)-1 && m.SettlementKnown {
			return fail()
		}
		if m.SettlementKnown && !m.SpotKnown {
			return fail()
		}
		if i == len(p.Slots)-1 && m.OptionMarkKnown && m.SpotKnown && m.OptionMark != c039Intrinsic(p.Side, p.Strike, m.Spot) {
			return fail()
		}
		by[k] = m
	}
	out := C039Report{Identity: id, Scope: "SYNTHETIC_MARKED_PATH_NOT_ACTUAL_EXECUTION", Expected: len(p.PathIDs)}
	for _, path := range p.PathIDs {
		v := C039Outcome{PathID: path, Status: "UNKNOWN", Expected: len(p.Slots)}
		entry, found := by[key{path, p.Slots[0]}]
		for _, at := range p.Slots {
			if m, ok := by[key{path, at}]; ok && m.SpotKnown {
				v.Observed++
			} else {
				v.Missing++
			}
		}
		if found && entry.EntryStatus == "NO_ENTRY" {
			v.BaselineKnown, v.HedgedKnown, v.Matched = true, true, true
			v.Status = "FLAT_NO_ENTRY"
			out.Flat++
		} else if found && entry.SpotKnown && entry.EntryStatus != "UNKNOWN" && entry.Spot > 0 {
			baselineOK := true
			hedgeOK := entry.EntryStatus == "PAIRED_SYNTHETIC"
			underlyingCost := (p.UnderlyingFeePerUnit + p.UnderlyingSlippagePerUnit) * p.Quantity
			optionCost := (p.OptionFeePerUnit + p.OptionSlippagePerUnit + entry.Premium) * p.HedgeQuantity
			var basePeak, hedgePeak, baseDD, hedgeDD, funding, baseNet, hedgeNet, last int64
			last = entry.Spot
			if hedgeOK {
				v.ProtectionCost = optionCost
			}
			for i, at := range p.Slots {
				m, ok := by[key{path, at}]
				if !ok || !m.SpotKnown || (i > 0 && !m.FundingKnown) {
					baselineOK = false
					hedgeOK = false
					break
				}
				if i > 0 {
					funding += m.FundingPerUnit * p.Quantity
					gap := int64(p.Side) * (last - m.Spot)
					if gap > v.MaxAdverseGap {
						v.MaxAdverseGap = gap
					}
					if gap >= p.GapThreshold {
						v.GapCount++
					}
				}
				last = m.Spot
				baseNet = int64(p.Side)*(m.Spot-entry.Spot)*p.Quantity - underlyingCost - funding
				if baseNet > basePeak {
					basePeak = baseNet
				}
				if basePeak-baseNet > baseDD {
					baseDD = basePeak - baseNet
				}
				if hedgeOK {
					mark := m.OptionMark
					if i == len(p.Slots)-1 {
						if !m.SettlementKnown {
							v.QuoteMissing++
							hedgeOK = false
							continue
						}
						mark = c039Intrinsic(p.Side, p.Strike, m.Spot)
						v.Settlement = mark * p.HedgeQuantity
					} else if !m.OptionMarkKnown {
						v.QuoteMissing++
						hedgeOK = false
						continue
					}
					hedgeNet = baseNet - optionCost + mark*p.HedgeQuantity
					if hedgeNet > hedgePeak {
						hedgePeak = hedgeNet
					}
					if hedgePeak-hedgeNet > hedgeDD {
						hedgeDD = hedgePeak - hedgeNet
					}
				}
			}
			if baselineOK {
				v.BaselineKnown = true
				v.BaselineNet, v.BaselineDrawdown = baseNet, baseDD
			}
			if hedgeOK && baselineOK {
				v.HedgedKnown = true
				v.HedgedNet, v.HedgedDrawdown = hedgeNet, hedgeDD
				v.Status = "MATCHED_SYNTHETIC_SETTLEMENT"
			}
			if !v.HedgedKnown && entry.EntryStatus == "HEDGE_NO_FILL" {
				v.Status = "HEDGE_NO_FILL"
			}
			v.Matched = v.BaselineKnown && v.HedgedKnown
		}
		if v.BaselineKnown {
			out.BaselineKnown++
			out.BaselineNetSum += v.BaselineNet
			if out.BaselineKnown == 1 || v.BaselineNet < out.BaselineLeftTail {
				out.BaselineLeftTail = v.BaselineNet
			}
			if v.BaselineNet < 0 {
				out.BaselineNegative++
			}
		}
		if v.HedgedKnown {
			out.HedgedKnown++
			out.HedgedNetSum += v.HedgedNet
			if out.HedgedKnown == 1 || v.HedgedNet < out.HedgedLeftTail {
				out.HedgedLeftTail = v.HedgedNet
			}
			if v.HedgedNet < 0 {
				out.HedgedNegative++
			}
		}
		if v.Matched {
			out.Matched++
			out.MatchedHedgedMinusBaseline += v.HedgedNet - v.BaselineNet
		} else {
			out.Unknown++
		}
		out.Outcomes = append(out.Outcomes, v)
	}
	return out, nil
}
