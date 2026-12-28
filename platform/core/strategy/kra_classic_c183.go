package strategy

import (
	"fmt"
	"math"
	"strings"
)

const C183MaxBars = 4096
const C183MaxPrice int64 = 1_000_000_000_000

type C183Identity struct{ Scope, Dataset, Version, Instrument, Venue, Source, PriceUnit string }
type C183Plan struct {
	Identity                                                                            C183Identity
	FrozenAt, FirstEnd, Step, Cutoff, LevelTicks, LevelAvailableAt, LevelToleranceTicks int64
	ExpectedBars, Horizon                                                               int
}
type C183Bar struct {
	Identity               C183Identity
	End, AvailableAt       int64
	Known                  bool
	Open, High, Low, Close int64
}
type C183Row struct {
	End, OutcomeEnd                                                                       int64
	Status, BodyPattern, StrictPattern, KeyStatus, BodySignal, StrictSignal, ForwardLabel string
}
type C183Quality struct{ Signals, Up, Down, Hit, Miss, Flat, Unknown, Pending int }
type C183Report struct {
	Plan                                                                                                                                                                C183Plan
	ExpectedBars, DueBars, NotDueBars, KnownBars, MissingBars, LateBars, ExpectedPairs, KnownPairs, UnknownPairs, NotDuePairs, BodyGeometry, StrictGeometry, KeyMatched int
	Body, Strict                                                                                                                                                        C183Quality
	Rows                                                                                                                                                                []C183Row
	Evidence, Economics, Costs, Execution                                                                                                                               string
	ActualVerified                                                                                                                                                      bool
}

func c183Token(s string) bool { return len(s) > 0 && len(s) <= 128 && strings.TrimSpace(s) == s }
func c183Body(a, b C183Bar) string {
	// Both real bodies are nonzero, opposite directions, inclusive
	// containment with at least one strict body extension.
	if a.Close < a.Open && b.Close > b.Open && b.Open <= a.Close && b.Close >= a.Open && (b.Open < a.Close || b.Close > a.Open) {
		return "UP"
	}
	if a.Close > a.Open && b.Close < b.Open && b.Open >= a.Close && b.Close <= a.Open && (b.Open > a.Close || b.Close < a.Open) {
		return "DOWN"
	}
	return "NONE"
}
func c183Score(q *C183Quality, signal, label string) {
	if signal != "UP" && signal != "DOWN" {
		return
	}
	q.Signals++
	if signal == "UP" {
		q.Up++
	} else {
		q.Down++
	}
	switch {
	case label == "PENDING":
		q.Pending++
	case label == "UNKNOWN":
		q.Unknown++
	case label == "FLAT":
		q.Flat++
	case label == signal:
		q.Hit++
	default:
		q.Miss++
	}
}

// EvaluateC183 is a frozen synthetic two-candle hypothesis, not a verified
// vendor/person rule. Strict full-range engulfing is a subset of opposite
// real-body engulfing. Same preregistered key-level proximity gate for both.
// Directional follow-through is a future endpoint LABEL at fixed horizon,
// never a feature at the decision, executable fill, profit or drawdown.
func EvaluateC183(p C183Plan, rows []C183Bar) (C183Report, error) {
	var z C183Report
	id := p.Identity
	if id.Scope != "SYNTHETIC_HOLDOUT" || id.PriceUnit != "INTEGER_PRICE_TICKS" || !c183Token(id.Dataset) || !c183Token(id.Version) || !c183Token(id.Instrument) || !c183Token(id.Venue) || !c183Token(id.Source) || p.FrozenAt < 1 || p.Step < 1 || p.FirstEnd < p.Step || p.FirstEnd%p.Step != 0 || p.FrozenAt > p.FirstEnd-p.Step || p.Cutoff < p.FrozenAt || p.LevelTicks <= 0 || p.LevelTicks > C183MaxPrice || p.LevelAvailableAt <= 0 || p.LevelAvailableAt > p.FrozenAt || p.LevelToleranceTicks < 0 || p.LevelToleranceTicks > C183MaxPrice || p.ExpectedBars < 2 || p.ExpectedBars > C183MaxBars || len(rows) > C183MaxBars || p.Horizon < 1 || p.Horizon >= p.ExpectedBars {
		return z, fmt.Errorf("invalid frozen C183 plan")
	}
	if int64(p.ExpectedBars-1) > (math.MaxInt64-p.FirstEnd)/p.Step {
		return z, fmt.Errorf("grid overflow")
	}
	last := p.FirstEnd + int64(p.ExpectedBars-1)*p.Step
	by := map[int64]C183Bar{}
	late := map[int64]bool{}
	for _, b := range rows {
		if b.AvailableAt > p.Cutoff || (!b.Known && b.AvailableAt == 0 && b.End > p.Cutoff) {
			continue
		}
		// Own-close late receipts are not indexed with timely observations.
		// Only a matching declared slot may contribute a late census flag.
		// No payload, duplicate or foreign late envelope can poison a timely row.
		if b.AvailableAt > b.End {
			if b.Known && b.Identity == id && b.End >= p.FirstEnd && b.End <= last && b.End <= p.Cutoff && (b.End-p.FirstEnd)%p.Step == 0 {
				late[b.End] = true
			}
			continue
		}
		if b.Identity != id || b.End < p.FirstEnd || b.End > last || (b.End-p.FirstEnd)%p.Step != 0 || b.End > p.Cutoff {
			return z, fmt.Errorf("visible grid or identity mismatch")
		}
		if _, ok := by[b.End]; ok {
			return z, fmt.Errorf("duplicate bar")
		}
		if !b.Known {
			if b.AvailableAt != 0 || b.Open != 0 || b.High != 0 || b.Low != 0 || b.Close != 0 {
				return z, fmt.Errorf("unknown bar carries payload")
			}
		} else if b.AvailableAt < b.End {
			return z, fmt.Errorf("impossible receipt")
		}
		by[b.End] = b
	}
	out := C183Report{Plan: p, ExpectedBars: p.ExpectedBars, ExpectedPairs: p.ExpectedBars - 1, Evidence: "UNVERIFIED_SYNTHETIC_HYPOTHESIS", Economics: "UNKNOWN_NO_FILL_OR_PNL", Costs: "UNKNOWN_FEE_FUNDING_SLIPPAGE", Execution: "NO_EXECUTION"}
	bars := make([]C183Bar, p.ExpectedBars)
	valid := make([]bool, p.ExpectedBars)
	for i := range bars {
		end := p.FirstEnd + int64(i)*p.Step
		if end > p.Cutoff {
			out.NotDueBars++
			continue
		}
		out.DueBars++
		b, ok := by[end]
		if !ok || !b.Known {
			if late[end] {
				out.LateBars++
			} else {
				out.MissingBars++
			}
			continue
		}
		if b.Low <= 0 || b.High > C183MaxPrice || b.High < b.Low || b.Open < b.Low || b.Open > b.High || b.Close < b.Low || b.Close > b.High {
			return z, fmt.Errorf("invalid visible OHLC")
		}
		bars[i] = b
		valid[i] = true
		out.KnownBars++
	}
	for i := 1; i < p.ExpectedBars; i++ {
		end := p.FirstEnd + int64(i)*p.Step
		q := C183Row{End: end, Status: "UNKNOWN_PAIR", BodyPattern: "UNKNOWN", StrictPattern: "UNKNOWN", KeyStatus: "UNKNOWN", BodySignal: "UNKNOWN", StrictSignal: "UNKNOWN", ForwardLabel: "UNKNOWN"}
		if end > p.Cutoff {
			q.Status = "NOT_DUE"
			out.NotDuePairs++
			out.Rows = append(out.Rows, q)
			continue
		}
		if !valid[i-1] || !valid[i] {
			out.UnknownPairs++
			out.Rows = append(out.Rows, q)
			continue
		}
		out.KnownPairs++
		q.Status = "KNOWN_PAIR"
		a, b := bars[i-1], bars[i]
		q.BodyPattern = c183Body(a, b)
		q.StrictPattern = "NONE"
		q.BodySignal = "NONE"
		q.StrictSignal = "NONE"
		q.KeyStatus = "NO_MATCH"
		if q.BodyPattern != "NONE" {
			out.BodyGeometry++
			if b.Low < a.Low && b.High > a.High {
				q.StrictPattern = q.BodyPattern
				out.StrictGeometry++
			}
			near := b.Low <= p.LevelTicks+p.LevelToleranceTicks && b.High >= p.LevelTicks-p.LevelToleranceTicks
			if near && (q.BodyPattern == "UP" && b.Close > p.LevelTicks || q.BodyPattern == "DOWN" && b.Close < p.LevelTicks) {
				q.KeyStatus = "MATCH"
				out.KeyMatched++
				q.BodySignal = q.BodyPattern
				q.StrictSignal = q.StrictPattern
			}
		}
		if q.BodySignal == "UP" || q.BodySignal == "DOWN" {
			j := i + p.Horizon
			if j >= p.ExpectedBars {
				q.ForwardLabel = "UNKNOWN"
			} else {
				q.OutcomeEnd = p.FirstEnd + int64(j)*p.Step
				if q.OutcomeEnd > p.Cutoff {
					q.ForwardLabel = "PENDING"
				} else if valid[j] {
					q.ForwardLabel = "FLAT"
					if bars[j].Close > b.Close {
						q.ForwardLabel = "UP"
					} else if bars[j].Close < b.Close {
						q.ForwardLabel = "DOWN"
					}
				}
			}
		}
		c183Score(&out.Body, q.BodySignal, q.ForwardLabel)
		c183Score(&out.Strict, q.StrictSignal, q.ForwardLabel)
		out.Rows = append(out.Rows, q)
	}
	return out, nil
}
