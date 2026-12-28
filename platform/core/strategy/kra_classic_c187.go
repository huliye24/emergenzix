package strategy

import (
	"errors"
	"strings"
)

const c187MaxRows = 10000
const c187MaxMoney int64 = 1000000000000
const (
	C187Unknown = "UNKNOWN"
	C187Known   = "KNOWN"
	C187NoFill  = "NO_FILL"
	C187Filled  = "SYNTHETIC_FILL"
)

type C187Identity struct{ DatasetVersion, Partition, Instrument, Venue, Source, PriceUnit, MoneyUnit, RuleID, OutcomeModelID string }
type C187Slot struct{ DecisionAt, CloseAt int64 }
type C187Condition struct {
	Known, Pass             bool
	ObservedAt, AvailableAt int64
}
type C187Outcome struct {
	Status                            string
	AvailableAt                       int64
	Gross, Fee, Slippage, FundingCost int64 // integer money units; funding may be signed
}
type C187Row struct {
	Identity                       C187Identity
	Slot                           C187Slot
	RiskUnits                      int64
	Direction, Level, Confirmation C187Condition
	Outcome                        C187Outcome
}
type C187Plan struct {
	Identity                    C187Identity
	FrozenAt, Cutoff, RiskUnits int64
	Slots                       []C187Slot
}
type C187Arm struct {
	Name                                                     string
	Expected, Known, Unknown, Flat, NoFill, Filled, Negative int
	KnownNet, KnownFees, KnownSlippage, KnownFunding         int64 // known cohort only
	FullWindowKnown                                          bool
	FullNet, MaxDrawdown, WorstNet                           int64 // valid exclusively when FullWindowKnown
}
type C187Pair struct {
	Name                         string
	Expected, Matched, Unmatched int
	MatchedDelta                 int64 // ablation - all conditions, matched subset only
	Complete                     bool
}
type C187Report struct {
	Identity                    C187Identity
	Scope                       string
	FrozenAt, Cutoff, RiskUnits int64
	Expected, Observed, Missing int
	Arms                        []C187Arm
	Pairs                       []C187Pair
}

func c187Id(s string) bool   { return len(s) > 0 && len(s) <= 128 && strings.TrimSpace(s) == s }
func c187Money(v int64) bool { return v >= -c187MaxMoney && v <= c187MaxMoney }

type c187Result struct {
	known                   bool
	status                  string
	net, fee, slip, funding int64
}

func c187Eval(r C187Row, omit int) c187Result {
	cond := []C187Condition{r.Direction, r.Level, r.Confirmation}
	unknown := false
	for i, c := range cond {
		if i == omit {
			continue
		}
		if c.Known && !c.Pass {
			return c187Result{known: true, status: "FLAT"}
		}
		if !c.Known {
			unknown = true
		}
	}
	if unknown || r.Outcome.Status == C187Unknown {
		return c187Result{}
	}
	if r.Outcome.Status == C187NoFill {
		return c187Result{known: true, status: C187NoFill}
	}
	o := r.Outcome
	return c187Result{true, C187Filled, o.Gross - o.Fee - o.Slippage - o.FundingCost, o.Fee, o.Slippage, o.FundingCost}
}

// C187Ablation compares exactly four preregistered Boolean variants on one
// frozen path. Direction/level/confirmation are supplied hypotheses, not
// reverse-engineered source rules. An explicit synthetic fill/outcome receipt,
// not a quote, is required. No OOS, Alpha, or realized-return claim.
func C187Ablation(p C187Plan, rows []C187Row) (C187Report, error) {
	fail := func() (C187Report, error) { return C187Report{}, errors.New("invalid C187 frozen ablation") }
	id := p.Identity
	for _, s := range []string{id.DatasetVersion, id.Instrument, id.Venue, id.Source, id.PriceUnit, id.MoneyUnit, id.RuleID, id.OutcomeModelID} {
		if !c187Id(s) {
			return fail()
		}
	}
	n := len(p.Slots)
	if (id.Partition != "SYNTHETIC" && id.Partition != "OFFLINE_DEVELOPMENT") || p.FrozenAt <= 0 || p.Cutoff < p.FrozenAt || p.RiskUnits <= 0 || p.RiskUnits > c187MaxMoney || n == 0 || n > c187MaxRows || len(rows) > n {
		return fail()
	}
	prev := p.FrozenAt
	expected := map[C187Slot]bool{}
	for _, s := range p.Slots {
		if s.DecisionAt < prev || s.CloseAt <= s.DecisionAt {
			return fail()
		}
		prev = s.CloseAt
		expected[s] = true
	}
	by := map[C187Slot]C187Row{}
	for _, r := range rows {
		if r.Identity != id || r.RiskUnits != p.RiskUnits || !expected[r.Slot] || r.Slot.DecisionAt > p.Cutoff {
			return fail()
		}
		if _, ok := by[r.Slot]; ok {
			return fail()
		}
		for _, c := range []C187Condition{r.Direction, r.Level, r.Confirmation} {
			if c.Known {
				if c.ObservedAt <= 0 || c.AvailableAt < c.ObservedAt || c.AvailableAt > r.Slot.DecisionAt {
					return fail()
				}
			} else if c.Pass || c.AvailableAt != 0 || c.ObservedAt != 0 {
				return fail()
			}
		}
		o := r.Outcome
		if !c187Money(o.Gross) || !c187Money(o.FundingCost) || o.Fee < 0 || o.Fee > c187MaxMoney || o.Slippage < 0 || o.Slippage > c187MaxMoney {
			return fail()
		}
		switch o.Status {
		case C187Unknown:
			if o.AvailableAt != 0 || o.Gross != 0 || o.Fee != 0 || o.Slippage != 0 || o.FundingCost != 0 {
				return fail()
			}
		case C187NoFill:
			if o.AvailableAt < r.Slot.CloseAt || o.AvailableAt > p.Cutoff || o.Gross != 0 || o.Fee != 0 || o.Slippage != 0 || o.FundingCost != 0 {
				return fail()
			}
		case C187Filled:
			if o.AvailableAt < r.Slot.CloseAt || o.AvailableAt > p.Cutoff {
				return fail()
			}
		default:
			return fail()
		}
		by[r.Slot] = r
	}
	names := []string{"ALL", "WITHOUT_DIRECTION", "WITHOUT_LEVEL", "WITHOUT_CONFIRMATION"}
	out := C187Report{Identity: id, Scope: "SYNTHETIC_ABLATION_NOT_OOS_OR_REALIZED_RETURN", FrozenAt: p.FrozenAt, Cutoff: p.Cutoff, RiskUnits: p.RiskUnits, Expected: n, Observed: len(by), Missing: n - len(by)}
	var equity, peak, dd, worst [4]int64
	for i, name := range names {
		out.Arms = append(out.Arms, C187Arm{Name: name, Expected: n})
		if i > 0 {
			out.Pairs = append(out.Pairs, C187Pair{Name: name, Expected: n})
		}
	}
	for _, slot := range p.Slots {
		r, ok := by[slot]
		var results [4]c187Result
		if ok {
			for i := range results {
				results[i] = c187Eval(r, i-1)
			}
		}
		for i, v := range results {
			a := &out.Arms[i]
			if !v.known {
				a.Unknown++
				continue
			}
			a.Known++
			a.KnownNet += v.net
			a.KnownFees += v.fee
			a.KnownSlippage += v.slip
			a.KnownFunding += v.funding
			switch v.status {
			case "FLAT":
				a.Flat++
			case C187NoFill:
				a.NoFill++
			case C187Filled:
				a.Filled++
			}
			if v.net < 0 {
				a.Negative++
			}
			equity[i] += v.net
			if equity[i] > peak[i] {
				peak[i] = equity[i]
			}
			if peak[i]-equity[i] > dd[i] {
				dd[i] = peak[i] - equity[i]
			}
			if a.Known == 1 || v.net < worst[i] {
				worst[i] = v.net
			}
		}
		for i := 1; i < 4; i++ {
			p := &out.Pairs[i-1]
			if results[0].known && results[i].known {
				p.Matched++
				p.MatchedDelta += results[i].net - results[0].net
			} else {
				p.Unmatched++
			}
		}
	}
	for i := range out.Arms {
		a := &out.Arms[i]
		a.FullWindowKnown = a.Unknown == 0
		if a.FullWindowKnown {
			a.FullNet = equity[i]
			a.MaxDrawdown = dd[i]
			a.WorstNet = worst[i]
		}
	}
	for i := range out.Pairs {
		out.Pairs[i].Complete = out.Pairs[i].Unmatched == 0
	}
	return out, nil
}
