package strategy

import (
	"fmt"
	"math"
	"strings"
)

const C173MaxRows = 4096
const C173MaxDepth = 128

type C173ID struct{ Scope, Dataset, Version, Source, Market, PriceUnit, QuantityUnit, TimeUnit string }
type C173Plan struct {
	Identity                         C173ID
	FrozenAt, FirstEnd, Step, Cutoff int64
	FirstSequence                    uint64
	Count, Depth                     int
}
type C173Level struct{ PriceTick, QuantityLot int64 }
type C173Snapshot struct {
	Identity         C173ID
	End, AvailableAt int64
	Sequence         uint64
	Known, Complete  bool
	Asks, Bids       []C173Level
}
type C173Row struct {
	End                                      int64
	Sequence                                 uint64
	Status                                   string
	Known                                    bool
	AskLots, BidLots, Numerator, Denominator int64
}
type C173Report struct {
	Identity                                   C173ID
	Expected, Due, NotDue, Known, Unknown      int
	Rows                                       []C173Row
	Status, ActualReplayStatus, EconomicStatus string
	TradingPermitted                           bool
}

func c173Token(s string) bool { return s != "" && len(s) <= 128 && strings.TrimSpace(s) == s }

// C173Replay audits complete, caller-declared synthetic snapshots on a
// fixed one-second grid. No event reconstruction, order-flow inference,
// executable depth, or real replay proof. Positive numerator is ASK
// dominance (displayed supply), not realized net capital flow. The exact
// ratio is (ask lots-bid lots)/(ask lots+bid lots).
func C173Replay(p C173Plan, rows []C173Snapshot) (C173Report, error) {
	var z C173Report
	bad := func() (C173Report, error) { return z, fmt.Errorf("invalid C173 synthetic snapshot evidence") }
	id := p.Identity
	if id.Scope != "SYNTHETIC_ENGINEERING" || id.PriceUnit != "PRICE_TICKS" || id.QuantityUnit != "BASE_LOTS" || id.TimeUnit != "UTC_UNIX_MS" || !c173Token(id.Dataset) || !c173Token(id.Version) || !c173Token(id.Source) || !c173Token(id.Market) || p.Step != 1000 || p.FirstEnd <= p.Step || p.FirstEnd%p.Step != 0 || p.FrozenAt <= 0 || p.FrozenAt >= p.FirstEnd-p.Step || p.Cutoff < p.FrozenAt || p.Count < 1 || p.Count > C173MaxRows || p.Depth < 1 || p.Depth > C173MaxDepth || len(rows) > 2*C173MaxRows || p.FirstSequence == 0 || uint64(p.Count-1) > math.MaxUint64-p.FirstSequence || int64(p.Count-1) > (math.MaxInt64-p.FirstEnd)/p.Step {
		return bad()
	}
	last := p.FirstEnd + int64(p.Count-1)*p.Step
	by := map[int64]C173Snapshot{}
	for _, x := range rows {
		if x.AvailableAt > p.Cutoff {
			continue
		}
		if x.End < p.FirstEnd || x.End > last || (x.End-p.FirstEnd)%p.Step != 0 {
			return bad()
		}
		if x.End > p.Cutoff {
			if !x.Known {
				continue
			}
			return bad()
		}
		if x.AvailableAt > x.End {
			continue
		}
		if x.Identity != id || x.Sequence != p.FirstSequence+uint64((x.End-p.FirstEnd)/p.Step) {
			return bad()
		}
		if _, ok := by[x.End]; ok {
			return bad()
		}
		if !x.Known {
			if x.AvailableAt != 0 || x.Complete || len(x.Asks) != 0 || len(x.Bids) != 0 {
				return bad()
			}
		} else if x.AvailableAt != x.End {
			return bad()
		}
		if len(x.Asks) > p.Depth || len(x.Bids) > p.Depth {
			return bad()
		}
		by[x.End] = x
	}
	r := C173Report{Identity: id, Expected: p.Count, Status: "SYNTHETIC_SNAPSHOT_DIAGNOSTIC", ActualReplayStatus: "HOLD_NO_REAL_EVENT_REPLAY", EconomicStatus: "UNKNOWN_NO_EXECUTION"}
	for i := 0; i < p.Count; i++ {
		end := p.FirstEnd + int64(i)*p.Step
		q := C173Row{End: end, Sequence: p.FirstSequence + uint64(i), Status: "NOT_DUE"}
		if end > p.Cutoff {
			r.NotDue++
			r.Rows = append(r.Rows, q)
			continue
		}
		r.Due++
		q.Status = "UNKNOWN_MISSING_OR_INCOMPLETE"
		x, ok := by[end]
		if ok && x.Known {
			sums := [2]int64{}
			for j, levels := range [][]C173Level{x.Asks, x.Bids} {
				var prev int64
				for k, l := range levels {
					if l.PriceTick <= 0 || l.PriceTick > 1e12 || l.QuantityLot <= 0 || l.QuantityLot > 1e12 || (k > 0 && ((j == 0 && l.PriceTick <= prev) || (j == 1 && l.PriceTick >= prev))) {
						return bad()
					}
					sums[j] += l.QuantityLot
					prev = l.PriceTick
				}
			}
			if len(x.Asks) > 0 && len(x.Bids) > 0 && x.Bids[0].PriceTick >= x.Asks[0].PriceTick {
				return bad()
			}
			if x.Complete && sums[0]+sums[1] > 0 {
				q.Known = true
				q.Status = "KNOWN_SYNTHETIC_DISPLAYED_IMBALANCE"
				q.AskLots = sums[0]
				q.BidLots = sums[1]
				q.Numerator = sums[0] - sums[1]
				q.Denominator = sums[0] + sums[1]
				r.Known++
			}
		}
		if !q.Known {
			r.Unknown++
		}
		r.Rows = append(r.Rows, q)
	}
	return r, nil
}
