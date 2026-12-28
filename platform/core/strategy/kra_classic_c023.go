package strategy

import (
	"fmt"
	"math"
	"strings"
)

const C023MaxBars = 100000
const C023MaxWindow = 1000
const C023MaxWork = 5000000

// T900x336AroonTrend is a legacy un-timed close-only geometry proxy, not
// validated historical OHLC evidence. It requires a full window, uses the
// latest tied extremum, and reports unknown for unavailable/invalid geometry.
func T900x336AroonTrend(prices []float64, window int) string {
	if window < 2 || window > C023MaxWindow || len(prices) < window || len(prices) > C023MaxBars {
		return "unknown"
	}
	start := len(prices) - window
	hi, lo := start, start
	for i := start; i < len(prices); i++ {
		v := prices[i]
		if math.IsNaN(v) || math.IsInf(v, 0) || v <= 0 {
			return "unknown"
		}
		if v >= prices[hi] {
			hi = i
		}
		if v <= prices[lo] {
			lo = i
		}
	}
	if hi > lo {
		return "up"
	}
	if hi < lo {
		return "down"
	}
	return "sideways"
}

type C023Plan struct {
	Dataset, Version, Source, Market, PriceUnit, TimeUnit, Scope string
	FrozenAt, FirstEnd, Step, Cutoff                             int64
	ExpectedBars, Window                                         int
}
type C023Bar struct {
	Dataset, Version, Source, Market, PriceUnit, TimeUnit, Scope string
	End, AvailableAt                                             int64
	Known                                                        bool
	High, Low                                                    int64 // explicit positive quote ticks
}
type C023Row struct {
	DecisionAt                                   int64
	Status, Direction                            string
	Known                                        bool
	HighAt, LowAt, HighAgeMillis, LowAgeMillis   int64
	UpNumerator, DownNumerator, ScoreDenominator int // exact Aroon-like normalized recency [0,1]
}
type C023Report struct {
	Plan                                                                                                                                 C023Plan
	Status, CostStatus, PerformanceStatus                                                                                                string
	ExpectedBars, VisibleSlots, KnownBars, UnknownBars, NotDueBars, ExpectedDecisions, KnownDecisions, UnknownDecisions, NotDueDecisions int
	Rows                                                                                                                                 []C023Row
	TradingPermitted                                                                                                                     bool
}

func c023ID(s string) bool { return s != "" && len(s) <= 128 && strings.TrimSpace(s) == s }

// C023Audit uses W closed bars including the decision bar. Ages are measured
// in UTC millisecond steps; exact recency score is (W-1-ageBars)/(W-1).
// Latest ties win independently; equal recency is SIDEWAYS (not proof of
// range-bound prices). Every slot must be available by its own close:
// delayed data is conservatively excluded from all windows, never backdated.
// This self-contained synthetic hypothesis is not a verified external
// Aroon specification, performance backtest, or trading signal.
func C023Audit(p C023Plan, bars []C023Bar) (C023Report, error) {
	var z C023Report
	if p.Scope != "SYNTHETIC_ENGINEERING" || p.TimeUnit != "UTC_UNIX_MS" || p.PriceUnit != "QUOTE_TICKS" || !c023ID(p.Dataset) || !c023ID(p.Version) || !c023ID(p.Source) || !c023ID(p.Market) || p.Step <= 0 || p.FirstEnd <= p.Step || p.FrozenAt <= 0 || p.FrozenAt >= p.FirstEnd-p.Step || p.Cutoff < p.FrozenAt || p.ExpectedBars < 1 || p.ExpectedBars > C023MaxBars || p.Window < 2 || p.Window > C023MaxWindow || p.ExpectedBars > C023MaxWork/p.Window || len(bars) > C023MaxBars || int64(p.ExpectedBars-1) > (math.MaxInt64-p.FirstEnd)/p.Step {
		return z, fmt.Errorf("invalid frozen C023 plan")
	}
	r := C023Report{Plan: p, ExpectedBars: p.ExpectedBars, Status: "UNKNOWN_INCOMPLETE", CostStatus: "NOT_EVALUATED_NO_EXECUTION", PerformanceStatus: "UNKNOWN_NO_EXECUTION"}
	if p.ExpectedBars >= p.Window {
		r.ExpectedDecisions = p.ExpectedBars - p.Window + 1
	}
	// The frozen End roster, not input slice position, determines all windows.
	last := p.FirstEnd + int64(p.ExpectedBars-1)*p.Step
	by := make(map[int64]C023Bar)
	for _, b := range bars {
		if b.AvailableAt > p.Cutoff {
			continue
		}
		// Invalid visible routing cannot be assigned to a historical slot.
		if b.End < p.FirstEnd || b.End > last || (b.End-p.FirstEnd)%p.Step != 0 {
			return z, fmt.Errorf("C023 invalid receipt grid")
		}
		if b.End > p.Cutoff {
			if !b.Known {
				continue
			}
			return z, fmt.Errorf("C023 visible receipt precedes future close")
		}
		if b.AvailableAt > b.End {
			continue
		}
		if _, ok := by[b.End]; ok {
			return z, fmt.Errorf("C023 duplicate visible slot")
		}
		by[b.End] = b
	}
	aligned := make([]C023Bar, p.ExpectedBars)
	valid := make([]bool, p.ExpectedBars)
	var hi, lo int
	for i := 0; i < p.ExpectedBars; i++ {
		end := p.FirstEnd + int64(i)*p.Step
		q := C023Row{DecisionAt: end, Status: "AFTER_CUTOFF", Direction: "UNKNOWN"}
		if end > p.Cutoff {
			r.Rows = append(r.Rows, q)
			continue
		}
		r.VisibleSlots++
		q.Status = "MISSING_OR_LATE"
		b, ok := by[end]
		if !ok {
			r.Rows = append(r.Rows, q)
			continue
		}
		same := b.Dataset == p.Dataset && b.Version == p.Version && b.Source == p.Source && b.Market == p.Market && b.PriceUnit == p.PriceUnit && b.TimeUnit == p.TimeUnit && b.Scope == p.Scope
		empty := b.Dataset == "" && b.Version == "" && b.Source == "" && b.Market == "" && b.PriceUnit == "" && b.TimeUnit == "" && b.Scope == ""
		if !b.Known {
			if (!same && !empty) || b.AvailableAt != 0 || b.High != 0 || b.Low != 0 {
				return z, fmt.Errorf("C023 visible missing carries payload")
			}
			r.Rows = append(r.Rows, q)
			continue
		}
		if b.AvailableAt != end || !same || b.Low <= 0 || b.High < b.Low {
			return z, fmt.Errorf("C023 invalid visible bar")
		}
		aligned[i] = b
		valid[i] = true
		r.KnownBars++
		q.Status = "UNKNOWN_WARMUP_OR_GAP"
		if i >= p.Window-1 {
			start := i - p.Window + 1
			complete := true
			hi, lo = start, start
			for j := start; j <= i; j++ {
				if !valid[j] {
					complete = false
					break
				}
				if aligned[j].High >= aligned[hi].High {
					hi = j
				}
				if aligned[j].Low <= aligned[lo].Low {
					lo = j
				}
			}
			if complete {
				q.Known = true
				q.Status = "SYNTHETIC_RECENCY_ONLY"
				q.HighAt = aligned[hi].End
				q.LowAt = aligned[lo].End
				q.HighAgeMillis = int64(i-hi) * p.Step
				q.LowAgeMillis = int64(i-lo) * p.Step
				q.ScoreDenominator = p.Window - 1
				q.UpNumerator = p.Window - 1 - (i - hi)
				q.DownNumerator = p.Window - 1 - (i - lo)
				q.Direction = "SIDEWAYS"
				if hi > lo {
					q.Direction = "UP"
				} else if hi < lo {
					q.Direction = "DOWN"
				}
				r.KnownDecisions++
			}
		}
		r.Rows = append(r.Rows, q)
	}
	r.NotDueBars = r.ExpectedBars - r.VisibleSlots
	r.UnknownBars = r.VisibleSlots - r.KnownBars
	due := 0
	if r.VisibleSlots >= p.Window {
		due = r.VisibleSlots - p.Window + 1
	}
	r.NotDueDecisions = r.ExpectedDecisions - due
	r.UnknownDecisions = due - r.KnownDecisions
	if r.UnknownBars == 0 && r.NotDueBars == 0 && r.ExpectedDecisions > 0 && r.UnknownDecisions == 0 {
		r.Status = "COMPLETE_SYNTHETIC_RECENCY_ONLY"
	}
	return r, nil
}
