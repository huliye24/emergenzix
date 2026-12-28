package strategy

import (
	"errors"
	"math/big"
	"strings"
	"unicode/utf8"
)

const C306MaxLots int64 = 1000000000
const C306MaxTicks int64 = 1000000000
const C306MaxScenarios = 64

type C306Identity struct{ Scope, Dataset, Version, Instrument, Venue, SupplySource, PriceSource, DepthSource, PriceUnit, QuantityUnit, TimeUnit string }
type C306Scenario struct {
	ID                                              string
	DepthHaircutBP, PriceShockBP, FeeBP, SlippageBP int64
}
type C306Plan struct {
	Identity                                             C306Identity
	FrozenAt, SnapshotAt, DecisionAt, Cutoff             int64
	SupplyLots, HoldingLots, SupplyAt, SupplyAvailableAt int64
	Scenarios                                            []C306Scenario
}
type C306MarkReceipt struct {
	Identity                   C306Identity
	ReceiptID                  string
	At, AvailableAt, MarkTicks int64
	Known                      bool
}
type C306DepthReceipt struct {
	Identity                       C306Identity
	ReceiptID                      string
	At, AvailableAt, DisplayedLots int64
	Known                          bool
}
type C306Case struct {
	ID, Status, ModeledGrossTicks, ModeledCostTicks, ModeledNetTicks, HoldingBookGapTicks string
	ModeledCoveredLots, UncoveredLots                                                     int64
	Known                                                                                 bool
}
type C306Report struct {
	Identity                                                                                                                     C306Identity
	Status, MarketCapTicks, HoldingBookTicks, DisplayedDepthBookTicks, WorstModeledNetTicks, ActualExitStatus, ActualCostsStatus string
	Expected, Known, Unknown                                                                                                     int
	PriceKnown, DepthKnown, ActualVerified, TradingPermitted                                                                     bool
	DisplayedLots                                                                                                                int64
	Cases                                                                                                                        []C306Case
}

func c306ID(s string) bool {
	return len(s) > 0 && len(s) <= 128 && utf8.ValidString(s) && strings.TrimSpace(s) == s && !strings.ContainsAny(s, "\x00\r\n\t")
}
func c306BP(v int64) bool { return v >= 0 && v <= 10000 }

// Defensive stress arithmetic on caller-supplied synthetic aggregate depth,
// not orderbook sweeping, executable liquidity, price formation or a trade.
// Price shocks and depth reductions are predeclared stresses, not strategies.
// Displayed depth is not guaranteed; actual proceeds and actual costs remain
// UNKNOWN. Per-case fee/slippage BP are additional hypothetical cost proxies;
// funding is not evaluated. No account, token issuance or real-market claim.
func C306Audit(p C306Plan, mark *C306MarkReceipt, depth *C306DepthReceipt) (C306Report, error) {
	bad := func() (C306Report, error) { return C306Report{}, errors.New("invalid C306 synthetic liquidity stress") }
	id := p.Identity
	if id.Scope != "SYNTHETIC_DEFENSIVE" || id.PriceUnit != "QUOTE_TICKS_PER_BASE_LOT" || id.QuantityUnit != "BASE_LOTS" || id.TimeUnit != "UTC-ms" || !c306ID(id.Dataset) || !c306ID(id.Version) || !c306ID(id.Instrument) || !c306ID(id.Venue) || !c306ID(id.SupplySource) || !c306ID(id.PriceSource) || !c306ID(id.DepthSource) || id.SupplySource == id.PriceSource || id.SupplySource == id.DepthSource || id.PriceSource == id.DepthSource || p.FrozenAt <= 0 || p.SnapshotAt <= p.FrozenAt || p.DecisionAt < p.SnapshotAt || p.Cutoff < p.DecisionAt || p.SupplyAt <= 0 || p.SupplyAvailableAt < p.SupplyAt || p.SupplyAvailableAt > p.FrozenAt || p.SupplyLots <= 0 || p.SupplyLots > C306MaxLots || p.HoldingLots < 0 || p.HoldingLots > p.SupplyLots || len(p.Scenarios) < 1 || len(p.Scenarios) > C306MaxScenarios {
		return bad()
	}
	seen := map[string]bool{}
	for _, s := range p.Scenarios {
		if !c306ID(s.ID) || seen[s.ID] || !c306BP(s.DepthHaircutBP) || !c306BP(s.PriceShockBP) || !c306BP(s.FeeBP) || !c306BP(s.SlippageBP) {
			return bad()
		}
		seen[s.ID] = true
	}
	out := C306Report{Identity: id, Status: "UNKNOWN_MISSING_RECEIPTS", ActualExitStatus: "UNKNOWN_NO_ACTUAL_EXIT_EVIDENCE", ActualCostsStatus: "UNKNOWN_ACTUAL_COSTS_FUNDING_NOT_EVALUATED", Expected: len(p.Scenarios)}
	var price, lots int64
	receipt := ""
	if mark != nil && mark.AvailableAt <= p.DecisionAt {
		m := *mark
		if m.Known {
			if m.Identity != id || !c306ID(m.ReceiptID) || m.At != p.SnapshotAt || m.AvailableAt < m.At || m.MarkTicks <= 0 || m.MarkTicks > C306MaxTicks {
				return bad()
			}
			price = m.MarkTicks
			receipt = m.ReceiptID
			out.PriceKnown = true
			out.MarketCapTicks = big.NewInt(price * p.SupplyLots).String()
			out.HoldingBookTicks = big.NewInt(price * p.HoldingLots).String()
		} else if m != (C306MarkReceipt{}) {
			return bad()
		}
	}
	if depth != nil && depth.AvailableAt <= p.DecisionAt {
		d := *depth
		if d.Known {
			if d.Identity != id || !c306ID(d.ReceiptID) || d.ReceiptID == receipt || d.At != p.SnapshotAt || d.AvailableAt < d.At || d.DisplayedLots < 0 || d.DisplayedLots > C306MaxLots {
				return bad()
			}
			lots = d.DisplayedLots
			out.DepthKnown = true
			out.DisplayedLots = lots
		} else if d != (C306DepthReceipt{}) {
			return bad()
		}
	}
	if out.PriceKnown && out.DepthKnown {
		out.DisplayedDepthBookTicks = big.NewInt(price * lots).String()
	}
	var worst *big.Rat
	for _, s := range p.Scenarios {
		r := C306Case{ID: s.ID, Status: "UNKNOWN"}
		if out.PriceKnown && out.DepthKnown {
			// Aggregate synthetic capacity haircut rounded conservatively down in lots.
			coverage := lots * (10000 - s.DepthHaircutBP) / 10000
			if coverage > p.HoldingLots {
				coverage = p.HoldingLots
			}
			r.ModeledCoveredLots = coverage
			r.UncoveredLots = p.HoldingLots - coverage
			gross := new(big.Rat).Mul(big.NewRat(price*coverage, 1), big.NewRat(10000-s.PriceShockBP, 10000))
			cost := new(big.Rat).Mul(gross, big.NewRat(s.FeeBP+s.SlippageBP, 10000))
			net := new(big.Rat).Sub(gross, cost)
			gap := new(big.Rat).Sub(big.NewRat(price*p.HoldingLots, 1), net)
			r.ModeledGrossTicks = gross.RatString()
			r.ModeledCostTicks = cost.RatString()
			r.ModeledNetTicks = net.RatString()
			r.HoldingBookGapTicks = gap.RatString()
			r.Status = "HYPOTHETICAL_AGGREGATE_STRESS_ONLY"
			r.Known = true
			out.Known++
			if worst == nil || net.Cmp(worst) < 0 {
				worst = new(big.Rat).Set(net)
			}
		} else {
			out.Unknown++
		}
		out.Cases = append(out.Cases, r)
	}
	if worst != nil {
		out.Status = "COMPLETE_SYNTHETIC_STRESS_ONLY"
		out.WorstModeledNetTicks = worst.RatString()
	}
	return out, nil
}
