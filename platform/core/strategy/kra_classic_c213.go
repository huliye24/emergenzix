package strategy

import (
	"errors"
	"math"
	"strings"
)

const C213Max = 4096

type C213Identity struct{ Scope, Dataset, Version, Instrument, Venue, Source, PriceUnit, QuantityUnit, MoneyUnit, TimeUnit string }
type C213Plan struct {
	Identity                                                               C213Identity
	FrozenAt, Start, Step, Lag, Cutoff, Limit, Quantity, Ahead, CostPerLot int64
	Count                                                                  int
	Side                                                                   string
}
type C213Trade struct {
	Identity                     C213Identity
	At, AvailableAt, Price, Lots int64
	Known                        bool
	Aggressor                    string
}
type C213Mark struct {
	Identity               C213Identity
	At, AvailableAt, Price int64
	Known                  bool
}
type C213Row struct {
	At, DecisionAt, Filled, Remaining, AheadRemaining int64
	Status                                            string
}
type C213Report struct {
	Plan                                                  C213Plan
	Expected, Due, NotDue, Observed, Missing, Late        int
	Rows                                                  []C213Row
	Filled, Remaining, AheadRemaining, NetMark, CostAtoms int64
	FillKnown, MarkKnown, AdverseKnown, AdverseSelection  bool
	Status, Economics                                     string
	TradingPermitted, ActualVerified                      bool
}

func c213token(s string) bool {
	return len(s) > 0 && len(s) <= 128 && strings.TrimSpace(s) == s && !strings.ContainsAny(s, "\x00\r\n\t")
}

// Fixed synthetic FIFO display queue: only caller-supplied opposite-side
// aggressor volume at the exact limit depletes ahead then our abstract lots.
// No cancellations, hidden/price-through fills, orders or actual execution.
// A fixed later mark computes descriptive adverse selection, not realised return.
func C213Audit(p C213Plan, trades []C213Trade, mark C213Mark) (C213Report, error) {
	bad := func() (C213Report, error) { return C213Report{}, errors.New("invalid C213 synthetic queue evidence") }
	id := p.Identity
	if id.Scope != "SYNTHETIC_OFFLINE" || id.PriceUnit != "QUOTE_ATOMS_PER_LOT" || id.QuantityUnit != "LOTS" || id.MoneyUnit != "QUOTE_ATOMS" || id.TimeUnit != "UTC-ms" || !c213token(id.Dataset) || !c213token(id.Version) || !c213token(id.Instrument) || !c213token(id.Venue) || !c213token(id.Source) || p.FrozenAt < 0 || p.Start <= p.FrozenAt || p.Step <= 0 || p.Lag < 0 || p.Lag >= p.Step || p.Cutoff < p.FrozenAt || p.Count < 1 || p.Count > C213Max || len(trades) > 2*C213Max || int64(p.Count) > (math.MaxInt64-p.Start)/p.Step || p.Limit < 1 || p.Limit > 1000000000 || p.Quantity < 1 || p.Quantity > 1000000 || p.Ahead < 0 || p.Ahead > 1000000000 || p.CostPerLot < 0 || p.CostPerLot > 1000000000 || (p.Side != "BUY" && p.Side != "SELL") {
		return bad()
	}
	end := p.Start + int64(p.Count)*p.Step
	if end > math.MaxInt64-p.Lag {
		return bad()
	}
	by := map[int64]C213Trade{}
	late := map[int64]bool{}
	for _, v := range trades {
		if v.AvailableAt > p.Cutoff {
			continue
		}
		if v.At > math.MaxInt64-p.Lag {
			return bad()
		}
		if v.AvailableAt > v.At+p.Lag {
			if v.Identity == id && v.At >= p.Start && v.At < end && (v.At-p.Start)%p.Step == 0 {
				late[v.At] = true
			}
			continue
		}
		if v.At < p.Start || v.At >= end || (v.At-p.Start)%p.Step != 0 || v.Identity != id {
			return bad()
		}
		if !v.Known {
			if v.AvailableAt != 0 || v.Lots != 0 || v.Price != 0 || v.Aggressor != "" {
				return bad()
			}
			continue
		}
		if v.AvailableAt < v.At || v.Lots < 0 || v.Lots > 1000000000 || v.Price < 1 || v.Price > 1000000000 || (v.Aggressor != "BUY" && v.Aggressor != "SELL") {
			return bad()
		}
		if _, ok := by[v.At]; ok {
			return bad()
		}
		by[v.At] = v
	}
	r := C213Report{Plan: p, Expected: p.Count, Remaining: p.Quantity, AheadRemaining: p.Ahead, Status: "PENDING", Economics: "UNKNOWN_ACTUAL_FILL_RETURN_DRAWDOWN"}
	incomplete := false
	for i := 0; i < p.Count; i++ {
		at := p.Start + int64(i)*p.Step
		q := C213Row{At: at, DecisionAt: at + p.Lag, Remaining: r.Remaining, AheadRemaining: r.AheadRemaining, Status: "NOT_DUE"}
		if q.DecisionAt > p.Cutoff {
			r.NotDue++
			r.Rows = append(r.Rows, q)
			continue
		}
		r.Due++
		if r.Remaining == 0 && !incomplete {
			q.Status = "NOT_REQUIRED_FILLED"
			r.Rows = append(r.Rows, q)
			continue
		}
		v, ok := by[at]
		if !ok {
			r.Missing++
			incomplete = true
			q.Status = "MISSING"
			if late[at] {
				r.Late++
				q.Status = "LATE"
			}
			r.Rows = append(r.Rows, q)
			continue
		}
		r.Observed++
		if incomplete {
			q.Status = "UNKNOWN_AFTER_GAP"
			r.Rows = append(r.Rows, q)
			continue
		}
		q.Status = "NO_ELIGIBLE_VOLUME"
		if v.Price == p.Limit && v.Aggressor != p.Side {
			vol := v.Lots
			deplete := vol
			if deplete > r.AheadRemaining {
				deplete = r.AheadRemaining
			}
			r.AheadRemaining -= deplete
			vol -= deplete
			if vol > r.Remaining {
				vol = r.Remaining
			}
			r.Remaining -= vol
			r.Filled += vol
			q.Filled = vol
			q.Status = "QUEUE_DEPLETION"
			if vol > 0 {
				q.Status = "HYPOTHETICAL_FILL"
			}
		}
		q.Remaining = r.Remaining
		q.AheadRemaining = r.AheadRemaining
		r.Rows = append(r.Rows, q)
	}
	if incomplete {
		r.Status = "UNKNOWN_QUEUE_PATH"
	} else if r.Remaining == 0 {
		r.FillKnown = true
		r.Status = "SYNTHETIC_FULL_FILL"
	} else if r.NotDue == 0 {
		r.FillKnown = true
		r.Status = "SYNTHETIC_NO_FILL"
		if r.Filled > 0 {
			r.Status = "SYNTHETIC_PARTIAL_FILL"
		}
	}
	if r.FillKnown {
		r.CostAtoms = r.Filled * p.CostPerLot
	}
	if mark.AvailableAt <= p.Cutoff && mark.AvailableAt <= end+p.Lag && mark.AvailableAt != 0 {
		if !mark.Known || mark.Identity != id || mark.At != end || mark.AvailableAt < end || mark.Price < 1 || mark.Price > 1000000000 {
			return bad()
		}
		if end+p.Lag <= p.Cutoff && r.FillKnown && r.Filled > 0 {
			move := mark.Price - p.Limit
			if p.Side == "SELL" {
				move = -move
			}
			r.MarkKnown = true
			r.AdverseKnown = true
			r.AdverseSelection = move < 0
			r.NetMark = move*r.Filled - r.CostAtoms
		}
	} else if mark.AvailableAt == 0 && (mark.Known || mark.Price != 0) {
		return bad()
	}
	return r, nil
}
