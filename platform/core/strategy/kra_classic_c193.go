package strategy

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"math"
)

const C193MaxCases = 4096

type C193Case struct {
	ID                   string
	EntryAt              int64
	Side                 string
	EntryTicks, Quantity int64
}
type C193Plan struct {
	Scope, Dataset, Version, Instrument, Venue, Source, CostPolicy, Unit string
	FrozenAt, Cutoff, ReviewLag, BaselineLag, MinNetPerUnit, CostPerUnit int64
	Cases                                                                []C193Case
}
type C193Quote struct {
	PlanSHA, ID, Arm                                         string
	EventAt, AvailableAt, BidTicks, AskTicks, BidQty, AskQty int64
	Known                                                    bool
}
type C193Row struct {
	ID, ReviewStatus, BaselineStatus, Hypothesis string
	ReviewAt, BaselineAt, ReviewNet, BaselineNet int64
	ReviewKnown, BaselineKnown                   bool
}
type C193Report struct {
	PlanSHA, Source, Execution, Economics                                                                     string
	Cutoff                                                                                                    int64
	Expected, ReviewKnown, BaselineKnown, PairedKnown, Confirmed, NotConfirmed, Pending, Unknown, NoLiquidity int
	Rows                                                                                                      []C193Row
	ActualVerified                                                                                            bool
}

func C193PlanSHA(p C193Plan) string {
	if p.Scope != "SYNTHETIC_HOLDOUT" || p.Unit != "PRICE_TICKS_QUANTITY_ATOMS" || p.FrozenAt <= 0 || p.Cutoff < p.FrozenAt || p.ReviewLag <= 0 || p.BaselineLag <= p.ReviewLag || p.MinNetPerUnit < 0 || p.MinNetPerUnit > 1000000000 || p.CostPerUnit < 0 || p.CostPerUnit > 1000000000 || len(p.Cases) < 1 || len(p.Cases) > C193MaxCases {
		return ""
	}
	for _, x := range []string{p.Dataset, p.Version, p.Instrument, p.Venue, p.Source, p.CostPolicy} {
		if len(x) < 1 || len(x) > 128 {
			return ""
		}
	}
	seen := map[string]bool{}
	for _, c := range p.Cases {
		if len(c.ID) < 1 || len(c.ID) > 128 || seen[c.ID] || c.EntryAt <= p.FrozenAt || c.EntryAt > math.MaxInt64-p.BaselineLag || (c.Side != "LONG" && c.Side != "SHORT") || c.EntryTicks < 1 || c.EntryTicks > 1000000000 || c.Quantity < 1 || c.Quantity > 1000000 {
			return ""
		}
		seen[c.ID] = true
	}
	p.Cutoff = 0
	b, _ := json.Marshal(p)
	return fmt.Sprintf("%x", sha256.Sum256(b))
}

// Evaluate a frozen single review deadline, not an optimized intrawindow
// threshold. Quantity and entry are frozen synthetic assertions. Only a timely
// full-size executable-side book quote establishes hypothetical all-in net
// ticks; cost is caller-declared round-trip per-unit fee/funding/slippage.
// Baseline is an independent fixed later mark, never used to decide review.
// Below threshold suggests a synthetic early-exit hypothesis; no orders/fills,
// realized returns, drawdown or portfolio left tail are inferred from marks.
func C193Evaluate(p C193Plan, quotes []C193Quote) (C193Report, error) {
	var z C193Report
	h := C193PlanSHA(p)
	if h == "" || len(quotes) > 2*C193MaxCases {
		return z, fmt.Errorf("invalid protocol")
	}
	cases := map[string]C193Case{}
	for _, c := range p.Cases {
		cases[c.ID] = c
	}
	type key struct{ id, arm string }
	by := map[key]C193Quote{}
	late := map[key]bool{}
	type quoteTuple struct{ Bid, Ask, BidQty, AskQty int64 }
	world := map[int64]quoteTuple{}
	for _, q := range quotes {
		if q.AvailableAt > p.Cutoff {
			continue
		}
		if q.EventAt > 0 && q.AvailableAt > q.EventAt {
			if q.PlanSHA == h && (q.Arm == "REVIEW" || q.Arm == "BASELINE") && len(q.ID) <= 128 {
				if c, ok := cases[q.ID]; ok {
					at := c.EntryAt + p.ReviewLag
					if q.Arm == "BASELINE" {
						at = c.EntryAt + p.BaselineLag
					}
					if q.EventAt == at {
						late[key{q.ID, q.Arm}] = true
					}
				}
			}
			continue
		}
		// Bound timely receipt IDs before hashing them for the case lookup.
		if len(q.ID) < 1 || len(q.ID) > 128 {
			return z, fmt.Errorf("foreign quote")
		}
		c, ok := cases[q.ID]
		if !ok || q.PlanSHA != h || (q.Arm != "REVIEW" && q.Arm != "BASELINE") {
			return z, fmt.Errorf("foreign quote")
		}
		at := c.EntryAt + p.ReviewLag
		if q.Arm == "BASELINE" {
			at = c.EntryAt + p.BaselineLag
		}
		if q.EventAt != at {
			return z, fmt.Errorf("misaligned quote")
		}
		k := key{q.ID, q.Arm}
		if !q.Known {
			if q.AvailableAt != 0 || q.BidTicks != 0 || q.AskTicks != 0 || q.BidQty != 0 || q.AskQty != 0 {
				return z, fmt.Errorf("invalid unknown receipt")
			}
			continue
		}
		if _, ok := by[k]; ok {
			return z, fmt.Errorf("duplicate timely quote")
		}
		if q.AvailableAt != at || q.BidTicks < 1 || q.AskTicks < q.BidTicks || q.AskTicks > 1000000000 || q.BidQty < 0 || q.BidQty > 1000000 || q.AskQty < 0 || q.AskQty > 1000000 {
			return z, fmt.Errorf("invalid timely quote")
		}
		tuple := quoteTuple{q.BidTicks, q.AskTicks, q.BidQty, q.AskQty}
		if old, ok := world[at]; ok && old != tuple {
			return z, fmt.Errorf("conflicting same-world timely quote")
		}
		world[at] = tuple
		by[k] = q
	}
	r := C193Report{PlanSHA: h, Cutoff: p.Cutoff, Expected: len(p.Cases), Source: "CALLER_SYNTHETIC_UNVERIFIED", Execution: "NO_EXECUTION", Economics: "NO_REALIZED_RETURNS_DRAWDOWN_OR_LEFT_TAIL"}
	for _, c := range p.Cases {
		a := C193Row{ID: c.ID, ReviewAt: c.EntryAt + p.ReviewLag, BaselineAt: c.EntryAt + p.BaselineLag, Hypothesis: "UNKNOWN"}
		mark := func(arm string, at int64) (string, int64, bool) {
			if at > p.Cutoff {
				return "PENDING", 0, false
			}
			k := key{c.ID, arm}
			q, ok := by[k]
			if !ok {
				if late[k] {
					return "UNKNOWN_LATE", 0, false
				}
				return "UNKNOWN_MISSING", 0, false
			}
			qty, move := q.BidQty, q.BidTicks-c.EntryTicks
			if c.Side == "SHORT" {
				qty, move = q.AskQty, c.EntryTicks-q.AskTicks
			}
			if qty < c.Quantity {
				return "INSUFFICIENT_DISPLAYED_QUANTITY", 0, false
			}
			return "HYPOTHETICAL_NET_MARK", (move - p.CostPerUnit) * c.Quantity, true
		}
		a.ReviewStatus, a.ReviewNet, a.ReviewKnown = mark("REVIEW", a.ReviewAt)
		a.BaselineStatus, a.BaselineNet, a.BaselineKnown = mark("BASELINE", a.BaselineAt)
		if a.ReviewKnown {
			r.ReviewKnown++
			if a.ReviewNet >= p.MinNetPerUnit*c.Quantity {
				r.Confirmed++
				a.Hypothesis = "CONFIRMED_AT_DEADLINE"
			} else {
				r.NotConfirmed++
				a.Hypothesis = "NOT_CONFIRMED_EARLY_EXIT_HYPOTHESIS"
			}
		} else if a.ReviewStatus == "PENDING" {
			r.Pending++
			a.Hypothesis = "PENDING"
		} else {
			r.Unknown++
			if a.ReviewStatus == "INSUFFICIENT_DISPLAYED_QUANTITY" {
				r.NoLiquidity++
			}
		}
		if a.BaselineKnown {
			r.BaselineKnown++
		}
		if a.ReviewKnown && a.BaselineKnown {
			r.PairedKnown++
		}
		r.Rows = append(r.Rows, a)
	}
	return r, nil
}
