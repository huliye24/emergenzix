package strategy

import (
	"fmt"
	"math"
	"strings"
)

// C171 is synthetic event-time momentum accounting, not a reconstructed
// named strategy. "Pre" and "post" are retrospective analysis groups;
// pre-window decisions cannot read the later event. All values are integer
// price ticks for one synthetic unit; no price or real net-profit claims.
type C171Plan struct {
	Dataset, Version, Source, Instrument, Venue, Split, Scope, TimeUnit, PriceUnit string
	FrozenAt, Cutoff, SignalLag, EntryLag, Holding                                 int64
	Events                                                                         []C171Event
}
type C171Event struct {
	ID                                                             string
	PublicationAt, EventAvailableAt, PreDecisionAt, PostDecisionAt int64
}
type C171Leg struct {
	EventID, Phase, Dataset, Version, Instrument, Venue, Split, Receipt                                            string
	PreviousObservedAt, PreviousAvailableAt, SignalObservedAt, SignalAvailableAt, EntryAt, ExitAt, FillAvailableAt int64
	PreviousPrice, SignalPrice, EntryPrice, ExitPrice, Fee, Slippage, Funding                                      int64
	Known, Filled                                                                                                  bool
}
type C171Row struct {
	EventID, Phase, Status string
	Direction, NetTicks    int64
}
type C171Summary struct {
	Expected, Known, Missing, Flat, Unfilled, Filled, Loss int
	NetTicks, WorstTradeTicks, RealizedDrawdownTicks       int64
	MetricsKnown                                           bool
}
type C171Report struct {
	Pre, Post                             C171Summary
	CommonPairs, MissingPairs             int
	PairedPreNetTicks, PairedPostNetTicks int64
	PairedMetricsKnown                    bool
	Rows                                  []C171Row
	EconomicStatus                        string
}

func c171Token(s string) bool { return len(s) > 0 && len(s) <= 128 && strings.TrimSpace(s) == s }
func c171Price(p int64) bool  { return p > 0 && p <= 1e9 }
func c171Cost(p int64) bool   { return p >= 0 && p <= 1e9 }

func EvaluateC171(p C171Plan, input []C171Leg) (C171Report, error) {
	var z C171Report
	bad := func() (C171Report, error) { return z, fmt.Errorf("invalid C171 frozen synthetic event evidence") }
	if p.Scope != "SYNTHETIC_ENGINEERING" || p.TimeUnit != "UTC_UNIX_MS" || p.PriceUnit != "INTEGER_PRICE_TICKS" ||
		!c171Token(p.Dataset) || !c171Token(p.Version) || !c171Token(p.Source) || !c171Token(p.Instrument) || !strings.HasPrefix(p.Instrument, "SYNTH-") || !c171Token(p.Venue) || !c171Token(p.Split) ||
		p.FrozenAt <= 0 || p.Cutoff < p.FrozenAt || p.SignalLag <= 0 || p.EntryLag <= 0 || p.Holding <= 0 || p.SignalLag > 86400000 || p.EntryLag > 86400000 || p.Holding > 86400000 ||
		len(p.Events) == 0 || len(p.Events) > 1024 || len(input) > 2*len(p.Events) {
		return bad()
	}
	events := map[string]C171Event{}
	var prevEnd int64
	for _, e := range p.Events {
		if !c171Token(e.ID) || e.PreDecisionAt <= 2*p.SignalLag || e.PreDecisionAt-2*p.SignalLag <= p.FrozenAt || e.PreDecisionAt-2*p.SignalLag <= prevEnd ||
			e.PreDecisionAt > math.MaxInt64-p.EntryLag-p.Holding || e.PreDecisionAt+p.EntryLag+p.Holding >= e.PublicationAt ||
			e.EventAvailableAt < e.PublicationAt || e.PostDecisionAt < p.SignalLag || e.PostDecisionAt-p.SignalLag < e.EventAvailableAt ||
			e.PostDecisionAt > math.MaxInt64-p.EntryLag-p.Holding || e.PostDecisionAt+p.EntryLag+p.Holding > p.Cutoff {
			return bad()
		}
		if _, ok := events[e.ID]; ok {
			return bad()
		}
		events[e.ID] = e
		prevEnd = e.PostDecisionAt + p.EntryLag + p.Holding
	}
	type key struct{ id, phase string }
	by := map[key]C171Leg{}
	receipts := map[string]bool{}
	for _, l := range input {
		if !c171Token(l.EventID) {
			return bad()
		}
		e, ok := events[l.EventID]
		if !ok {
			return bad()
		}
		d := e.PreDecisionAt
		if l.Phase == "POST" {
			d = e.PostDecisionAt
		} else if l.Phase != "PRE" {
			return bad()
		}
		if l.PreviousAvailableAt > d || l.SignalAvailableAt > d || l.FillAvailableAt > p.Cutoff {
			continue
		}
		if l.Dataset != p.Dataset || l.Version != p.Version || l.Instrument != p.Instrument || l.Venue != p.Venue || l.Split != p.Split {
			return bad()
		}
		k := key{l.EventID, l.Phase}
		if !l.Known {
			if l.PreviousObservedAt != 0 || l.PreviousAvailableAt != 0 || l.SignalObservedAt != 0 || l.SignalAvailableAt != 0 || l.EntryAt != 0 || l.ExitAt != 0 || l.FillAvailableAt != 0 || l.Filled || l.Receipt != "" || l.PreviousPrice != 0 || l.SignalPrice != 0 || l.EntryPrice != 0 || l.ExitPrice != 0 || l.Fee != 0 || l.Slippage != 0 || l.Funding != 0 {
				return bad()
			}
		} else {
			if !c171Token(l.Receipt) || l.PreviousObservedAt != d-2*p.SignalLag || l.PreviousAvailableAt < l.PreviousObservedAt || l.SignalObservedAt != d-p.SignalLag || l.SignalAvailableAt < l.SignalObservedAt || !c171Price(l.PreviousPrice) || !c171Price(l.SignalPrice) {
				return bad()
			}
			if l.Filled {
				if l.SignalPrice == l.PreviousPrice || l.EntryAt != d+p.EntryLag || l.ExitAt != l.EntryAt+p.Holding || l.FillAvailableAt < l.ExitAt ||
					!c171Price(l.EntryPrice) || !c171Price(l.ExitPrice) || !c171Cost(l.Fee) || !c171Cost(l.Slippage) || l.Funding < -1e9 || l.Funding > 1e9 {
					return bad()
				}
			} else if l.EntryAt != 0 || l.ExitAt != 0 || l.EntryPrice != 0 || l.ExitPrice != 0 || l.Fee != 0 || l.Slippage != 0 || l.Funding != 0 {
				return bad()
			} else if l.SignalPrice != l.PreviousPrice && l.FillAvailableAt < d+p.EntryLag+p.Holding {
				continue
			} else if l.SignalPrice == l.PreviousPrice && l.FillAvailableAt != 0 {
				return bad()
			}
		}
		// Only structurally valid, timely complete evidence consumes an identity.
		if _, ok := by[k]; ok {
			return bad()
		}
		if l.Known {
			if receipts[l.Receipt] {
				return bad()
			}
			receipts[l.Receipt] = true
		}
		by[k] = l
	}
	r := C171Report{EconomicStatus: "SYNTHETIC_ONLY_REAL_NET_RETURNS_UNKNOWN"}
	var peakPre, peakPost int64
	add := func(s *C171Summary, peak *int64, l C171Leg, exists bool, id, phase string) C171Row {
		q := C171Row{EventID: id, Phase: phase, Status: "UNKNOWN"}
		s.Expected++
		if !exists || !l.Known {
			s.Missing++
			return q
		}
		s.Known++
		if l.SignalPrice == l.PreviousPrice {
			s.Flat++
			q.Status = "FLAT"
			return q
		}
		q.Direction = 1
		if l.SignalPrice < l.PreviousPrice {
			q.Direction = -1
		}
		if !l.Filled {
			s.Unfilled++
			q.Status = "UNFILLED_SYNTHETIC"
			return q
		}
		s.Filled++
		q.Status = "FILLED_SYNTHETIC"
		q.NetTicks = q.Direction*(l.ExitPrice-l.EntryPrice) - l.Fee - l.Slippage - l.Funding
		s.NetTicks += q.NetTicks
		if q.NetTicks < 0 {
			s.Loss++
		}
		if s.Filled == 1 || q.NetTicks < s.WorstTradeTicks {
			s.WorstTradeTicks = q.NetTicks
		}
		if s.NetTicks > *peak {
			*peak = s.NetTicks
		}
		if d := *peak - s.NetTicks; d > s.RealizedDrawdownTicks {
			s.RealizedDrawdownTicks = d
		}
		return q
	}
	for _, e := range p.Events {
		a, oa := by[key{e.ID, "PRE"}]
		b, ob := by[key{e.ID, "POST"}]
		x := add(&r.Pre, &peakPre, a, oa, e.ID, "PRE")
		y := add(&r.Post, &peakPost, b, ob, e.ID, "POST")
		r.Rows = append(r.Rows, x, y)
		if x.Status == "UNKNOWN" || y.Status == "UNKNOWN" {
			r.MissingPairs++
			continue
		}
		r.CommonPairs++
		r.PairedPreNetTicks += x.NetTicks
		r.PairedPostNetTicks += y.NetTicks
	}
	// Partial realized totals remain visible but are not full-cohort performance.
	r.Pre.MetricsKnown = r.Pre.Missing == 0 && r.Pre.Filled > 0
	r.Post.MetricsKnown = r.Post.Missing == 0 && r.Post.Filled > 0
	r.PairedMetricsKnown = r.MissingPairs == 0 && r.Pre.Filled > 0 && r.Post.Filled > 0
	return r, nil
}
