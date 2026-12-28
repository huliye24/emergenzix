package strategy

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"unicode/utf8"
)

const C111Max = 4096
const C111Limit int64 = 1000000000000

type C111Plan struct {
	Scope, Unit, FixtureID                                                     string
	FrozenAt, StartClose, Step, DecisionLag, Cutoff, RangeWidth, ImpulseMargin int64
	Count, Lookback                                                            int
}
type C111Bar struct {
	PlanSHA                string
	CloseAt, AvailableAt   int64
	Known                  bool
	Open, High, Low, Close int64
}
type C111Point struct {
	CloseAt, DecisionAt   int64
	State                 string
	WindowLow, WindowHigh int64
}
type C111Report struct {
	PlanSHA                                                 string
	Cutoff                                                  int64
	Expected, Known, Missing, Late, ExplicitUnknown, NotDue int
	Points                                                  []C111Point
	ActualVerified, TradingPermitted                        bool
}

// Explicit synthetic hypothesis, not a verified PbD method: prior contiguous
// closed-bar envelope over fixed lookback, impulse on close beyond prior envelope
// plus frozen margin; otherwise balance only if complete current window's
// high-low <= frozen width. Each historical decision has its own availability
// deadline; later observations cannot revise it.
func C111Classify(p C111Plan, bars []C111Bar) (C111Report, error) {
	bad := func() (C111Report, error) { return C111Report{}, fmt.Errorf("invalid synthetic structure") }
	h := C111PlanSHA(p)
	if h == "" || len(bars) > C111Max {
		return bad()
	}
	by := map[int64]C111Bar{}
	lateOnly := map[int64]bool{}
	for _, b := range bars {
		// A future declared no-receipt placeholder has no as-of evidence.
		if !b.Known && b.AvailableAt == 0 && b.CloseAt > p.Cutoff {
			continue
		}
		if b.AvailableAt > p.Cutoff {
			continue
		}
		// Deadline-excluded rows never enter the evidence map, including malformed
		// payloads and duplicates. Count late-only valid schedule IDs separately.
		if b.CloseAt <= int64(1<<63-1)-p.DecisionLag && b.AvailableAt > b.CloseAt+p.DecisionLag {
			if b.PlanSHA == h && b.CloseAt >= p.StartClose && b.CloseAt <= p.StartClose+int64(p.Count-1)*p.Step && (b.CloseAt-p.StartClose)%p.Step == 0 {
				lateOnly[b.CloseAt] = true
			}
			continue
		}
		if b.PlanSHA != h || b.CloseAt < p.StartClose || b.CloseAt > p.StartClose+int64(p.Count-1)*p.Step || (b.CloseAt-p.StartClose)%p.Step != 0 || b.AvailableAt < b.CloseAt {
			return bad()
		}
		if _, ok := by[b.CloseAt]; ok {
			return bad()
		}
		if b.Known {
			if b.Low <= 0 || b.High > C111Limit || b.Low > b.Open || b.Open > b.High || b.Low > b.Close || b.Close > b.High {
				return bad()
			}
		} else if b.Low != 0 || b.High != 0 || b.Open != 0 || b.Close != 0 {
			return bad()
		}
		by[b.CloseAt] = b
	}
	q := C111Report{PlanSHA: h, Cutoff: p.Cutoff, Expected: p.Count}
	valid := make([]C111Bar, p.Count)
	for i := 0; i < p.Count; i++ {
		at := p.StartClose + int64(i)*p.Step
		due := at + p.DecisionLag
		if due > p.Cutoff {
			q.NotDue++
			continue
		}
		point := C111Point{CloseAt: at, DecisionAt: due, State: "UNKNOWN"}
		b, ok := by[at]
		if !ok {
			if lateOnly[at] {
				q.Late++
			} else {
				q.Missing++
			}
		} else if !b.Known {
			q.ExplicitUnknown++
		} else {
			q.Known++
			valid[i] = b
		}
		if i >= p.Lookback && valid[i].Known {
			lo, hi := valid[i-p.Lookback].Low, valid[i-p.Lookback].High
			all := true
			for j := i - p.Lookback; j < i; j++ {
				v := valid[j]
				if !v.Known {
					all = false
					break
				}
				if v.Low < lo {
					lo = v.Low
				}
				if v.High > hi {
					hi = v.High
				}
			}
			if all {
				point.WindowLow = lo
				point.WindowHigh = hi
				switch {
				case b.Close-hi >= p.ImpulseMargin:
					point.State = "UPWARD_IMPULSE"
				case lo-b.Close >= p.ImpulseMargin:
					point.State = "DOWNWARD_IMPULSE"
				default:
					if b.Low < lo {
						lo = b.Low
					}
					if b.High > hi {
						hi = b.High
					}
					if hi-lo <= p.RangeWidth {
						point.State = "BALANCE"
					}
				}
			}
		}
		q.Points = append(q.Points, point)
	}
	return q, nil
}

// Structural caller-supplied identity of the frozen synthetic plan. The report
// cutoff is only a viewing horizon and is excluded. Late-only telemetry counts
// only matching plan identity; it never enters timely evidence.
func C111PlanSHA(p C111Plan) string {
	if p.Scope != "SYNTHETIC_ONLY" || p.Unit != "SYNTHETIC_PRICE_ATOM" || len(p.FixtureID) < 1 || len(p.FixtureID) > 128 || !utf8.ValidString(p.FixtureID) || p.FrozenAt <= 0 || p.StartClose <= p.FrozenAt || p.StartClose > C111Limit || p.Step <= 0 || p.Step > C111Limit || p.DecisionLag < 0 || p.DecisionLag >= p.Step || p.Cutoff < p.FrozenAt || p.RangeWidth < 0 || p.RangeWidth > C111Limit || p.ImpulseMargin < 1 || p.ImpulseMargin > C111Limit || p.Lookback < 2 || p.Lookback > 128 || p.Count < 1 || p.Count > C111Max {
		return ""
	}
	p.Cutoff = 0
	b, _ := json.Marshal(p)
	d := sha256.Sum256(append([]byte("C111-frozen-range-v1\x00"), b...))
	return hex.EncodeToString(d[:])
}
