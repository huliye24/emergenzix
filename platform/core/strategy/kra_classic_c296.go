package strategy

import (
	"fmt"
	"strings"
)

const c296MaxRows = 100000
const c296MaxMinor int64 = 1000000000000
const (
	C296Active  = "ACTIVE"
	C296Target  = "TARGET_REACHED"
	C296Failed  = "DRAW_DOWN_LIMIT_BREACHED"
	C296Ended   = "ENDED_WITHOUT_TARGET"
	C296Unknown = "UNKNOWN"
)

type C296Config struct {
	DatasetVersion, Partition, Unit        string
	StartAt, EndAt, StepMillis, Cutoff     int64  // UTC Unix milliseconds
	InitialCash, ProfitTarget, MaxDrawdown int64  // fixed integer minor currency units
	DrawdownMode                           string // STATIC_INITIAL or TRAILING_PEAK
}
type C296Period struct {
	EndAt, AvailableAt            int64
	Known, Active                 bool
	Gross, Fee, Slippage, Funding int64 // signed gross, nonnegative costs
}
type C296Result struct {
	DatasetVersion, Partition, Unit, Scope, Status, Reason                                   string
	ExpectedSoFar, Inspected, Valid, Unknown, Unexamined, ActivePeriods, FlatPeriods, Losses int
	Equity, Net, TotalCost, Peak, MaxObservedDrawdown, LeftTail                              int64
	EquityKnown, Terminal                                                                    bool
	TerminalAt, TerminalKnownAt                                                              int64 // retrospective event time vs time available to the evaluator
}

func c296ID(s string) bool { return len(s) > 0 && len(s) <= 128 && strings.TrimSpace(s) == s }

// C296SimulateAssessment is a pure synthetic rule state machine. Rule
// parameters are caller-frozen; no actual provider policy or real account
// is inferred. Returns are fixed unit cash deltas, not compound returns.
// Equality triggers target or drawdown breach; breach takes precedence.
// A missing expected period makes subsequent state UNKNOWN, because it
// could contain an earlier terminal event; no gap is silently skipped.
// Confirmed terminal state is absorbing even if subsequent declared rows
// exist. TerminalAt is retrospective event time; TerminalKnownAt is the
// latest availability of the consumed causal prefix, or deadline if later. No actual certification/attempt/fees paid/trading is performed.
func C296SimulateAssessment(c C296Config, rows []C296Period) (C296Result, error) {
	fail := func() (C296Result, error) { return C296Result{}, fmt.Errorf("invalid C296 synthetic assessment input") }
	if !c296ID(c.DatasetVersion) || !c296ID(c.Unit) || (c.Partition != "SYNTHETIC" && c.Partition != "OFFLINE_DEVELOPMENT") || c.StartAt < 0 || c.EndAt <= c.StartAt || c.StepMillis <= 0 || c.Cutoff < c.StartAt || (c.DrawdownMode != "STATIC_INITIAL" && c.DrawdownMode != "TRAILING_PEAK") || c.InitialCash <= 0 || c.InitialCash > c296MaxMinor || c.ProfitTarget <= 0 || c.ProfitTarget > c296MaxMinor || c.MaxDrawdown <= 0 || c.MaxDrawdown > c.InitialCash {
		return fail()
	}
	duration := c.EndAt - c.StartAt
	if duration%c.StepMillis != 0 || duration/c.StepMillis > c296MaxRows {
		return fail()
	}
	until := c.Cutoff
	if until > c.EndAt {
		until = c.EndAt
	}
	expected64 := (until - c.StartAt) / c.StepMillis
	if expected64 > c296MaxRows || len(rows) != int(expected64) {
		return fail()
	}
	// Exact expected grid and all payload shape/time checks preflight before
	// simulation. Multiplication bounded by validated duration.
	for i, o := range rows {
		if o.EndAt != c.StartAt+int64(i+1)*c.StepMillis {
			return fail()
		}
		if !o.Known {
			if o.AvailableAt != 0 || o.Active || o.Gross != 0 || o.Fee != 0 || o.Slippage != 0 || o.Funding != 0 {
				return fail()
			}
			continue
		}
		if o.AvailableAt < o.EndAt || o.AvailableAt > c.Cutoff {
			return fail()
		}
		if !o.Active {
			if o.Gross != 0 || o.Fee != 0 || o.Slippage != 0 || o.Funding != 0 {
				return fail()
			}
			continue
		}
		if o.Gross < -c296MaxMinor || o.Gross > c296MaxMinor {
			return fail()
		}
		for _, v := range []int64{o.Fee, o.Slippage, o.Funding} {
			if v < 0 || v > c296MaxMinor {
				return fail()
			}
		}
	}
	r := C296Result{DatasetVersion: c.DatasetVersion, Partition: c.Partition, Unit: c.Unit, Scope: "SYNTHETIC_RULE_STATE_MACHINE_NOT_PROVIDER_CERTIFICATION", Status: C296Active, ExpectedSoFar: len(rows), Equity: c.InitialCash, Peak: c.InitialCash, EquityKnown: true}
	knownAt := c.StartAt
	for i, o := range rows {
		r.Inspected++
		if !o.Known {
			r.Status = C296Unknown
			r.Reason = "MISSING_PERIOD_BEFORE_TERMINAL"
			r.EquityKnown = false
			r.Unknown = 1
			r.Unexamined = len(rows) - i - 1
			return r, nil
		}
		if o.AvailableAt > knownAt {
			knownAt = o.AvailableAt
		}
		r.Valid++
		if o.Active {
			r.ActivePeriods++
		} else {
			r.FlatPeriods++
		}
		cost := o.Fee + o.Slippage + o.Funding
		net := o.Gross - cost
		// MaxRows * (4*MaxMinor) plus initial cash is far below MaxInt64.
		r.TotalCost += cost
		r.Net += net
		r.Equity += net
		if net < 0 {
			r.Losses++
		}
		if r.Valid == 1 || net < r.LeftTail {
			r.LeftTail = net
		}
		if r.Equity > r.Peak {
			r.Peak = r.Equity
		}
		if dd := r.Peak - r.Equity; dd > r.MaxObservedDrawdown {
			r.MaxObservedDrawdown = dd
		}
		anchor := c.InitialCash
		if c.DrawdownMode == "TRAILING_PEAK" {
			anchor = r.Peak
		}
		if anchor-r.Equity >= c.MaxDrawdown {
			r.Status = C296Failed
			r.Reason = "LIMIT_AT_OR_BEYOND"
		}
		if r.Status != C296Failed && r.Net >= c.ProfitTarget {
			r.Status = C296Target
			r.Reason = "TARGET_AT_OR_BEYOND"
		}
		if r.Status != C296Active {
			r.Terminal = true
			r.TerminalAt = o.EndAt
			r.TerminalKnownAt = knownAt
			r.Unexamined = len(rows) - i - 1
			return r, nil
		}
	}
	if c.Cutoff >= c.EndAt {
		r.Status = C296Ended
		r.Reason = "DEADLINE"
		r.Terminal = true
		r.TerminalAt = c.EndAt
		r.TerminalKnownAt = knownAt
		if r.TerminalKnownAt < c.EndAt {
			r.TerminalKnownAt = c.EndAt
		}
	}
	return r, nil
}
