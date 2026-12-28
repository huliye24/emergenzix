package strategy

import (
	"fmt"
	"math"
	"strings"
)

// T900x361PositionChange preserves the legacy ordinal sign comparator.
// Its second argument is not market open interest and never proves ownership.
type T900x361PositionChange struct{ PriceChange, T900x361PositionChange float64 }

func T900x361NewPositionChange(priceChange, positionChange float64) *T900x361PositionChange {
	return &T900x361PositionChange{priceChange, positionChange}
}
func (pc *T900x361PositionChange) Diverged() bool {
	if pc == nil || math.IsNaN(pc.PriceChange) || math.IsInf(pc.PriceChange, 0) || math.IsNaN(pc.T900x361PositionChange) || math.IsInf(pc.T900x361PositionChange, 0) {
		return false
	}
	return pc.PriceChange > 0 && pc.T900x361PositionChange < 0 || pc.PriceChange < 0 && pc.T900x361PositionChange > 0
}

const c046MaxSlots = 10000
const c046MaxValue int64 = 1000000000000
const c046MaxTime int64 = 253402300799999

type C046Identity struct {
	Scope, DatasetVersion, Venue, Instrument, PriceSource, OISource, PriceUnit, OIUnit string
}
type C046Plan struct {
	Identity                                       C046Identity
	FrozenAt, Start, StepMS, DecisionLagMS, Cutoff int64
	ExpectedSlots                                  int
}
type C046Snapshot struct {
	Identity                                 C046Identity
	EventAt, PriceAvailableAt, OIAvailableAt int64
	PriceKnown, OIKnown                      bool
	Price, TotalOI                           int64
}
type C046Pair struct {
	KnownAt                                          int64
	From, To, DecisionAt                             int64
	Status                                           string
	Known                                            bool
	PriceDelta, OIDelta                              int64
	PriceRelativeNumerator, PriceRelativeDenominator int64
	OIRelativeKnown                                  bool
	OIRelativeNumerator, OIRelativeDenominator       int64
}
type C046Report struct {
	Identity                                                                                                                             C046Identity
	Scope, Status, EconomicStatus                                                                                                        string
	ExpectedSlots, ReceivedSlots, ExpectedPairs, KnownPairs, UnknownPairs, MissingPairs, LatePairs                                       int
	PriceUpOIUp, PriceUpOIDown, PriceDownOIUp, PriceDownOIDown, PriceFlatOIUp, PriceFlatOIDown, PriceUpOIFlat, PriceDownOIFlat, BothFlat int
	Pairs                                                                                                                                []C046Pair
	ActualVerified, LongShortOwnershipInferred                                                                                           bool
}

func c046ID(s string) bool {
	return len(s) > 0 && len(s) <= 128 && strings.TrimSpace(s) == s && !strings.ContainsAny(s, "\x00\r\n\t")
}
func c046Time(t int64) bool { return t > 0 && t <= c046MaxTime }
func c046Sign(x int64) int {
	if x > 0 {
		return 1
	}
	if x < 0 {
		return -1
	}
	return 0
}

// C046PublishedOI classifies adjacent complete published market-total OI and
// price snapshots. Both observations must be available by the frozen later
// event's decision time and overall cutoff. OI is outstanding contract lots,
// not quote notional, personal holdings, or evidence of long/short ownership.
// This diagnostic never generates signals, positions, cash flow or P&L.
func C046PublishedOI(p C046Plan, rows []C046Snapshot) (C046Report, error) {
	fail := func() (C046Report, error) {
		return C046Report{Status: "INVALID"}, fmt.Errorf("invalid C046 frozen published OI study")
	}
	id := p.Identity
	for _, v := range []string{id.DatasetVersion, id.Venue, id.Instrument, id.PriceSource, id.OISource} {
		if !c046ID(v) {
			return fail()
		}
	}
	if id.Scope != "SYNTHETIC_OFFLINE" || id.PriceUnit != "QUOTE_ATOMS_PER_BASE_UNIT" || id.OIUnit != "TOTAL_OPEN_CONTRACT_LOTS" || !c046Time(p.FrozenAt) || !c046Time(p.Start) || !c046Time(p.Cutoff) || p.FrozenAt >= p.Start || p.Cutoff < p.FrozenAt || p.StepMS <= 0 || p.DecisionLagMS < 0 || p.DecisionLagMS >= p.StepMS || p.ExpectedSlots < 2 || p.ExpectedSlots > c046MaxSlots || len(rows) > p.ExpectedSlots || int64(p.ExpectedSlots-1) > (c046MaxTime-p.Start)/p.StepMS {
		return fail()
	}
	last := p.Start + int64(p.ExpectedSlots-1)*p.StepMS
	if p.DecisionLagMS > c046MaxTime-last {
		return fail()
	}
	by := make(map[int64]C046Snapshot, len(rows))
	prev := int64(0)
	for _, v := range rows {
		if v.Identity != id || v.EventAt < p.Start || v.EventAt > last || (v.EventAt-p.Start)%p.StepMS != 0 || v.EventAt <= prev {
			return fail()
		}
		prev = v.EventAt
		valid := func(known bool, available, value int64, min int64) bool {
			if !known {
				return available == 0 && value == 0
			}
			if !c046Time(available) || available < v.EventAt {
				return false
			}
			if available > p.Cutoff {
				return true
			} // unavailable numeric suffix not read
			return value >= min && value <= c046MaxValue
		}
		if !valid(v.PriceKnown, v.PriceAvailableAt, v.Price, 1) || !valid(v.OIKnown, v.OIAvailableAt, v.TotalOI, 0) {
			return fail()
		}
		// Only actually visible components enter the as-of census or pair status.
		if !v.PriceKnown || v.PriceAvailableAt > p.Cutoff {
			v.PriceKnown = false
			v.PriceAvailableAt = 0
			v.Price = 0
		}
		if !v.OIKnown || v.OIAvailableAt > p.Cutoff {
			v.OIKnown = false
			v.OIAvailableAt = 0
			v.TotalOI = 0
		}
		if v.PriceKnown || v.OIKnown {
			by[v.EventAt] = v
		}
	}
	r := C046Report{Identity: id, Scope: "SYNTHETIC_TOTAL_OI_PRICE_QUADRANTS_NOT_DIRECTION", Status: "UNKNOWN_INCOMPLETE_COHORT", EconomicStatus: "UNKNOWN_NO_EXECUTION_OR_COST_EVIDENCE", ExpectedSlots: p.ExpectedSlots, ReceivedSlots: len(by), ExpectedPairs: p.ExpectedSlots - 1}
	for i := 1; i < p.ExpectedSlots; i++ {
		t := p.Start + int64(i)*p.StepMS
		d := t + p.DecisionLagMS
		z := C046Pair{From: t - p.StepMS, To: t, DecisionAt: d, Status: "UNKNOWN_MISSING"}
		if d > p.Cutoff {
			r.UnknownPairs++
			r.LatePairs++
			z.Status = "UNKNOWN_DECISION_AFTER_CUTOFF"
			r.Pairs = append(r.Pairs, z)
			continue
		}
		a, ao := by[z.From]
		b, bo := by[z.To]
		if !ao || !bo || !a.PriceKnown || !a.OIKnown || !b.PriceKnown || !b.OIKnown {
			r.UnknownPairs++
			r.MissingPairs++
			r.Pairs = append(r.Pairs, z)
			continue
		}
		if d > p.Cutoff || a.PriceAvailableAt > d || a.OIAvailableAt > d || b.PriceAvailableAt > d || b.OIAvailableAt > d {
			r.UnknownPairs++
			r.LatePairs++
			z.Status = "UNKNOWN_LATE_PUBLICATION"
			r.Pairs = append(r.Pairs, z)
			continue
		}
		z.Known = true
		for _, at := range []int64{a.PriceAvailableAt, a.OIAvailableAt, b.PriceAvailableAt, b.OIAvailableAt} {
			if at > z.KnownAt {
				z.KnownAt = at
			}
		}
		z.PriceDelta = b.Price - a.Price
		z.OIDelta = b.TotalOI - a.TotalOI
		z.PriceRelativeNumerator = z.PriceDelta
		z.PriceRelativeDenominator = a.Price
		if a.TotalOI > 0 {
			z.OIRelativeKnown = true
			z.OIRelativeNumerator = z.OIDelta
			z.OIRelativeDenominator = a.TotalOI
		}
		switch [2]int{c046Sign(z.PriceDelta), c046Sign(z.OIDelta)} {
		case [2]int{1, 1}:
			z.Status = "PRICE_UP_OI_UP"
			r.PriceUpOIUp++
		case [2]int{1, -1}:
			z.Status = "PRICE_UP_OI_DOWN"
			r.PriceUpOIDown++
		case [2]int{-1, 1}:
			z.Status = "PRICE_DOWN_OI_UP"
			r.PriceDownOIUp++
		case [2]int{-1, -1}:
			z.Status = "PRICE_DOWN_OI_DOWN"
			r.PriceDownOIDown++
		case [2]int{0, 1}:
			z.Status = "PRICE_FLAT_OI_UP"
			r.PriceFlatOIUp++
		case [2]int{0, -1}:
			z.Status = "PRICE_FLAT_OI_DOWN"
			r.PriceFlatOIDown++
		case [2]int{1, 0}:
			z.Status = "PRICE_UP_OI_FLAT"
			r.PriceUpOIFlat++
		case [2]int{-1, 0}:
			z.Status = "PRICE_DOWN_OI_FLAT"
			r.PriceDownOIFlat++
		default:
			z.Status = "BOTH_FLAT"
			r.BothFlat++
		}
		r.KnownPairs++
		r.Pairs = append(r.Pairs, z)
	}
	if r.UnknownPairs == 0 {
		r.Status = "COMPLETE_SYNTHETIC_QUADRANTS"
	}
	return r, nil
}
