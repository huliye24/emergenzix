package strategy

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"unicode/utf8"
)

const C116Max = 4096
const C116Limit int64 = 1000000000000

type C116Plan struct {
	Scope, Unit, FixtureID                                                                         string
	FrozenAt, StartAt, Step, DecisionLag, Cutoff, Lower, Upper, EdgeWidth, Fee, FundingDebit, Slip int64
	Pairs                                                                                          int
}
type C116Mark struct {
	PlanSHA              string
	EventAt, AvailableAt int64
	Known                bool
	Price                int64
}
type C116Pair struct {
	StartAt, EndAt       int64
	Status, Edge         string
	Known                bool
	Gross, Net, Baseline int64
}
type C116Report struct {
	PlanSHA                                                                                                string
	Cutoff                                                                                                 int64
	Expected, Received, Missing, Late, ExplicitUnknown, NotDue, Evaluated, EdgeCases, FlatCases, LossCases int
	Stopped, Complete, ActualVerified, TradingPermitted                                                    bool
	KnownNet, KnownBaseline, CheckpointDrawdown, WorstNet                                                  int64
	Pairs                                                                                                  []C116Pair
}

// Synthetic balance-range hypothesis only: non-overlapping frozen pairs, edge
// of caller-defined range at first mark, signed price reversion at second mark
// for one abstract unit. No execution assumption, no order; flat baseline=0.
// An out-of-range mark ends the round, including adverse hypothetical outcome
// if the first mark was eligible. Late observations never determine a decision;
// unknown breaks contiguous evaluation, preventing selective favorable pairs.
func C116Evaluate(p C116Plan, marks []C116Mark) (C116Report, error) {
	bad := func() (C116Report, error) { return C116Report{}, fmt.Errorf("invalid synthetic balance range") }
	h := C116PlanSHA(p)
	if h == "" || len(marks) > C116Max {
		return bad()
	}
	by := map[int64]C116Mark{}
	lateOnly := map[int64]bool{}
	for _, m := range marks {
		// A future declared no-receipt placeholder has no as-of evidence.
		if !m.Known && m.AvailableAt == 0 && m.EventAt > p.Cutoff {
			continue
		}
		if m.AvailableAt > p.Cutoff {
			continue
		}
		// Deadline-excluded rows never enter the evidence map, including malformed
		// payloads and duplicates. Count late-only valid schedule IDs separately.
		if m.EventAt <= int64(1<<63-1)-p.DecisionLag && m.AvailableAt > m.EventAt+p.DecisionLag {
			if m.PlanSHA == h && m.EventAt >= p.StartAt && m.EventAt <= p.StartAt+int64(2*p.Pairs-1)*p.Step && (m.EventAt-p.StartAt)%p.Step == 0 {
				lateOnly[m.EventAt] = true
			}
			continue
		}
		if m.PlanSHA != h || m.EventAt < p.StartAt || m.EventAt > p.StartAt+int64(2*p.Pairs-1)*p.Step || (m.EventAt-p.StartAt)%p.Step != 0 || m.AvailableAt < m.EventAt {
			return bad()
		}
		if _, ok := by[m.EventAt]; ok {
			return bad()
		}
		if m.Known {
			if m.Price <= 0 || m.Price > C116Limit {
				return bad()
			}
		} else if m.Price != 0 {
			return bad()
		}
		by[m.EventAt] = m
	}
	q := C116Report{PlanSHA: h, Cutoff: p.Cutoff, Expected: p.Pairs}
	peak := int64(0)
	blocked := false
	get := func(at int64) (C116Mark, bool) {
		m, ok := by[at]
		if !ok {
			if lateOnly[at] {
				q.Late++
			} else {
				q.Missing++
			}
			return m, false
		}
		q.Received++
		if !m.Known {
			q.ExplicitUnknown++
			return m, false
		}
		return m, true
	}
	for i := 0; i < p.Pairs; i++ {
		s := p.StartAt + int64(2*i)*p.Step
		e := s + p.Step
		v := C116Pair{StartAt: s, EndAt: e, Status: "UNKNOWN"}
		if q.Stopped {
			v.Status = "AFTER_RANGE_INVALIDATION"
			q.Pairs = append(q.Pairs, v)
			continue
		}
		if s+p.DecisionLag > p.Cutoff {
			q.NotDue++
			q.Pairs = append(q.Pairs, v)
			continue
		}
		a, ak := get(s)
		if blocked || !ak {
			blocked = true
			q.Pairs = append(q.Pairs, v)
			continue
		}
		if a.Price < p.Lower || a.Price > p.Upper {
			q.Stopped = true
			v.Status = "INVALIDATED_AT_START"
			q.Pairs = append(q.Pairs, v)
			continue
		}
		if e+p.DecisionLag > p.Cutoff {
			q.NotDue++
			q.Pairs = append(q.Pairs, v)
			continue
		}
		b, bk := get(e)
		sign := int64(0)
		v.Edge = "FLAT"
		if a.Price <= p.Lower+p.EdgeWidth {
			sign = 1
			v.Edge = "LOW_EDGE"
		} else if a.Price >= p.Upper-p.EdgeWidth {
			sign = -1
			v.Edge = "HIGH_EDGE"
		}
		if !bk {
			blocked = true
			q.Pairs = append(q.Pairs, v)
			continue
		}
		v.Known = true
		v.Status = "SYNTHETIC_MARK_CHANGE"
		q.Evaluated++
		if sign == 0 {
			q.FlatCases++
		} else {
			q.EdgeCases++
			v.Gross = sign * (b.Price - a.Price)
			v.Net = v.Gross - p.Fee - p.FundingDebit - p.Slip
			if v.Net < 0 {
				q.LossCases++
			}
		}
		if q.Evaluated == 1 || v.Net < q.WorstNet {
			q.WorstNet = v.Net
		}
		q.KnownNet += v.Net
		if q.KnownNet > peak {
			peak = q.KnownNet
		}
		if d := peak - q.KnownNet; d > q.CheckpointDrawdown {
			q.CheckpointDrawdown = d
		}
		if b.Price < p.Lower || b.Price > p.Upper {
			q.Stopped = true
			v.Status = "INVALIDATED_AT_END"
		}
		q.Pairs = append(q.Pairs, v)
	}
	q.Complete = q.Evaluated == p.Pairs || q.Stopped && !blocked
	return q, nil
}

// Structural caller-supplied identity of the frozen synthetic plan. The report
// cutoff is only a viewing horizon and is excluded. Late-only telemetry counts
// only matching plan identity; it never enters timely evidence.
func C116PlanSHA(p C116Plan) string {
	if p.Scope != "SYNTHETIC_ONLY" || p.Unit != "SYNTHETIC_PRICE_ATOM" || len(p.FixtureID) < 1 || len(p.FixtureID) > 128 || !utf8.ValidString(p.FixtureID) || p.FrozenAt <= 0 || p.StartAt <= p.FrozenAt || p.StartAt > C116Limit || p.Step <= 0 || p.Step > C116Limit || p.DecisionLag < 0 || p.DecisionLag >= p.Step || p.Cutoff < p.FrozenAt || p.Lower <= 0 || p.Upper > C116Limit || p.Upper <= p.Lower || p.EdgeWidth < 0 || p.EdgeWidth >= (p.Upper-p.Lower+1)/2 || p.Fee < 0 || p.Fee > C116Limit || p.Slip < 0 || p.Slip > C116Limit || p.FundingDebit < -C116Limit || p.FundingDebit > C116Limit || p.Pairs < 1 || p.Pairs > C116Max/2 {
		return ""
	}
	p.Cutoff = 0
	b, _ := json.Marshal(p)
	d := sha256.Sum256(append([]byte("C116-frozen-range-v1\x00"), b...))
	return hex.EncodeToString(d[:])
}
