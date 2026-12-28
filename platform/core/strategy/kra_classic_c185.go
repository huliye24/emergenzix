package strategy

import (
	"errors"
	"strings"
)

const c185MaxPaths = 256
const c185MaxSlots = 128
const c185MaxValue int64 = 1000000000
const c185MaxQty int64 = 1000
const (
	C185FillKnown  = "SYNTHETIC_FILL"
	C185NoFill     = "NO_FILL"
	C185Unknown    = "UNKNOWN"
	C185Closed     = "CLOSED_SYNTHETIC"
	C185Flat       = "FLAT_NO_SIGNAL"
	C185NotEntered = "FLAT_NO_ENTRY"
	C185Open       = "OPEN_UNCLOSED"
)

type C185Identity struct{ DatasetVersion, Partition, Instrument, Venue, PriceSource, ExecutionModel, MoneyUnit string }
type C185Slot struct {
	At   int64
	Kind string
}
type C185Path struct {
	ID, LevelID                                            string
	Side                                                   int
	Level, LevelEventAt, LevelAvailableAt, EntryDeadlineAt int64
	Slots                                                  []C185Slot
}
type C185Plan struct {
	Identity                                               C185Identity
	FrozenAt, Cutoff, Quantity, BreachTicks, RecoveryTicks int64
	Paths                                                  []C185Path
}
type C185Fill struct {
	Status                             string
	Price, FeePerUnit, SlippagePerUnit int64
}
type C185Mark struct {
	Identity           C185Identity
	PathID, LevelID    string
	Slot               C185Slot
	Known              bool
	AvailableAt, Price int64 // shared actual availability for mark, funding and supplied synthetic receipts
	FundingKnown       bool
	FundingPerUnit     int64
	Entry, Exit        C185Fill
}
type C185Result struct {
	PathID, Variant, Status                                             string
	Expected, Inspected, Unexamined, Missing, NoFills                   int
	SignalAt, SignalKnownAt, EntryAt, EntryKnownAt, ExitAt, ExitKnownAt int64
	Gross, Fees, Slippage, Funding, KnownCashNet                        int64
	Entered, TotalKnown                                                 bool
	Net, Drawdown                                                       int64 // only complete synthetic no position or closed path
}
type C185Distribution struct {
	Variant                                                         string
	Expected, Known, Closed, Flat, NoEntry, Open, Unknown, Negative int
	KnownNetSum, WorstKnownNet                                      int64
	Complete                                                        bool
}
type C185Report struct {
	Identity                                               C185Identity
	Scope                                                  string
	FrozenAt, Cutoff, Quantity, BreachTicks, RecoveryTicks int64
	ExpectedPaths, Matched, Unmatched                      int
	Complete                                               bool
	MatchedConfirmationMinusTouch                          int64
	Results                                                []C185Result
	Distributions                                          []C185Distribution
}

func c185ID(s string) bool         { return len(s) > 0 && len(s) <= 128 && strings.TrimSpace(s) == s }
func c185Nonnegative(v int64) bool { return v >= 0 && v <= c185MaxValue }
func c185FillValid(f C185Fill) bool {
	if !c185Nonnegative(f.FeePerUnit) || !c185Nonnegative(f.SlippagePerUnit) {
		return false
	}
	switch f.Status {
	case C185FillKnown:
		return f.Price > 0 && f.Price <= c185MaxValue
	case C185NoFill, C185Unknown:
		return f.Price == 0 && f.FeePerUnit == 0 && f.SlippagePerUnit == 0
	}
	return false
}

type c185Key struct {
	ID   string
	Slot C185Slot
}

// C185FalseBreakout compares two offline hypotheses against the same frozen
// support/resistance level and synthetic tick/close path. A favorable-side
// approach arms first touch (delta<=0). Confirmation waits for a subsequent
// close back above the recovery threshold after an observed breach. Both
// can use only the NEXT scheduled synthetic entry receipt; never infer a
// same-tick fill from price. Terminal exit fixed independently. Quantity,
// costs and signed funding are caller synthetic integer money per unit with
// multiplier one; no actual execution, alpha or source-rule replication.
func C185FalseBreakout(p C185Plan, marks []C185Mark) (C185Report, error) {
	fail := func() (C185Report, error) {
		return C185Report{}, errors.New("invalid frozen C185 false-breakout study")
	}
	id := p.Identity
	for _, s := range []string{id.DatasetVersion, id.Instrument, id.Venue, id.PriceSource, id.ExecutionModel, id.MoneyUnit} {
		if !c185ID(s) {
			return fail()
		}
	}
	if (id.Partition != "SYNTHETIC" && id.Partition != "OFFLINE_DEVELOPMENT") || p.FrozenAt <= 0 || p.Cutoff < p.FrozenAt || p.Quantity <= 0 || p.Quantity > c185MaxQty || p.BreachTicks <= 0 || p.BreachTicks > c185MaxValue || p.RecoveryTicks < 0 || p.RecoveryTicks > c185MaxValue || len(p.Paths) == 0 || len(p.Paths) > c185MaxPaths || len(marks) > len(p.Paths)*c185MaxSlots {
		return fail()
	}
	paths := map[string]C185Path{}
	expected := map[c185Key]bool{}
	for _, v := range p.Paths {
		if !c185ID(v.ID) || !c185ID(v.LevelID) || v.Level <= 0 || v.Level > c185MaxValue || (v.Side != 1 && v.Side != -1) || v.LevelEventAt <= 0 || v.LevelAvailableAt < v.LevelEventAt || v.LevelAvailableAt > p.FrozenAt || len(v.Slots) < 3 || len(v.Slots) > c185MaxSlots {
			return fail()
		}
		if _, ok := paths[v.ID]; ok {
			return fail()
		}
		paths[v.ID] = v
		prev := p.FrozenAt
		deadline := false
		for i, s := range v.Slots {
			if s.At <= prev || (s.Kind != "TICK" && s.Kind != "CLOSE") {
				return fail()
			}
			if s.At == v.EntryDeadlineAt && i < len(v.Slots)-1 {
				deadline = true
			}
			prev = s.At
			expected[c185Key{v.ID, s}] = true
		}
		if !deadline {
			return fail()
		}
	}
	by := map[c185Key]C185Mark{}
	for _, m := range marks {
		k := c185Key{m.PathID, m.Slot}
		path, ok := paths[m.PathID]
		if !ok || m.Identity != id || m.LevelID != path.LevelID || !expected[k] || !c185FillValid(m.Entry) || !c185FillValid(m.Exit) {
			return fail()
		}
		if _, ok := by[k]; ok {
			return fail()
		}
		if m.Known {
			if m.AvailableAt < m.Slot.At || m.Price <= 0 || m.Price > c185MaxValue {
				return fail()
			}
		} else if m.AvailableAt != 0 || m.Price != 0 || m.FundingKnown || m.Entry.Status != C185Unknown || m.Exit.Status != C185Unknown {
			return fail()
		}
		if m.FundingPerUnit < -c185MaxValue || m.FundingPerUnit > c185MaxValue || !m.FundingKnown && m.FundingPerUnit != 0 {
			return fail()
		}
		by[k] = m
	}
	names := []string{"DIRECT_TOUCH", "CLOSE_RECOVERY"}
	out := C185Report{Identity: id, Scope: "SYNTHETIC_NEXT_RECEIPT_TOUCH_VS_CLOSE_NOT_REALIZED_RETURN", FrozenAt: p.FrozenAt, Cutoff: p.Cutoff, Quantity: p.Quantity, BreachTicks: p.BreachTicks, RecoveryTicks: p.RecoveryTicks, ExpectedPaths: len(p.Paths)}
	for _, n := range names {
		out.Distributions = append(out.Distributions, C185Distribution{Variant: n, Expected: len(p.Paths)})
	}
	eval := func(path C185Path, variant int) C185Result {
		r := C185Result{PathID: path.ID, Variant: names[variant], Status: C185Unknown, Expected: len(path.Slots), Unexamined: len(path.Slots)}
		armed, breached, pending := false, false, false
		var entryPrice, peak, dd int64
		knownAt := path.LevelAvailableAt
		for i, s := range path.Slots {
			r.Inspected++
			r.Unexamined = r.Expected - r.Inspected
			m, ok := by[c185Key{path.ID, s}]
			final := i == len(path.Slots)-1
			if !ok || !m.Known || m.AvailableAt > p.Cutoff || (!final && m.AvailableAt >= path.Slots[i+1].At) {
				r.Missing++
				return r
			}
			if m.AvailableAt > knownAt {
				knownAt = m.AvailableAt
			}
			if r.Entered {
				if !m.FundingKnown {
					r.Missing++
					return r
				}
				r.Funding += m.FundingPerUnit * p.Quantity
			}
			if pending && !r.Entered && s.At <= path.EntryDeadlineAt {
				if m.Entry.Status == C185Unknown {
					r.Missing++
					return r
				}
				if m.Entry.Status == C185NoFill {
					r.NoFills++
				} else {
					r.Entered = true
					pending = false
					r.EntryAt = s.At
					r.EntryKnownAt = knownAt
					entryPrice = m.Entry.Price
					r.Fees += m.Entry.FeePerUnit * p.Quantity
					r.Slippage += m.Entry.SlippagePerUnit * p.Quantity
				}
			}
			if r.Entered && final {
				if m.Exit.Status == C185Unknown {
					r.Missing++
					r.KnownCashNet = r.Gross - r.Fees - r.Slippage - r.Funding
					return r
				}
				if m.Exit.Status == C185NoFill {
					r.NoFills++
					r.Status = C185Open
					r.KnownCashNet = r.Gross - r.Fees - r.Slippage - r.Funding
					return r
				}
				r.Gross = int64(path.Side) * (m.Exit.Price - entryPrice) * p.Quantity
				r.Fees += m.Exit.FeePerUnit * p.Quantity
				r.Slippage += m.Exit.SlippagePerUnit * p.Quantity
				r.KnownCashNet = r.Gross - r.Fees - r.Slippage - r.Funding
				if peak-r.KnownCashNet > dd {
					dd = peak - r.KnownCashNet
				}
				r.Status = C185Closed
				r.TotalKnown = true
				r.Net = r.KnownCashNet
				r.Drawdown = dd
				r.ExitAt = s.At
				r.ExitKnownAt = knownAt
				return r
			}
			if r.Entered {
				r.KnownCashNet = r.Gross - r.Fees - r.Slippage - r.Funding
				equity := r.KnownCashNet + int64(path.Side)*(m.Price-entryPrice)*p.Quantity
				if equity > peak {
					peak = equity
				}
				if peak-equity > dd {
					dd = peak - equity
				}
				continue
			}
			delta := int64(path.Side) * (m.Price - path.Level)
			if delta > 0 {
				armed = true
			}
			if armed && delta <= -p.BreachTicks {
				breached = true
			}
			if !pending && r.SignalAt == 0 && armed {
				trigger := variant == 0 && delta <= 0 || variant == 1 && breached && s.Kind == "CLOSE" && delta >= p.RecoveryTicks
				if trigger {
					pending = true
					r.SignalAt = s.At
					r.SignalKnownAt = knownAt
				}
			}
			if s.At == path.EntryDeadlineAt {
				r.TotalKnown = true
				if r.SignalAt > 0 {
					r.Status = C185NotEntered
				} else {
					r.Status = C185Flat
				}
				return r
			}
		}
		return r
	}
	for _, v := range p.Paths {
		row := [2]C185Result{eval(v, 0), eval(v, 1)}
		for i, a := range row {
			out.Results = append(out.Results, a)
			d := &out.Distributions[i]
			if a.TotalKnown {
				d.Known++
				d.KnownNetSum += a.Net
				if d.Known == 1 || a.Net < d.WorstKnownNet {
					d.WorstKnownNet = a.Net
				}
				if a.Net < 0 {
					d.Negative++
				}
				switch a.Status {
				case C185Closed:
					d.Closed++
				case C185Flat:
					d.Flat++
				case C185NotEntered:
					d.NoEntry++
				}
			} else if a.Status == C185Open {
				d.Open++
			} else {
				d.Unknown++
			}
		}
		if row[0].TotalKnown && row[1].TotalKnown {
			out.Matched++
			out.MatchedConfirmationMinusTouch += row[1].Net - row[0].Net
		} else {
			out.Unmatched++
		}
	}
	out.Complete = out.Unmatched == 0
	for i := range out.Distributions {
		out.Distributions[i].Complete = out.Distributions[i].Known == len(p.Paths)
	}
	return out, nil
}
