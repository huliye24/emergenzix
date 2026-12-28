package strategy

import (
	"errors"
	"strings"
)

// Legacy compatibility: counts nearby liquidation timestamps, NOT recovery.
// Invalid sequence returns -1; fewer than two valid timestamps has zero pairs.
func T900x360RecoverCount(ts []int, w int) int {
	if w <= 0 || len(ts) > 1000000 {
		return -1
	}
	for i, v := range ts {
		if v <= 0 || i > 0 && v <= ts[i-1] {
			return -1
		}
	}
	n := 0
	for i := 1; i < len(ts); i++ {
		if ts[i]-ts[i-1] <= w {
			n++
		}
	}
	return n
}

type C047Identity struct{ Scope, Instrument, Venue, QuoteSource, LiquidationSource, DatasetVersion, PriceUnit, LiquidationUnit string }
type C047Plan struct {
	Identity                                       C047Identity
	FrozenAt, PreAt, ShockAt, PostAt, Cutoff       int64
	MinimumLiquidationAtoms, MinimumPriceMoveTicks int64
}
type C047Mark struct {
	Identity                         C047Identity
	EventAt, AvailableAt, PriceTicks int64
}
type C047LiquidationReceipt struct {
	Identity                                                                       C047Identity
	WindowStart, WindowEnd, AvailableAt, LongLiquidatedAtoms, ShortLiquidatedAtoms int64
	ReceiptID                                                                      string
}
type C047Report struct {
	Status, LiquidationStatus, Impulse, Outcome, ExecutionStatus                   string
	ExpectedMarks, ObservedMarks, ExpectedReceipts, ObservedReceipts               int
	LongLiquidatedAtoms, ShortLiquidatedAtoms, InitialMoveTicks, FollowupMoveTicks int64
	ReceiptKnownAt, ImpulseKnownAt, OutcomeKnownAt                                 int64
	InitialMoveKnown, FollowupMoveKnown, ActualVerified, EconomicOutcomeKnown      bool
}

func c047id(s string) bool {
	return len(s) > 0 && len(s) <= 128 && strings.TrimSpace(s) == s && !strings.ContainsAny(s, "\x00\n\r\t")
}
func c047valid(i C047Identity) bool {
	return i.Scope == "SYNTHETIC_OFFLINE" && c047id(i.Instrument) && c047id(i.Venue) && c047id(i.QuoteSource) && c047id(i.LiquidationSource) && i.QuoteSource != i.LiquidationSource && c047id(i.DatasetVersion) && i.PriceUnit == "TICK" && i.LiquidationUnit == "ATOM"
}
func C047Audit(p C047Plan, marks []C047Mark, receipts []C047LiquidationReceipt) (C047Report, error) {
	bad := func() (C047Report, error) {
		return C047Report{Status: "INVALID"}, errors.New("invalid C047 synthetic evidence")
	}
	const capValue = 1000000000000
	if !c047valid(p.Identity) || p.FrozenAt <= 0 || p.PreAt <= p.FrozenAt || p.ShockAt <= p.PreAt || p.PostAt <= p.ShockAt || p.Cutoff < p.ShockAt || p.MinimumLiquidationAtoms <= 0 || p.MinimumLiquidationAtoms > capValue || p.MinimumPriceMoveTicks <= 0 || p.MinimumPriceMoveTicks > capValue || len(marks) > 3 || len(receipts) > 1 {
		return bad()
	}
	r := C047Report{Status: "SYNTHETIC_ONLY", LiquidationStatus: "UNKNOWN", Impulse: "UNKNOWN", Outcome: "UNKNOWN", ExecutionStatus: "NO_EXECUTION_EVIDENCE", ExpectedMarks: 3, ExpectedReceipts: 1}
	vals := map[int64]int64{}
	availability := map[int64]int64{}
	seen := map[int64]bool{}
	for _, v := range marks {
		if v.Identity != p.Identity || (v.EventAt != p.PreAt && v.EventAt != p.ShockAt && v.EventAt != p.PostAt) || seen[v.EventAt] || v.AvailableAt < v.EventAt {
			return bad()
		}
		seen[v.EventAt] = true
		if v.AvailableAt > p.Cutoff {
			continue
		}
		if v.PriceTicks <= 0 || v.PriceTicks > capValue {
			return bad()
		}
		vals[v.EventAt] = v.PriceTicks
		availability[v.EventAt] = v.AvailableAt
		r.ObservedMarks++
	}
	// Complete supplied receipt for frozen (PreAt, ShockAt], not inferred from quotes.
	for _, v := range receipts {
		if v.Identity != p.Identity || v.WindowStart != p.PreAt || v.WindowEnd != p.ShockAt || v.AvailableAt < v.WindowEnd {
			return bad()
		}
		if v.AvailableAt > p.Cutoff {
			continue
		}
		if !c047id(v.ReceiptID) || v.LongLiquidatedAtoms < 0 || v.LongLiquidatedAtoms > capValue || v.ShortLiquidatedAtoms < 0 || v.ShortLiquidatedAtoms > capValue {
			return bad()
		}
		r.ObservedReceipts = 1
		r.ReceiptKnownAt = v.AvailableAt
		r.LongLiquidatedAtoms = v.LongLiquidatedAtoms
		r.ShortLiquidatedAtoms = v.ShortLiquidatedAtoms
		r.LiquidationStatus = "NO_MATERIAL_NET_LIQUIDATION"
		delta := v.LongLiquidatedAtoms - v.ShortLiquidatedAtoms
		if delta >= p.MinimumLiquidationAtoms {
			r.LiquidationStatus = "LONG_LIQUIDATION_DOMINANT"
		} else if delta <= -p.MinimumLiquidationAtoms {
			r.LiquidationStatus = "SHORT_LIQUIDATION_DOMINANT"
		}
	}
	pre, a := vals[p.PreAt]
	shock, b := vals[p.ShockAt]
	post, c := vals[p.PostAt]
	if a && b {
		r.InitialMoveKnown = true
		r.InitialMoveTicks = shock - pre
	}
	if b && c {
		r.FollowupMoveKnown = true
		r.FollowupMoveTicks = post - shock
	}
	if !a || !b || r.ObservedReceipts != 1 {
		return r, nil
	}
	r.ImpulseKnownAt = r.ReceiptKnownAt
	if availability[p.PreAt] > r.ImpulseKnownAt {
		r.ImpulseKnownAt = availability[p.PreAt]
	}
	if availability[p.ShockAt] > r.ImpulseKnownAt {
		r.ImpulseKnownAt = availability[p.ShockAt]
	}
	eligible := c && r.ImpulseKnownAt < p.PostAt
	if eligible {
		r.OutcomeKnownAt = availability[p.PostAt]
	}
	if r.LiquidationStatus == "NO_MATERIAL_NET_LIQUIDATION" {
		r.Impulse = "NO_DOMINANT_LIQUIDATION"
		if eligible {
			r.Outcome = "NO_IMPULSE_HYPOTHESIS"
		}
		return r, nil
	}
	sign := int64(1)
	if r.LiquidationStatus == "LONG_LIQUIDATION_DOMINANT" {
		sign = -1
	}
	if sign*r.InitialMoveTicks < p.MinimumPriceMoveTicks {
		r.Impulse = "NO_ALIGNED_PRICE_IMPULSE"
		if eligible {
			r.Outcome = "NO_IMPULSE_HYPOTHESIS"
		}
		return r, nil
	}
	r.Impulse = "ALIGNED_PRICE_IMPULSE"
	if !eligible {
		return r, nil
	}
	follow := sign * r.FollowupMoveTicks
	if follow >= p.MinimumPriceMoveTicks {
		r.Outcome = "IMPULSE_CONTINUED"
	} else if follow <= -p.MinimumPriceMoveTicks {
		if sign*(post-pre) <= 0 {
			r.Outcome = "FULL_PRICE_RECOVERY"
		} else {
			r.Outcome = "PARTIAL_PRICE_RECOVERY"
		}
	} else {
		r.Outcome = "NO_MATERIAL_FOLLOWUP"
	}
	return r, nil
}
