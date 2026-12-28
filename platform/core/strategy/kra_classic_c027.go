package strategy

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"github.com/huliye24/emergenzix/platform/core/domain"
	"math"
	"math/big"
	"sort"
	"unicode/utf8"
)

type T900x341C027Result struct {
	VWAP, LastClose, Deviation float64
	Signal, Status             string
	N                          int
}

// Bar typical prices cannot identify executed quote turnover. The legacy
// OHLC-only interface deliberately abstains rather than fabricate VWAP.
func T900x341C027VWAPDeviation(bars []domain.Bar, threshold float64) (T900x341C027Result, error) {
	r := T900x341C027Result{Status: "UNKNOWN"}
	if len(bars) < 1 || len(bars) > 100000 || threshold < 0 || math.IsNaN(threshold) || math.IsInf(threshold, 0) {
		return r, fmt.Errorf("invalid inputs")
	}
	for _, b := range bars {
		for _, v := range []float64{b.High, b.Low, b.Close, b.Volume} {
			if math.IsNaN(v) || math.IsInf(v, 0) {
				return r, fmt.Errorf("invalid bar")
			}
		}
		if b.Low <= 0 || b.High < b.Low || b.Close < b.Low || b.Close > b.High || b.Volume < 0 {
			return r, fmt.Errorf("invalid bar")
		}
	}
	r.N = len(bars)
	r.Status = "UNKNOWN_TURNOVER_REQUIRED"
	return r, nil
}

type C027Plan struct {
	Scope, Dataset, Version, Source, Instrument, Venue, Unit string
	FrozenAt, Start, Step, Cutoff, ThresholdPPM              int64
	Count, HorizonSlots                                      int
}
type C027Receipt struct {
	PlanSHA                                                string
	Slot                                                   int
	EventAt, AvailableAt, Volume, QuoteTurnover, MarkTicks int64
}
type C027Row struct {
	Slot                                         int
	At                                           int64
	Status, Hypothesis, Outcome                  string
	VWAPNum, VWAPDen, DeviationNum, DeviationDen int64
	VWAPKnown, OutcomeKnown                      bool
}
type C027Report struct {
	PlanSHA, Source, Economics                                                                                                                                        string
	Expected, KnownDecisions, UnknownDecisions, PendingDecisions, Long, Short, Flat, OutcomeExpected, OutcomeKnown, OutcomePending, OutcomeMissing, Toward, NotToward int
	Rows                                                                                                                                                              []C027Row
	ActualVerified                                                                                                                                                    bool
}

func C027PlanSHA(p C027Plan) string {
	if p.Scope != "SYNTHETIC_HOLDOUT" || p.Unit != "PRICE_TICKS_QUANTITY_ATOMS_QUOTE_TURNOVER" || p.FrozenAt <= 0 || p.Start <= p.FrozenAt || p.Step <= 0 || p.Cutoff < p.FrozenAt || p.Count < 2 || p.Count > 4096 || p.HorizonSlots < 1 || p.HorizonSlots >= p.Count || p.Step > (math.MaxInt64-p.Start)/int64(p.Count-1) || p.ThresholdPPM < 0 || p.ThresholdPPM > 1000000 {
		return ""
	}
	for _, s := range []string{p.Dataset, p.Version, p.Source, p.Instrument, p.Venue} {
		if len(s) < 1 || len(s) > 128 || !utf8.ValidString(s) {
			return ""
		}
	}
	p.Cutoff = 0
	b, e := json.Marshal(p)
	if e != nil {
		return ""
	}
	return fmt.Sprintf("%x", sha256.Sum256(b))
}

// C027Evaluate uses explicitly supplied synthetic aggregate base volume and
// quote turnover, never OHLC typical-price proxies or C019 execution fills.
// At a frozen decision time, every prefix slot must be known at that time;
// late data may enter subsequent prefixes but cannot revise prior decisions.
// Mark deviation is compared exactly to the frozen threshold. For a nonflat
// hypothesis only, a later scheduled mark measures absolute distance to the
// original fixed VWAP anchor. This is a diagnostic, not an executable return.
func C027Evaluate(p C027Plan, receipts []C027Receipt) (C027Report, error) {
	var z C027Report
	h := C027PlanSHA(p)
	if h == "" || len(receipts) > 2*p.Count {
		return z, fmt.Errorf("invalid protocol")
	}
	by := make([]*C027Receipt, p.Count)
	ordered := make([]C027Receipt, 0, p.Count)
	for _, r := range receipts {
		if r.AvailableAt > p.Cutoff {
			continue
		}
		if r.PlanSHA != h || r.Slot < 0 || r.Slot >= p.Count || r.EventAt != p.Start+int64(r.Slot)*p.Step || r.AvailableAt < r.EventAt || r.Volume < 0 || r.Volume > 1000000 || r.MarkTicks < 1 || r.MarkTicks > 1000000000 || r.QuoteTurnover < r.Volume || r.QuoteTurnover > r.Volume*1000000000 || by[r.Slot] != nil {
			return z, fmt.Errorf("invalid receipt")
		}
		copy := r
		by[r.Slot] = &copy
		ordered = append(ordered, r)
	}
	sort.Slice(ordered, func(i, j int) bool {
		if ordered[i].AvailableAt == ordered[j].AvailableAt {
			return ordered[i].Slot < ordered[j].Slot
		}
		return ordered[i].AvailableAt < ordered[j].AvailableAt
	})
	r := C027Report{PlanSHA: h, Source: "CALLER_SYNTHETIC_UNVERIFIED", Economics: "FIXED_ANCHOR_DISTANCE_ONLY_NO_EXECUTION_COST_OR_REALIZED_RETURN", Expected: p.Count - p.HorizonSlots}
	var volume, turnover int64
	idx := 0
	abs := func(v int64) int64 {
		if v < 0 {
			return -v
		}
		return v
	}
	for i := 0; i < p.Count-p.HorizonSlots; i++ {
		at := p.Start + int64(i)*p.Step
		row := C027Row{Slot: i, At: at, Status: "UNKNOWN", Hypothesis: "UNKNOWN", Outcome: "NOT_ELIGIBLE"}
		if at > p.Cutoff {
			row.Status = "PENDING"
			r.PendingDecisions++
			r.Rows = append(r.Rows, row)
			continue
		}
		for idx < len(ordered) && ordered[idx].AvailableAt <= at {
			v := ordered[idx]
			volume += v.Volume
			turnover += v.QuoteTurnover
			idx++
		}
		if idx != i+1 || volume == 0 || by[i] == nil || by[i].AvailableAt > at {
			r.UnknownDecisions++
			r.Rows = append(r.Rows, row)
			continue
		}
		row.VWAPKnown = true
		row.Status = "KNOWN"
		row.VWAPNum = turnover
		row.VWAPDen = volume
		row.DeviationNum = by[i].MarkTicks*volume - turnover
		row.DeviationDen = turnover
		r.KnownDecisions++
		dev := new(big.Rat).SetFrac64(row.DeviationNum, row.DeviationDen)
		threshold := new(big.Rat).SetFrac64(p.ThresholdPPM, 1000000)
		if dev.Cmp(threshold) > 0 {
			row.Hypothesis = "SHORT_REVERSION_HYPOTHESIS"
			r.Short++
		} else if dev.Cmp(new(big.Rat).Neg(threshold)) < 0 {
			row.Hypothesis = "LONG_REVERSION_HYPOTHESIS"
			r.Long++
		} else {
			row.Hypothesis = "FLAT"
			r.Flat++
		}
		if row.Hypothesis != "FLAT" {
			r.OutcomeExpected++
			j := i + p.HorizonSlots
			end := p.Start + int64(j)*p.Step
			if end > p.Cutoff {
				r.OutcomePending++
				row.Outcome = "PENDING"
			} else if by[j] == nil {
				r.OutcomeMissing++
				row.Outcome = "UNKNOWN_MISSING"
			} else {
				row.OutcomeKnown = true
				r.OutcomeKnown++
				after := by[j].MarkTicks*volume - turnover
				if abs(after) < abs(row.DeviationNum) {
					row.Outcome = "TOWARD_FIXED_ANCHOR"
					r.Toward++
				} else {
					row.Outcome = "NOT_TOWARD_FIXED_ANCHOR"
					r.NotToward++
				}
			}
		}
		r.Rows = append(r.Rows, row)
	}
	return r, nil
}
