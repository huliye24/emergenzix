package strategy

import (
	"fmt"
	"math"
	"strings"
)

const C174MaxRows = 4096
const C174MaxValue int64 = 1_000_000_000_000

type C174Identity struct{ Scope, Dataset, Version, Instrument, Venue, Source, PriceUnit, DepthUnit, SequenceUnit string }
type C174Plan struct {
	Identity                                      C174Identity
	FrozenAt, FirstEnd, Step, DecisionLag, Cutoff int64
	Expected                                      int
	DepthDropBP, WideSpreadTicks                  int64
}
type C174Observation struct {
	Identity                                C174Identity
	End, BookAvailableAt, TapeAvailableAt   int64
	BidTicks, AskTicks, BidLots, AskLots    int64
	TradeCount, FirstSequence, LastSequence int64
}
type C174Row struct {
	End, DecisionAt                                                                                           int64
	BookStatus, TapeStatus, BidWithdrawal, AskWithdrawal, SpreadStatus, Continuity, LongConcern, ShortConcern string
}
type C174Report struct {
	Plan                                                                                                                                                        C174Plan
	Expected, BookObserved, BookMissing, BookLate, TapeObserved, TapeMissing, TapeLate                                                                          int
	BidComparisons, AskComparisons, BidWithdrawals, AskWithdrawals, WideSpreads, NoTrades, SequenceGaps, LongConcerns, ShortConcerns, UnknownLong, UnknownShort int
	Rows                                                                                                                                                        []C174Row
	Economics, Costs, Execution, Evidence                                                                                                                       string
	ActualVerified                                                                                                                                              bool
}

func c174Token(s string) bool { return len(s) > 0 && len(s) <= 128 && strings.TrimSpace(s) == s }

// EvaluateC174 is a fixed-horizon synthetic quote/tape evidence diagnostic,
// not an order or exit recommendation. Each stream has a distinct actual
// receipt; post-cutoff content is nonexistent, visible late content is not
// used for decisions. Spread is a fixed absolute integer threshold, depth
// change is relative to the preceding contiguous known book, sequence gaps
// assume a synthetic consecutive trade-ID contract.
func EvaluateC174(p C174Plan, records []C174Observation) (C174Report, error) {
	var z C174Report
	id := p.Identity
	if id.Scope != "SYNTHETIC_HOLDOUT" || id.PriceUnit != "PRICE_TICKS" || id.DepthUnit != "TOP_LEVEL_LOTS" || id.SequenceUnit != "SYNTHETIC_CONSECUTIVE_TRADE_ID" || !c174Token(id.Dataset) || !c174Token(id.Version) || !c174Token(id.Instrument) || !c174Token(id.Venue) || !c174Token(id.Source) || p.Expected < 1 || p.Expected > C174MaxRows || len(records) > C174MaxRows || p.Step <= 0 || p.FirstEnd < p.Step || p.FirstEnd%p.Step != 0 || p.FrozenAt < 0 || p.FrozenAt > p.FirstEnd-p.Step || p.DecisionLag < 0 || p.DecisionLag >= p.Step || p.DepthDropBP < 1 || p.DepthDropBP > 10000 || p.WideSpreadTicks < 1 || p.WideSpreadTicks > C174MaxValue {
		return z, fmt.Errorf("invalid frozen C174 protocol")
	}
	if int64(p.Expected-1) > (math.MaxInt64-p.FirstEnd)/p.Step {
		return z, fmt.Errorf("grid overflow")
	}
	last := p.FirstEnd + int64(p.Expected-1)*p.Step
	if p.DecisionLag > math.MaxInt64-last || p.Cutoff < last+p.DecisionLag {
		return z, fmt.Errorf("invalid cutoff")
	}
	books, tapes := map[int64]C174Observation{}, map[int64]C174Observation{}
	for _, v := range records {
		book := v.BookAvailableAt != 0 && v.BookAvailableAt <= p.Cutoff
		tape := v.TapeAvailableAt != 0 && v.TapeAvailableAt <= p.Cutoff
		if !book && !tape {
			continue
		}
		if v.Identity != id || v.End < p.FirstEnd || v.End > last || (v.End-p.FirstEnd)%p.Step != 0 {
			return z, fmt.Errorf("invalid visible identity or grid")
		}
		if book {
			if _, ok := books[v.End]; ok || v.BookAvailableAt < v.End {
				return z, fmt.Errorf("duplicate or impossible book receipt")
			}
			books[v.End] = v
		}
		if tape {
			if _, ok := tapes[v.End]; ok || v.TapeAvailableAt < v.End {
				return z, fmt.Errorf("duplicate or impossible tape receipt")
			}
			tapes[v.End] = v
		}
	}
	r := C174Report{Plan: p, Expected: p.Expected, Economics: "UNKNOWN_NO_EXIT_OR_FILL_OUTCOME", Costs: "UNKNOWN_FEE_FUNDING_SLIPPAGE", Execution: "NO_EXECUTION", Evidence: "UNVERIFIED_SYNTHETIC_ONLY"}
	prevBook := false
	prevBid, prevAsk, lastSequence := int64(0), int64(0), int64(0)
	compare := func(previous, current int64) string {
		if previous == 0 {
			return "UNKNOWN_BASE_ZERO"
		}
		if previous > current && (previous-current)*10000 >= previous*p.DepthDropBP {
			return "WITHDRAWAL"
		}
		return "NO_WITHDRAWAL"
	}
	for i := 0; i < p.Expected; i++ {
		end := p.FirstEnd + int64(i)*p.Step
		decision := end + p.DecisionLag
		q := C174Row{End: end, DecisionAt: decision, BookStatus: "MISSING", TapeStatus: "MISSING", BidWithdrawal: "UNKNOWN", AskWithdrawal: "UNKNOWN", SpreadStatus: "UNKNOWN", Continuity: "UNKNOWN", LongConcern: "UNKNOWN", ShortConcern: "UNKNOWN"}
		b, ok := books[end]
		if !ok {
			r.BookMissing++
			prevBook = false
		} else if b.BookAvailableAt > decision {
			r.BookLate++
			q.BookStatus = "LATE"
			prevBook = false
		} else {
			if b.BidTicks <= 0 || b.AskTicks <= b.BidTicks || b.AskTicks > C174MaxValue || b.BidLots < 0 || b.BidLots > C174MaxValue || b.AskLots < 0 || b.AskLots > C174MaxValue {
				return z, fmt.Errorf("invalid book")
			}
			r.BookObserved++
			q.BookStatus = "OBSERVED"
			if b.AskTicks-b.BidTicks >= p.WideSpreadTicks {
				q.SpreadStatus = "WIDE"
				r.WideSpreads++
			} else {
				q.SpreadStatus = "NARROW"
			}
			if prevBook {
				q.BidWithdrawal = compare(prevBid, b.BidLots)
				q.AskWithdrawal = compare(prevAsk, b.AskLots)
				if prevBid > 0 {
					r.BidComparisons++
				}
				if prevAsk > 0 {
					r.AskComparisons++
				}
				if q.BidWithdrawal == "WITHDRAWAL" {
					r.BidWithdrawals++
				}
				if q.AskWithdrawal == "WITHDRAWAL" {
					r.AskWithdrawals++
				}
			}
			prevBook = true
			prevBid = b.BidLots
			prevAsk = b.AskLots
		}
		t, ok := tapes[end]
		if !ok {
			r.TapeMissing++
			lastSequence = 0
		} else if t.TapeAvailableAt > decision {
			r.TapeLate++
			q.TapeStatus = "LATE"
			lastSequence = 0
		} else {
			if t.TradeCount < 0 || t.TradeCount > C174MaxValue || t.FirstSequence < 0 || t.LastSequence > C174MaxValue {
				return z, fmt.Errorf("invalid tape")
			}
			r.TapeObserved++
			q.TapeStatus = "OBSERVED"
			if t.TradeCount == 0 {
				if t.FirstSequence != 0 || t.LastSequence != 0 {
					return z, fmt.Errorf("empty tape with sequence")
				}
				q.Continuity = "NO_TRADES"
				r.NoTrades++
			} else {
				if t.FirstSequence <= 0 || t.LastSequence < t.FirstSequence || t.TradeCount > t.LastSequence-t.FirstSequence+1 || lastSequence > 0 && t.FirstSequence <= lastSequence {
					return z, fmt.Errorf("invalid tape sequence")
				}
				if t.TradeCount < t.LastSequence-t.FirstSequence+1 || lastSequence > 0 && t.FirstSequence > lastSequence+1 {
					q.Continuity = "SEQUENCE_GAP"
					r.SequenceGaps++
				} else if lastSequence == 0 {
					q.Continuity = "UNKNOWN_PREDECESSOR"
				} else {
					q.Continuity = "CONTIGUOUS"
				}
				lastSequence = t.LastSequence
			}
		}
		concern := func(depth string) string {
			if depth == "WITHDRAWAL" || q.SpreadStatus == "WIDE" || q.Continuity == "NO_TRADES" || q.Continuity == "SEQUENCE_GAP" {
				return "LIQUIDITY_CONCERN"
			}
			if depth == "NO_WITHDRAWAL" && q.SpreadStatus == "NARROW" && q.Continuity == "CONTIGUOUS" {
				return "NO_OBSERVED_CONCERN"
			}
			return "UNKNOWN"
		}
		q.LongConcern = concern(q.BidWithdrawal)
		q.ShortConcern = concern(q.AskWithdrawal)
		if q.LongConcern == "LIQUIDITY_CONCERN" {
			r.LongConcerns++
		} else if q.LongConcern == "UNKNOWN" {
			r.UnknownLong++
		}
		if q.ShortConcern == "LIQUIDITY_CONCERN" {
			r.ShortConcerns++
		} else if q.ShortConcern == "UNKNOWN" {
			r.UnknownShort++
		}
		r.Rows = append(r.Rows, q)
	}
	return r, nil
}
