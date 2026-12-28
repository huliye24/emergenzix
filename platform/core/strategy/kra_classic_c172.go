package strategy

import (
	"fmt"
	"math"
	"strings"
)

// C172 is caller-supplied synthetic price/transaction-activity research.
// Transaction volume is not capital inflow, net buying, or order flow.
// Close-to-close movements avoid pretending intrabar high/low chronology.
// No named strategy source authentication, real fills, or orders.
const C172MaxRows = 8192
const C172MaxWindow = 256
const C172MaxPrice int64 = 1000000000000
const C172MaxVolume int64 = 1000000000

type C172Identity struct{ Scope, Dataset, Version, Source, Instrument, Venue, PriceUnit, VolumeUnit string }
type C172Plan struct {
	Identity                                      C172Identity
	FrozenAt, FirstEnd, Step, DecisionLag, Cutoff int64
	Count, ActivityWindow                         int
	ActivityBP, PullbackBP, InvalidationBP        int64 // inclusive; 10000 = 1x volume / 100% price change
}
type C172Bar struct {
	Identity                C172Identity
	Start, End, AvailableAt int64
	Known                   bool
	Close, Volume           int64
}
type C172Row struct {
	End, DecisionAt, AvailableAt       int64
	Status, Momentum, EpisodeDirection string
	ActivityKnown, ActivityElevated    bool
}
type C172Report struct {
	Identity                                                                                                                          C172Identity
	FrozenAt, Cutoff                                                                                                                  int64
	ActivityWindow                                                                                                                    int
	ActivityBP, PullbackBP, InvalidationBP                                                                                            int64
	Expected, Observed, Unknown, ActivityKnown, ActivityElevated, Armed, Pullbacks, Continued, Invalidated, Interrupted, OpenAtCutoff int
	MomentumKnown, MomentumLong, MomentumShort, MomentumFlat                                                                          int
	Rows                                                                                                                              []C172Row
	EconomicStatus                                                                                                                    string
}

func c172Token(s string) bool { return len(s) > 0 && len(s) <= 128 && strings.TrimSpace(s) == s }

// EvaluateC172 freezes a regular completed-bar cohort and a decision delay
// smaller than the observation interval. A volume-ratio alert uses only the
// previous ActivityWindow contiguous known bars; zero denominator is UNKNOWN.
// A contemporaneous nonzero close-to-close momentum sign arms an episode.
// Subsequent close prices update the favorable running extreme until an adverse
// threshold enters pullback, a deeper move invalidates, or later recovery
// to that extreme records continuation. No same-bar pullback/recovery.
// A missing or late event interrupts and clears the baseline. No fallback,
// backfill, or future information. Momentum sign is an independent simple
// comparator on the same cohort, not a reconstructed source strategy.
func EvaluateC172(p C172Plan, input []C172Bar) (C172Report, error) {
	var z C172Report
	id := p.Identity
	if id.Scope != "SYNTHETIC" || id.PriceUnit != "INTEGER_PRICE_TICKS" || id.VolumeUnit != "INTEGER_TRANSACTION_LOTS" || !c172Token(id.Dataset) || !c172Token(id.Version) || !c172Token(id.Source) || !c172Token(id.Instrument) || !c172Token(id.Venue) || p.FrozenAt < 0 || p.FirstEnd <= p.FrozenAt || p.Step <= 0 || p.FirstEnd < p.Step || p.FirstEnd%p.Step != 0 || p.Count <= 0 || p.Count > C172MaxRows || len(input) > p.Count || p.ActivityWindow <= 0 || p.ActivityWindow > C172MaxWindow || p.ActivityWindow >= p.Count || p.DecisionLag < 0 || p.DecisionLag >= p.Step || p.ActivityBP < 10000 || p.ActivityBP > 100000 || p.PullbackBP <= 0 || p.InvalidationBP <= p.PullbackBP || p.InvalidationBP > 10000 {
		return z, fmt.Errorf("invalid frozen activity protocol")
	}
	if int64(p.Count-1) > (math.MaxInt64-p.FirstEnd)/p.Step {
		return z, fmt.Errorf("event overflow")
	}
	lastEnd := p.FirstEnd + int64(p.Count-1)*p.Step
	if p.DecisionLag > math.MaxInt64-lastEnd || p.Cutoff < lastEnd+p.DecisionLag {
		return z, fmt.Errorf("invalid cutoff")
	}
	by := map[int64]C172Bar{}
	for _, b := range input {
		if b.Identity != id || b.End < p.FirstEnd || b.End > lastEnd || (b.End-p.FirstEnd)%p.Step != 0 || b.Start != b.End-p.Step {
			return z, fmt.Errorf("invalid frame identity or slot")
		}
		if _, ok := by[b.End]; ok {
			return z, fmt.Errorf("duplicate frame")
		}
		by[b.End] = b
	}
	r := C172Report{Identity: id, FrozenAt: p.FrozenAt, Cutoff: p.Cutoff, Expected: p.Count, ActivityWindow: p.ActivityWindow, ActivityBP: p.ActivityBP, PullbackBP: p.PullbackBP, InvalidationBP: p.InvalidationBP, EconomicStatus: "NOT_EVALUATED_NO_FILLS_COST_OR_PNL_PATH"}
	volumes := make([]int64, p.ActivityWindow)
	pos, n := 0, 0
	sum := int64(0)
	prev := int64(0)
	direction := 0
	extreme := int64(0)
	pullback := false
	for i := 0; i < p.Count; i++ {
		end := p.FirstEnd + int64(i)*p.Step
		decision := end + p.DecisionLag
		q := C172Row{End: end, DecisionAt: decision, Status: "MISSING", Momentum: "UNKNOWN"}
		b, ok := by[end]
		observed := false
		if ok {
			if !b.Known {
				if b.AvailableAt != 0 || b.Close != 0 || b.Volume != 0 {
					return z, fmt.Errorf("missing bar carries payload")
				}
			} else {
				if b.AvailableAt < end {
					return z, fmt.Errorf("arrival precedes close")
				}
				q.AvailableAt = b.AvailableAt
				if b.AvailableAt > decision {
					q.Status = "LATE"
				} else {
					if b.Close <= 0 || b.Close > C172MaxPrice || b.Volume < 0 || b.Volume > C172MaxVolume {
						return z, fmt.Errorf("invalid observed price or activity")
					}
					observed = true
				}
			}
		}
		if !observed {
			if direction != 0 {
				r.Interrupted++
			}
			direction = 0
			extreme = 0
			pullback = false
			prev = 0
			pos = 0
			n = 0
			sum = 0
			r.Unknown++
			r.Rows = append(r.Rows, q)
			continue
		}
		r.Observed++
		m := 0
		if prev != 0 {
			r.MomentumKnown++
			if b.Close > prev {
				m = 1
				q.Momentum = "LONG"
				r.MomentumLong++
			} else if b.Close < prev {
				m = -1
				q.Momentum = "SHORT"
				r.MomentumShort++
			} else {
				q.Momentum = "FLAT"
				r.MomentumFlat++
			}
		}
		if n == p.ActivityWindow && sum > 0 {
			q.ActivityKnown = true
			r.ActivityKnown++
			q.ActivityElevated = b.Volume*int64(p.ActivityWindow)*10000 >= sum*p.ActivityBP
			if q.ActivityElevated {
				r.ActivityElevated++
			}
		}
		q.Status = "NO_ACTIVITY"
		if !q.ActivityKnown {
			q.Status = "UNKNOWN_ACTIVITY_BASELINE"
		}
		if direction == 0 {
			if q.ActivityElevated {
				if m == 0 {
					q.Status = "ACTIVITY_WITHOUT_DIRECTION"
				} else {
					direction = m
					extreme = b.Close
					pullback = false
					r.Armed++
					q.Status = "ACTIVITY_ARMED"
				}
			}
		} else {
			// Exact integer adverse distance (bounds avoid overflow).
			adverse := int64(0)
			if direction > 0 {
				if b.Close < extreme {
					adverse = extreme - b.Close
				}
			} else {
				if b.Close > extreme {
					adverse = b.Close - extreme
				}
			}
			if adverse*10000 >= extreme*p.InvalidationBP {
				q.Status = "TREND_INVALIDATED"
				r.Invalidated++
				if direction > 0 {
					q.EpisodeDirection = "LONG"
				} else {
					q.EpisodeDirection = "SHORT"
				}
				direction = 0
				pullback = false
				extreme = 0
			} else if pullback {
				if (direction > 0 && b.Close >= extreme) || (direction < 0 && b.Close <= extreme) {
					q.Status = "PULLBACK_CONTINUATION"
					r.Continued++
					if direction > 0 {
						q.EpisodeDirection = "LONG"
					} else {
						q.EpisodeDirection = "SHORT"
					}
					direction = 0
					pullback = false
					extreme = 0
				} else {
					q.Status = "PULLBACK_OPEN"
				}
			} else if adverse*10000 >= extreme*p.PullbackBP {
				pullback = true
				r.Pullbacks++
				q.Status = "PULLBACK_OPEN"
			} else {
				if (direction > 0 && b.Close > extreme) || (direction < 0 && b.Close < extreme) {
					extreme = b.Close
				}
				q.Status = "TREND_ARMED"
			}
		}
		if direction > 0 {
			q.EpisodeDirection = "LONG"
		} else if direction < 0 {
			q.EpisodeDirection = "SHORT"
		}
		// Add current volume only after classifying current activity.
		if n == p.ActivityWindow {
			sum -= volumes[pos]
		} else {
			n++
		}
		volumes[pos] = b.Volume
		sum += b.Volume
		pos = (pos + 1) % p.ActivityWindow
		prev = b.Close
		r.Rows = append(r.Rows, q)
	}
	if direction != 0 {
		r.OpenAtCutoff = 1
	}
	return r, nil
}
