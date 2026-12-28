package strategy

import (
	"errors"
	"strings"
)

const C307MaxTrials = 2048

type C307Identity struct{ Scope, Dataset, Version, Instrument, Source, PriceUnit, QuantityUnit, MoneyUnit, TimeUnit string }
type C307Trial struct {
	ID                                                                    string
	BaselineAt, StressAt, DecisionAt, Quantity, BasisTick, CostUpperTicks int64
}
type C307Plan struct {
	Identity         C307Identity
	FrozenAt, Cutoff int64
	Trials           []C307Trial
}
type C307Snapshot struct {
	Identity                                                C307Identity
	TrialID, Role                                           string
	At, AvailableAt, Bid, Ask, DepthLots, RecoveryFloorTick int64
	Known, FloorKnown                                       bool
}
type C307Row struct {
	ID, Status, BaselineExit, StressExit        string
	DepthContracted, SpreadWidened, PairedKnown bool
	BaselineLossUpper, StressLossUpper          int64
}
type C307Report struct {
	Plan                                                                                 C307Plan
	Expected, Due, NotDue, Paired, Unknown, DepthContracted, SpreadWidened, NoStressExit int
	Rows                                                                                 []C307Row
	Economics                                                                            string
	TradingPermitted                                                                     bool
}

func c307token(s string) bool {
	return len(s) > 0 && len(s) <= 128 && strings.TrimSpace(s) == s && !strings.ContainsAny(s, "\x00\r\n\t")
}

// Synthetic long-side loss stress bound: only a caller-declared executable
// recovery floor with adequate lots can reduce the full principal-loss bound.
// A quote alone never proves execution. All costs (fee/slippage/funding adverse
// aggregate) bounded by frozen nonnegative quote ticks; no actual PnL or trade.
func C307Audit(p C307Plan, snapshots []C307Snapshot) (C307Report, error) {
	bad := func() (C307Report, error) { return C307Report{}, errors.New("invalid C307 synthetic stress") }
	id := p.Identity
	if id.Scope != "SYNTHETIC_OFFLINE" || id.PriceUnit != "QUOTE_TICKS_PER_LOT" || id.QuantityUnit != "LOTS" || id.MoneyUnit != "QUOTE_TICKS" || id.TimeUnit != "UTC-ms" || !c307token(id.Dataset) || !c307token(id.Version) || !c307token(id.Instrument) || !c307token(id.Source) || p.FrozenAt < 0 || p.Cutoff < p.FrozenAt || len(p.Trials) < 1 || len(p.Trials) > C307MaxTrials || len(snapshots) > 4*C307MaxTrials {
		return bad()
	}
	expected := map[string]C307Trial{}
	prev := p.FrozenAt
	for _, t := range p.Trials {
		if !c307token(t.ID) || t.BaselineAt <= prev || t.StressAt <= t.BaselineAt || t.DecisionAt < t.StressAt || t.Quantity < 1 || t.Quantity > 1000000 || t.BasisTick < 1 || t.BasisTick > 1000000000 || t.CostUpperTicks < 0 || t.CostUpperTicks > 1000000000000000 {
			return bad()
		}
		if _, ok := expected[t.ID]; ok {
			return bad()
		}
		expected[t.ID] = t
		prev = t.DecisionAt
	}
	type key struct{ ID, Role string }
	by := map[key]C307Snapshot{}
	for _, v := range snapshots {
		if v.AvailableAt > p.Cutoff {
			continue
		}
		if !c307token(v.TrialID) {
			return bad()
		}
		t, ok := expected[v.TrialID]
		if !ok {
			return bad()
		}
		if t.DecisionAt > p.Cutoff || v.AvailableAt > t.DecisionAt {
			continue
		}
		k := key{v.TrialID, v.Role}
		at := t.BaselineAt
		if v.Role == "STRESS" {
			at = t.StressAt
		} else if v.Role != "BASELINE" {
			return bad()
		}
		if v.Identity != id || v.At != at {
			return bad()
		}
		if !v.Known {
			if v.AvailableAt != 0 || v.Bid != 0 || v.Ask != 0 || v.DepthLots != 0 || v.FloorKnown || v.RecoveryFloorTick != 0 {
				return bad()
			}
			continue
		}
		if _, ok := by[k]; ok {
			return bad()
		}
		if v.AvailableAt < v.At || v.Bid < 0 || v.Ask < v.Bid || v.Ask > 1000000000 || v.DepthLots < 0 || v.DepthLots > 1000000 || v.RecoveryFloorTick < 0 || v.RecoveryFloorTick > v.Bid || (!v.FloorKnown && v.RecoveryFloorTick != 0) {
			return bad()
		}
		by[k] = v
	}
	r := C307Report{Plan: p, Expected: len(p.Trials), Economics: "UNKNOWN_ACTUAL_EXECUTION_PNL_DRAWDOWN"}
	r.Plan.Trials = append([]C307Trial(nil), p.Trials...)
	bound := func(t C307Trial, v C307Snapshot) (int64, string) {
		recovery := int64(0)
		state := "NO_ASSURED_FULL_EXIT_ZERO_RECOVERY_STRESS"
		if v.FloorKnown && v.DepthLots >= t.Quantity {
			recovery = v.RecoveryFloorTick * t.Quantity
			state = "CALLER_ASSUMED_FULL_EXIT_FLOOR"
		}
		cost := t.BasisTick*t.Quantity + t.CostUpperTicks
		if recovery >= cost {
			return 0, state
		}
		return cost - recovery, state
	}
	for _, t := range p.Trials {
		q := C307Row{ID: t.ID, Status: "NOT_DUE", BaselineExit: "UNKNOWN", StressExit: "UNKNOWN"}
		if t.DecisionAt > p.Cutoff {
			r.NotDue++
			r.Rows = append(r.Rows, q)
			continue
		}
		r.Due++
		a, ok := by[key{t.ID, "BASELINE"}]
		b, ok2 := by[key{t.ID, "STRESS"}]
		if !ok || !ok2 || !a.Known || !b.Known {
			q.Status = "UNKNOWN_MISSING_PAIRED_SNAPSHOT"
			r.Unknown++
			r.Rows = append(r.Rows, q)
			continue
		}
		q.Status = "SYNTHETIC_STRESS_BOUND"
		q.PairedKnown = true
		r.Paired++
		q.BaselineLossUpper, q.BaselineExit = bound(t, a)
		q.StressLossUpper, q.StressExit = bound(t, b)
		q.DepthContracted = b.DepthLots < a.DepthLots
		q.SpreadWidened = b.Ask-b.Bid > a.Ask-a.Bid
		if q.DepthContracted {
			r.DepthContracted++
		}
		if q.SpreadWidened {
			r.SpreadWidened++
		}
		if q.StressExit == "NO_ASSURED_FULL_EXIT_ZERO_RECOVERY_STRESS" {
			r.NoStressExit++
		}
		r.Rows = append(r.Rows, q)
	}
	return r, nil
}
