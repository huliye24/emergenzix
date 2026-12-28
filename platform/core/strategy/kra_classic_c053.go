package strategy

import (
	"fmt"
	"math"
	"strings"
)

const C053MaxRows = 8192
const C053MaxPrice int64 = 1_000_000_000_000

// Legacy ordinal helper is only a causal adjacent-move reversal count,
// not a canonical Elliott count, causal price receipt or trade rule.
// Valid positive finite series are prefix-invariant; malformed series fail closed.
func T900x367DetectWaves(prices []float64) []int {
	if len(prices) == 0 || len(prices) > C053MaxRows {
		return nil
	}
	for _, p := range prices {
		if p <= 0 || math.IsNaN(p) || math.IsInf(p, 0) {
			return nil
		}
	}
	out := make([]int, len(prices))
	out[0] = 1
	wave, trend := 1, 0
	for i := 1; i < len(prices); i++ {
		direction := 0
		if prices[i] > prices[i-1] {
			direction = 1
		} else if prices[i] < prices[i-1] {
			direction = -1
		}
		if direction != 0 {
			if trend != 0 && direction != trend {
				wave++
			}
			trend = direction
		}
		out[i] = wave
	}
	return out
}
func T900x367ValidateWaves(waves []int) (int, error) {
	if len(waves) == 0 || len(waves) > C053MaxRows || waves[0] != 1 {
		return 0, fmt.Errorf("invalid wave numbering")
	}
	for i := 1; i < len(waves); i++ {
		if waves[i] < waves[i-1] || waves[i] > waves[i-1]+1 {
			return 0, fmt.Errorf("invalid wave numbering")
		}
	}
	return waves[len(waves)-1], nil
}

// C053 is an explicitly synthetic, causal two-threshold swing hypothesis.
// The thresholds are preregistered integer price ticks, not calibrated
// Elliott rules. They independently track extremes and confirm reversals
// at the current receipt, never backdating an earlier extreme or label.
type C053Identity struct{ Scope, Dataset, Version, Instrument, Venue, Source, PriceUnit string }
type C053Plan struct {
	Identity                                      C053Identity
	FrozenAt, FirstEnd, Step, DecisionLag, Cutoff int64
	Expected                                      int
	FastTicks, SlowTicks                          int64
}
type C053Point struct {
	Identity         C053Identity
	End, AvailableAt int64
	Known            bool
	PriceTicks       int64
}
type C053Hypothesis struct {
	Threshold         int64
	Status, Direction string
	Wave              int   // zero until initial direction is confirmed
	ExtremeTicks      int64 // current running extreme, never a retroactive pivot timestamp
}
type C053Row struct {
	End, DecisionAt int64
	Status          string
	Fast, Slow      C053Hypothesis
}
type C053Report struct {
	Identity                                                                       C053Identity
	FrozenAt, FirstEnd, Step, DecisionLag, Cutoff, FastTicks, SlowTicks            int64
	Expected, Observed, Missing, Late, PathUnknown, Ambiguous, Agreed, Unconfirmed int
	Rows                                                                           []C053Row
	EconomicStatus, CostStatus, SourceStatus                                       string
	ActualVerified                                                                 bool
}

func c053Token(s string) bool { return len(s) > 0 && len(s) <= 128 && strings.TrimSpace(s) == s }

type c053State struct {
	threshold, anchor, extreme int64
	direction, wave            int
	initialized                bool
}

func (s *c053State) advance(price int64) C053Hypothesis {
	if !s.initialized {
		s.anchor = price
		s.extreme = price
		s.initialized = true
	}
	if s.direction == 0 {
		if price-s.anchor >= s.threshold {
			s.direction = 1
			s.wave = 1
			s.extreme = price
		} else if s.anchor-price >= s.threshold {
			s.direction = -1
			s.wave = 1
			s.extreme = price
		}
	} else if s.direction > 0 {
		if price > s.extreme {
			s.extreme = price
		} else if s.extreme-price >= s.threshold {
			s.direction = -1
			s.wave++
			s.extreme = price
		}
	} else {
		if price < s.extreme {
			s.extreme = price
		} else if price-s.extreme >= s.threshold {
			s.direction = 1
			s.wave++
			s.extreme = price
		}
	}
	h := C053Hypothesis{Threshold: s.threshold, Status: "UNCONFIRMED", Direction: "UNKNOWN"}
	if s.direction != 0 {
		h.Status = "CONFIRMED_AT_CURRENT_RECEIPT"
		h.Wave = s.wave
		h.ExtremeTicks = s.extreme
		if s.direction > 0 {
			h.Direction = "UP"
		} else {
			h.Direction = "DOWN"
		}
	}
	return h
}
func c053Unknown(threshold int64) C053Hypothesis {
	return C053Hypothesis{Threshold: threshold, Status: "UNKNOWN", Direction: "UNKNOWN"}
}

// EvaluateC053 retains both hypotheses even if they disagree. Agreement is
// not proof of empirical Elliott structure; ambiguity and absence of
// confirmation are explicit, and missing/late data permanently break the
// recursive path. No orders, execution, costs, or return estimates.
func EvaluateC053(p C053Plan, points []C053Point) (C053Report, error) {
	var z C053Report
	id := p.Identity
	if id.Scope != "SYNTHETIC" || id.PriceUnit != "INTEGER_PRICE_TICKS" || !c053Token(id.Dataset) || !c053Token(id.Version) || !c053Token(id.Instrument) || !c053Token(id.Venue) || !c053Token(id.Source) || p.FrozenAt < 0 || p.Step <= 0 || p.FirstEnd < p.Step || p.FirstEnd%p.Step != 0 || p.FrozenAt > p.FirstEnd-p.Step || p.Expected < 1 || p.Expected > C053MaxRows || len(points) > C053MaxRows || p.DecisionLag < 0 || p.DecisionLag >= p.Step || p.FastTicks <= 0 || p.SlowTicks <= p.FastTicks || p.SlowTicks > C053MaxPrice {
		return z, fmt.Errorf("invalid frozen C053 protocol")
	}
	if int64(p.Expected-1) > (math.MaxInt64-p.FirstEnd)/p.Step {
		return z, fmt.Errorf("event overflow")
	}
	last := p.FirstEnd + int64(p.Expected-1)*p.Step
	if p.DecisionLag > math.MaxInt64-last || p.Cutoff < last+p.DecisionLag {
		return z, fmt.Errorf("invalid cutoff")
	}
	index := map[int64]C053Point{}
	for _, v := range points {
		// A receipt not yet visible at the report cutoff cannot contribute
		// identity, price, duplicate detection or even evidence of lateness.
		if v.AvailableAt > p.Cutoff {
			continue
		}
		if v.Identity != id || v.End < p.FirstEnd || v.End > last || (v.End-p.FirstEnd)%p.Step != 0 {
			return z, fmt.Errorf("invalid identity or grid")
		}
		if _, exists := index[v.End]; exists {
			return z, fmt.Errorf("duplicate observation")
		}
		if !v.Known {
			if v.PriceTicks != 0 || v.AvailableAt != 0 {
				return z, fmt.Errorf("missing point carries payload")
			}
		} else if v.AvailableAt < v.End {
			return z, fmt.Errorf("invalid availability")
		}
		index[v.End] = v
	}
	out := C053Report{Identity: id, FrozenAt: p.FrozenAt, FirstEnd: p.FirstEnd, Step: p.Step, DecisionLag: p.DecisionLag, Cutoff: p.Cutoff, FastTicks: p.FastTicks, SlowTicks: p.SlowTicks, Expected: p.Expected, EconomicStatus: "UNKNOWN_NO_EXECUTION_OR_REALIZED_OUTCOME", CostStatus: "UNKNOWN_FEE_FUNDING_SLIPPAGE", SourceStatus: "UNVERIFIED_SYNTHETIC_HYPOTHESIS"}
	fast, slow := c053State{threshold: p.FastTicks}, c053State{threshold: p.SlowTicks}
	pathKnown := true
	for i := 0; i < p.Expected; i++ {
		end := p.FirstEnd + int64(i)*p.Step
		decision := end + p.DecisionLag
		row := C053Row{End: end, DecisionAt: decision, Fast: c053Unknown(p.FastTicks), Slow: c053Unknown(p.SlowTicks)}
		v, ok := index[end]
		switch {
		case !ok || !v.Known:
			row.Status = "UNKNOWN_MISSING"
			out.Missing++
			out.PathUnknown++
			pathKnown = false
		case v.AvailableAt > decision:
			row.Status = "UNKNOWN_LATE"
			out.Late++
			out.PathUnknown++
			pathKnown = false
		default:
			if v.PriceTicks <= 0 || v.PriceTicks > C053MaxPrice {
				return z, fmt.Errorf("invalid observed price")
			}
			out.Observed++
			if !pathKnown {
				row.Status = "UNKNOWN_PATH_AFTER_GAP"
				out.PathUnknown++
			} else {
				row.Fast = fast.advance(v.PriceTicks)
				row.Slow = slow.advance(v.PriceTicks)
				if row.Fast.Wave == 0 && row.Slow.Wave == 0 {
					row.Status = "UNKNOWN_UNCONFIRMED"
					out.Unconfirmed++
				} else if row.Fast.Wave == 0 || row.Slow.Wave == 0 || row.Fast.Direction != row.Slow.Direction || row.Fast.Wave != row.Slow.Wave {
					row.Status = "AMBIGUOUS_HYPOTHESES"
					out.Ambiguous++
				} else {
					row.Status = "AGREED_SYNTHETIC_LABEL"
					out.Agreed++
				}
			}
		}
		out.Rows = append(out.Rows, row)
	}
	return out, nil
}
