package strategy

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"math"
)

const C203MaxSlots = 4096

type C203Plan struct {
	Scope, Dataset, Version, Instrument, Venue, Source, CostPolicy, Unit, Side              string
	FrozenAt, TriggerAt, Cutoff, Step, EntryTicks, Quantity, DelaySteps, Slots, CostPerUnit int64
}
type C203Quote struct {
	PlanSHA                                                  string
	EventAt, AvailableAt, BidTicks, AskTicks, BidQty, AskQty int64
	Known                                                    bool
}
type C203Arm struct {
	DelaySteps, Expected, Observed, Missing, Late, NotRequired, Pending, PartialEvents, Filled, Remaining, NetAtoms, WorstFillAtoms, FillDrawdownAtoms int64
	Status                                                                                                                                             string
	NetKnown, FailureKnown, ExitFailed                                                                                                                 bool
}
type C203Report struct {
	PlanSHA           string
	Cutoff            int64
	Baseline, Delayed C203Arm
	Source, Execution string
	ActualVerified    bool
}

func C203PlanSHA(p C203Plan) string {
	if p.Scope != "SYNTHETIC_HOLDOUT" || p.Unit != "PRICE_TICKS_QUANTITY_ATOMS" || (p.Side != "LONG" && p.Side != "SHORT") || p.FrozenAt <= 0 || p.TriggerAt <= p.FrozenAt || p.Cutoff < p.FrozenAt || p.Step <= 0 || p.Slots < 1 || p.Slots > C203MaxSlots || p.DelaySteps < 0 || p.DelaySteps >= p.Slots || p.EntryTicks < 1 || p.EntryTicks > 1000000000 || p.Quantity < 1 || p.Quantity > 1000000 || p.CostPerUnit < 0 || p.CostPerUnit > 1000000000 || p.Step > (math.MaxInt64-p.TriggerAt)/p.Slots {
		return ""
	}
	for _, x := range []string{p.Dataset, p.Version, p.Instrument, p.Venue, p.Source, p.CostPolicy} {
		if len(x) < 1 || len(x) > 128 {
			return ""
		}
	}
	p.Cutoff = 0
	b, _ := json.Marshal(p)
	return fmt.Sprintf("%x", sha256.Sum256(b))
}

// C203Evaluate compares frozen zero-delay and delayed synthetic liquidity paths.
// Each eligible step consumes at most its displayed quantity once per independent
// counterfactual arm; cost is caller-frozen all-in round-trip ticks per unit,
// including declared fee/funding/slippage. No order, actual fill, queue priority,
// observed fees or missed residual liquidation is inferred. Incomplete paths
// cannot establish net outcome or exit failure. Fill cashflow drawdown is only
// descriptive along the synthetic partial-fill path, not portfolio drawdown.
func C203Evaluate(p C203Plan, quotes []C203Quote) (C203Report, error) {
	var z C203Report
	h := C203PlanSHA(p)
	if h == "" || len(quotes) > C203MaxSlots {
		return z, fmt.Errorf("invalid protocol")
	}
	by := map[int64]C203Quote{}
	late := map[int64]bool{}
	for _, q := range quotes {
		if q.AvailableAt > p.Cutoff {
			continue
		}
		if q.EventAt > 0 && q.AvailableAt > q.EventAt {
			if q.PlanSHA == h && q.EventAt >= p.TriggerAt && q.EventAt <= p.TriggerAt+(p.Slots-1)*p.Step && (q.EventAt-p.TriggerAt)%p.Step == 0 {
				late[q.EventAt] = true
			}
			continue
		}
		if q.EventAt < p.TriggerAt || q.EventAt > p.TriggerAt+(p.Slots-1)*p.Step || (q.EventAt-p.TriggerAt)%p.Step != 0 || q.PlanSHA != h {
			return z, fmt.Errorf("foreign quote")
		}
		if !q.Known {
			if q.AvailableAt != 0 || q.BidTicks != 0 || q.AskTicks != 0 || q.BidQty != 0 || q.AskQty != 0 {
				return z, fmt.Errorf("invalid missing quote")
			}
			continue
		}
		if _, ok := by[q.EventAt]; ok {
			return z, fmt.Errorf("duplicate timely quote")
		}
		if q.AvailableAt != q.EventAt || q.BidTicks < 1 || q.AskTicks < q.BidTicks || q.AskTicks > 1000000000 || q.BidQty < 0 || q.BidQty > 1000000 || q.AskQty < 0 || q.AskQty > 1000000 {
			return z, fmt.Errorf("invalid timely quote")
		}
		by[q.EventAt] = q
	}
	run := func(delay int64) C203Arm {
		a := C203Arm{DelaySteps: delay, Expected: p.Slots - delay, Remaining: p.Quantity, Status: "PENDING"}
		var peak int64
		haveFill := false
		for i := delay; i < p.Slots; i++ {
			t := p.TriggerAt + i*p.Step
			if a.Remaining == 0 {
				a.NotRequired++
				continue
			}
			if t > p.Cutoff {
				a.Pending++
				continue
			}
			q, ok := by[t]
			if !ok {
				a.Missing++
				if late[t] {
					a.Late++
				}
				continue
			}
			a.Observed++
			if a.Missing > 0 {
				continue
			} // no uncertain path is imputed
			qty, move := q.BidQty, q.BidTicks-p.EntryTicks
			if p.Side == "SHORT" {
				qty, move = q.AskQty, p.EntryTicks-q.AskTicks
			}
			if qty > a.Remaining {
				qty = a.Remaining
			}
			if qty == 0 {
				continue
			}
			fill := (move - p.CostPerUnit) * qty
			a.Filled += qty
			a.Remaining -= qty
			a.NetAtoms += fill
			if a.Remaining > 0 {
				a.PartialEvents++
			}
			if !haveFill || fill < a.WorstFillAtoms {
				a.WorstFillAtoms = fill
			}
			haveFill = true
			if a.NetAtoms > peak {
				peak = a.NetAtoms
			}
			if peak-a.NetAtoms > a.FillDrawdownAtoms {
				a.FillDrawdownAtoms = peak - a.NetAtoms
			}
		}
		if a.Missing > 0 {
			a.Status = "UNKNOWN_INCOMPLETE_PATH"
		} else if a.Remaining == 0 {
			a.Status = "SYNTHETIC_COMPLETE"
			a.NetKnown = true
			a.FailureKnown = true
		} else if p.Cutoff >= p.TriggerAt+(p.Slots-1)*p.Step {
			a.Status = "SYNTHETIC_EXIT_INCOMPLETE"
			a.FailureKnown = true
			a.ExitFailed = true
		}
		if !a.NetKnown {
			a.NetAtoms = 0
			a.WorstFillAtoms = 0
			a.FillDrawdownAtoms = 0
		}
		return a
	}
	return C203Report{PlanSHA: h, Cutoff: p.Cutoff, Baseline: run(0), Delayed: run(p.DelaySteps), Source: "CALLER_SYNTHETIC_UNVERIFIED", Execution: "NO_EXECUTION"}, nil
}
