package strategy

import (
	"errors"
	"github.com/huliye24/emergenzix/platform/core/domain"
	"sort"
	"strings"
)

type T900x348KRAClassicC036 struct{}

func (k *T900x348KRAClassicC036) ID() string   { return "C036" }
func (k *T900x348KRAClassicC036) Version() int { return 1 }

// Registry compatibility only. No trading decisions.
func (k *T900x348KRAClassicC036) OnBar(ctx Context, bar domain.Bar) []domain.Decision { return nil }

const c036MaxContracts = 32
const c036MaxUnit int64 = 1000000000
const c036MaxQty int64 = 1000
const C036Unknown = "UNKNOWN"
const C036Filled = "SYNTHETIC_FILL"
const C036NoFill = "NO_FILL"
const C036Settled = "SYNTHETIC_SETTLEMENT"

type C036Identity struct{ Scope, DatasetVersion, Underlying, SpotInstrument, SpotVenue, FuturesVenue, SpotSource, FuturesSource, PriceUnit, QuoteUnit, ExecutionModel, SettlementModel, BasisConvention string }
type C036Contract struct {
	ID       string
	ExpiryAt int64
}
type C036Plan struct {
	Identity                                C036Identity
	FrozenAt, Cutoff, OpenAt, MaxQuoteAgeMS int64
	Quantity                                int64
	SpotSide                                int // +1 long spot/short futures; -1 short spot/long futures
	Contracts                               []C036Contract
	RollAt                                  []int64 // frozen before each old expiry, terminal settles at last expiry
}
type C036Quote struct {
	Instrument                     string
	ObservedAt, AvailableAt, Price int64
	Known                          bool
}
type C036Leg struct {
	Role, Instrument, Status                                      string
	At, AvailableAt, Quantity, Price, FeePerUnit, SlippagePerUnit int64
}
type C036Carry struct {
	Known                    bool
	AvailableAt, CostPerUnit int64
}
type C036Event struct {
	Identity                      C036Identity
	At                            int64
	SpotQuote, OldQuote, NewQuote C036Quote
	Spot, CloseFuture, OpenFuture C036Leg
	Carry                         C036Carry
}
type C036Basis struct {
	Known                                                                    bool
	FutureMinusSpotTicks, RelativeNumerator, RelativeDenominator, ObservedAt int64
}
type C036Position struct {
	ContractID           string
	Quantity, EntryPrice int64
} // positive magnitude, side marked in plan
type C036EventResult struct {
	At                                              int64
	Kind                                            string
	SpotStatus, CloseFutureStatus, OpenFutureStatus string
	OldBasis, NewBasis                              C036Basis
	MarkEquityKnown                                 bool
	MarkEquity                                      int64
	KnownAt                                         int64
}
type C036Report struct {
	Identity                                                                                  C036Identity
	Scope, Status                                                                             string
	FrozenAt, Cutoff, Quantity, MaxQuoteAgeMS                                                 int64
	SpotSide                                                                                  int
	ExpectedEvents, Inspected, Unexamined, UnknownLegs, NoFillLegs, PartialLegs, MissingCarry int
	Complete, FlatNoEntry, ExposureAtPrefixKnown, MarkDrawdownKnown                           bool
	PrefixEventAt, PrefixKnownAt                                                              int64
	SpotOpenQty                                                                               int64
	Futures                                                                                   []C036Position
	Gross, Fees, Slippage, Carry, KnownCashNet                                                int64
	Net, MarkDrawdown                                                                         int64 // only fully closed complete path, and marks complete for DD
	Events                                                                                    []C036EventResult
}

func c036ID(s string) bool  { return len(s) > 0 && len(s) <= 128 && strings.TrimSpace(s) == s }
func c036Pos(x int64) bool  { return x > 0 && x <= c036MaxUnit }
func c036Cost(x int64) bool { return x >= 0 && x <= c036MaxUnit }

type c036EventPlan struct {
	at                 int64
	kind, oldID, newID string
}

// C036BasisStudy analyzes one fixed synthetic spot/linear cash-settled dated
// futures path with unit multiplier, no leverage. Basis is FUTURE-SPOT
// and the relative rational numerator/denominator uses spot as base.
// Actual supplied joint synthetic legs are required at open/roll/settlement;
// partial, missing or no-fill stops the auditable prefix without pretending
// the unmatched quantity vanished. No actual fill, margin or risk-free claim.
func C036BasisStudy(p C036Plan, rows []C036Event) (C036Report, error) {
	fail := func() (C036Report, error) { return C036Report{}, errors.New("invalid frozen C036 basis ledger") }
	id := p.Identity
	for _, s := range []string{id.DatasetVersion, id.Underlying, id.SpotInstrument, id.SpotVenue, id.FuturesVenue, id.SpotSource, id.FuturesSource, id.PriceUnit, id.QuoteUnit, id.ExecutionModel} {
		if !c036ID(s) {
			return fail()
		}
	}
	if id.Scope != "SYNTHETIC_OFFLINE" || id.PriceUnit != "QUOTE_ATOMS_PER_BASE_UNIT" || p.MaxQuoteAgeMS < 0 || p.MaxQuoteAgeMS > 3600000 || id.SettlementModel != "LINEAR_DATED_CASH_UNIT_MULTIPLIER_ONE" || id.BasisConvention != "FUTURE_MINUS_SPOT_OVER_SPOT" || p.FrozenAt <= 0 || p.OpenAt <= p.FrozenAt || p.Cutoff < p.FrozenAt || p.Quantity <= 0 || p.Quantity > c036MaxQty || (p.SpotSide != 1 && p.SpotSide != -1) || len(p.Contracts) == 0 || len(p.Contracts) > c036MaxContracts || len(p.RollAt) != len(p.Contracts)-1 || len(rows) > len(p.Contracts)+1 {
		return fail()
	}
	ids := map[string]bool{}
	var prevExpiry int64
	for _, c := range p.Contracts {
		if !c036ID(c.ID) || c.ID == id.SpotInstrument || ids[c.ID] || c.ExpiryAt <= prevExpiry || c.ExpiryAt <= p.OpenAt {
			return fail()
		}
		ids[c.ID] = true
		prevExpiry = c.ExpiryAt
	}
	schedule := []c036EventPlan{{p.OpenAt, "OPEN", "", p.Contracts[0].ID}}
	prev := p.OpenAt
	for i, at := range p.RollAt {
		if at <= prev || at >= p.Contracts[i].ExpiryAt {
			return fail()
		}
		schedule = append(schedule, c036EventPlan{at, "ROLL", p.Contracts[i].ID, p.Contracts[i+1].ID})
		prev = at
	}
	last := p.Contracts[len(p.Contracts)-1]
	schedule = append(schedule, c036EventPlan{last.ExpiryAt, "SETTLE", last.ID, ""})
	expected := map[int64]c036EventPlan{}
	for _, v := range schedule {
		expected[v.at] = v
	}
	by := map[int64]C036Event{}
	checkQuote := func(q C036Quote, instrument string, at int64) bool {
		if q == (C036Quote{}) {
			return true
		}
		if instrument == "" || q.Instrument != instrument {
			return false
		}
		if !q.Known {
			return q.ObservedAt == 0 && q.AvailableAt == 0 && q.Price == 0
		}
		if q.ObservedAt <= 0 || q.ObservedAt > at || q.AvailableAt < q.ObservedAt {
			return false
		}
		if q.AvailableAt > at || q.AvailableAt > p.Cutoff {
			return true
		}
		return c036Pos(q.Price)
	}
	checkLeg := func(l C036Leg, role, instrument string, at int64) bool {
		if l == (C036Leg{}) {
			return true
		}
		if role == "" || l.Role != role || l.Instrument != instrument || l.At != at {
			return false
		}
		if l.Status == C036Unknown {
			return l.AvailableAt == 0 && l.Quantity == 0 && l.Price == 0 && l.FeePerUnit == 0 && l.SlippagePerUnit == 0
		}
		if l.AvailableAt < at {
			return false
		}
		if l.AvailableAt > p.Cutoff {
			return true
		}
		if l.Status == C036NoFill {
			return role != "FUTURE_SETTLEMENT" && l.Quantity == 0 && l.Price == 0 && l.FeePerUnit == 0 && l.SlippagePerUnit == 0
		}
		if role == "FUTURE_SETTLEMENT" {
			if l.Status != C036Settled {
				return false
			}
		} else if l.Status != C036Filled {
			return false
		}
		return l.Quantity > 0 && l.Quantity <= p.Quantity && c036Pos(l.Price) && c036Cost(l.FeePerUnit) && c036Cost(l.SlippagePerUnit)
	}
	for _, r := range rows {
		e, ok := expected[r.At]
		if !ok || r.Identity != id {
			return fail()
		}
		if _, ok := by[r.At]; ok {
			return fail()
		}
		spotRole, closeRole, openRole := "", "", ""
		switch e.kind {
		case "OPEN":
			spotRole = "SPOT_OPEN"
			openRole = "FUTURE_OPEN"
		case "ROLL":
			closeRole = "FUTURE_CLOSE"
			openRole = "FUTURE_OPEN"
		case "SETTLE":
			spotRole = "SPOT_CLOSE"
			closeRole = "FUTURE_SETTLEMENT"
		}
		if !checkQuote(r.SpotQuote, id.SpotInstrument, e.at) || !checkQuote(r.OldQuote, e.oldID, e.at) || !checkQuote(r.NewQuote, e.newID, e.at) || !checkLeg(r.Spot, spotRole, id.SpotInstrument, e.at) || !checkLeg(r.CloseFuture, closeRole, e.oldID, e.at) || !checkLeg(r.OpenFuture, openRole, e.newID, e.at) {
			return fail()
		}
		if e.kind == "OPEN" {
			if r.Carry != (C036Carry{}) {
				return fail()
			}
		} else if r.Carry.Known {
			if r.Carry.AvailableAt < e.at {
				return fail()
			}
			if r.Carry.AvailableAt <= p.Cutoff && (r.Carry.CostPerUnit < -c036MaxUnit || r.Carry.CostPerUnit > c036MaxUnit) {
				return fail()
			}
		} else if r.Carry.AvailableAt != 0 || r.Carry.CostPerUnit != 0 {
			return fail()
		}
		by[r.At] = r
	}
	out := C036Report{Identity: id, Scope: "SYNTHETIC_BASIS_ROLL_SETTLEMENT_NOT_RISK_FREE_RETURN", Status: C036Unknown, FrozenAt: p.FrozenAt, Cutoff: p.Cutoff, Quantity: p.Quantity, MaxQuoteAgeMS: p.MaxQuoteAgeMS, SpotSide: p.SpotSide, ExpectedEvents: len(schedule), Unexamined: len(schedule), ExposureAtPrefixKnown: true}
	var spotPrice, peak, dd int64
	positions := map[string]C036Position{}
	marksComplete := true
	quoteKnown := func(q C036Quote, at int64) bool {
		return q.Known && q.AvailableAt <= at && q.AvailableAt <= p.Cutoff && at-q.ObservedAt <= p.MaxQuoteAgeMS
	}
	basis := func(a, b C036Quote, at int64) C036Basis {
		if !quoteKnown(a, at) || !quoteKnown(b, at) || a.ObservedAt != b.ObservedAt {
			return C036Basis{}
		}
		d := b.Price - a.Price
		return C036Basis{true, d, d, a.Price, a.ObservedAt}
	}
	summarize := func() {
		out.KnownCashNet = out.Gross - out.Fees - out.Slippage - out.Carry
		for _, c := range p.Contracts {
			if v := positions[c.ID]; v.Quantity > 0 {
				out.Futures = append(out.Futures, v)
			}
		}
	}
	for i, e := range schedule {
		out.Inspected++
		out.Unexamined = out.ExpectedEvents - out.Inspected
		out.PrefixEventAt = e.at
		r, ok := by[e.at]
		ev := C036EventResult{At: e.at, Kind: e.kind, SpotStatus: "NOT_APPLICABLE", CloseFutureStatus: "NOT_APPLICABLE", OpenFutureStatus: "NOT_APPLICABLE"}
		if !ok || e.at > p.Cutoff {
			out.ExposureAtPrefixKnown = false
			out.UnknownLegs += 2
			switch e.kind {
			case "OPEN":
				ev.SpotStatus = C036Unknown
				ev.OpenFutureStatus = C036Unknown
			case "ROLL":
				ev.CloseFutureStatus = C036Unknown
				ev.OpenFutureStatus = C036Unknown
			case "SETTLE":
				ev.SpotStatus = C036Unknown
				ev.CloseFutureStatus = C036Unknown
			}
			ev.KnownAt = out.PrefixKnownAt
			out.Events = append(out.Events, ev)
			summarize()
			return out, nil
		}
		ev.OldBasis = basis(r.SpotQuote, r.OldQuote, e.at)
		ev.NewBasis = basis(r.SpotQuote, r.NewQuote, e.at)
		full := true
		if e.kind != "OPEN" {
			if !r.Carry.Known || r.Carry.AvailableAt > p.Cutoff {
				out.MissingCarry++
				full = false
			} else {
				out.Carry += r.Carry.CostPerUnit * p.Quantity
				if r.Carry.AvailableAt > out.PrefixKnownAt {
					out.PrefixKnownAt = r.Carry.AvailableAt
				}
			}
		}
		apply := func(l C036Leg, role, contract string) string {
			if l == (C036Leg{}) || l.Status == C036Unknown || l.AvailableAt > p.Cutoff {
				out.UnknownLegs++
				out.ExposureAtPrefixKnown = false
				full = false
				return C036Unknown
			}
			if l.AvailableAt > out.PrefixKnownAt {
				out.PrefixKnownAt = l.AvailableAt
			}
			if l.Status == C036NoFill {
				out.NoFillLegs++
				full = false
				return C036NoFill
			}
			if l.Quantity != p.Quantity {
				out.PartialLegs++
				full = false
			}
			out.Fees += l.FeePerUnit * l.Quantity
			out.Slippage += l.SlippagePerUnit * l.Quantity
			switch role {
			case "SPOT_OPEN":
				out.SpotOpenQty = l.Quantity
				spotPrice = l.Price
			case "SPOT_CLOSE":
				out.Gross += int64(p.SpotSide) * (l.Price - spotPrice) * l.Quantity
				out.SpotOpenQty -= l.Quantity
			case "FUTURE_OPEN":
				positions[contract] = C036Position{contract, l.Quantity, l.Price}
			case "FUTURE_CLOSE", "FUTURE_SETTLEMENT":
				v := positions[contract]
				out.Gross -= int64(p.SpotSide) * (l.Price - v.EntryPrice) * l.Quantity
				v.Quantity -= l.Quantity
				positions[contract] = v
			}
			return l.Status
		}
		switch e.kind {
		case "OPEN":
			ev.SpotStatus = apply(r.Spot, "SPOT_OPEN", id.SpotInstrument)
			ev.OpenFutureStatus = apply(r.OpenFuture, "FUTURE_OPEN", e.newID)
		case "ROLL":
			ev.CloseFutureStatus = apply(r.CloseFuture, "FUTURE_CLOSE", e.oldID)
			ev.OpenFutureStatus = apply(r.OpenFuture, "FUTURE_OPEN", e.newID)
		case "SETTLE":
			ev.SpotStatus = apply(r.Spot, "SPOT_CLOSE", id.SpotInstrument)
			ev.CloseFutureStatus = apply(r.CloseFuture, "FUTURE_SETTLEMENT", e.oldID)
		}
		ev.KnownAt = out.PrefixKnownAt
		cash := out.Gross - out.Fees - out.Slippage - out.Carry
		if full {
			equity := cash
			markOK := true
			if out.SpotOpenQty > 0 {
				if !quoteKnown(r.SpotQuote, e.at) {
					markOK = false
				} else {
					equity += int64(p.SpotSide) * (r.SpotQuote.Price - spotPrice) * out.SpotOpenQty
				}
			}
			if e.newID != "" {
				v := positions[e.newID]
				if v.Quantity > 0 {
					if !quoteKnown(r.NewQuote, e.at) || out.SpotOpenQty > 0 && r.NewQuote.ObservedAt != r.SpotQuote.ObservedAt {
						markOK = false
					} else {
						equity -= int64(p.SpotSide) * (r.NewQuote.Price - v.EntryPrice) * v.Quantity
					}
				}
			}
			if markOK {
				ev.MarkEquityKnown = true
				ev.MarkEquity = equity
				if equity > peak {
					peak = equity
				}
				if peak-equity > dd {
					dd = peak - equity
				}
			} else {
				marksComplete = false
			}
		}
		out.Events = append(out.Events, ev)
		if !full {
			// A definite two-leg no-entry is terminal only under the explicit
			// synthetic abort contract; any subsequent supplied rows conflict.
			if i == 0 && ev.SpotStatus == C036NoFill && ev.OpenFutureStatus == C036NoFill {
				for at, row := range by {
					if at <= e.at {
						continue
					}
					for _, leg := range []C036Leg{row.Spot, row.CloseFuture, row.OpenFuture} {
						if leg.AvailableAt <= p.Cutoff && (leg.Status == C036Filled || leg.Status == C036Settled) {
							return fail()
						}
					}
				}
				out.FlatNoEntry = true
				out.Complete = true
				out.Status = "FLAT_NO_ENTRY"
				out.MarkDrawdownKnown = true
			} else {
				out.Status = "UNKNOWN_OR_UNMATCHED_PREFIX"
			}
			summarize()
			return out, nil
		}
	}
	out.Complete = true
	out.Status = "CLOSED_SYNTHETIC_LEDGER"
	summarize()
	out.Net = out.KnownCashNet
	out.MarkDrawdownKnown = marksComplete
	if marksComplete {
		out.MarkDrawdown = dd
	}
	return out, nil
}

const c036MaxCohortPaths = 128
const c036MaxBaselineAtom int64 = 1000000000000000

// A cohort freezes every candidate path and its identical baseline window
// before any observations. Cumulative drawdown is only over chronologically
// nonoverlapping terminal checkpoints, never intrahold or portfolio risk.
type C036CohortPath struct {
	ID   string
	Plan C036Plan
}
type C036CohortPlan struct {
	Identity                   C036Identity
	FrozenAt, Cutoff, Quantity int64
	SpotSide                   int
	BaselineID, BaselineMode   string // FLAT or CALLER_CLOSED_SYNTHETIC
	Paths                      []C036CohortPath
}
type C036BaselineReceipt struct {
	Identity                                 C036Identity
	PathID, ModelID, EvidenceID, Status      string
	OpenAt, EndAt, AvailableAt, Quantity     int64
	Gross, Fee, Slippage, Carry, FailureCost int64
}
type C036CohortRow struct {
	PathID   string
	Events   []C036Event
	Baseline C036BaselineReceipt
}
type C036BaselineResult struct {
	Status                                   string
	Known                                    bool
	Net                                      int64
	Gross, Fee, Slippage, Carry, FailureCost int64
	AvailableAt                              int64
	EvidenceID                               string
}
type C036CohortOutcome struct {
	PathID        string
	OpenAt, EndAt int64
	Candidate     C036Report
	Baseline      C036BaselineResult
	PairedKnown   bool
	PairedDelta   int64
}
type C036CohortStats struct {
	Expected, Known, Unknown, Closed, Flat, NoFill, Failed, Negative int
	KnownNetSum                                                      int64
	KnownWorstSet                                                    bool
	KnownWorst, KnownTailSum                                         int64 // known subset, not complete when FullKnown false
	KnownTailCount                                                   int
	FullKnown                                                        bool
	FullNet, FullCheckpointDrawdown                                  int64 // only complete terminal-window cohort
}
type C036CohortReport struct {
	Identity                                       C036Identity
	Scope, Economics, BaselineID, BaselineMode     string
	FrozenAt, Cutoff, Quantity                     int64
	SpotSide                                       int
	Expected, Observed, Missing, Paired, Unmatched int
	MatchedDelta                                   int64
	MatchedWorstSet                                bool
	MatchedWorstDelta, MatchedTailSum              int64
	MatchedTailCount                               int
	FullPaired                                     bool
	Candidate, Baseline                            C036CohortStats
	Outcomes                                       []C036CohortOutcome
}

func c036CohortMoney(v int64) bool { return v >= -c036MaxBaselineAtom && v <= c036MaxBaselineAtom }
func c036CohortCost(v int64) bool  { return v >= 0 && v <= c036MaxBaselineAtom }

// C036CompareCohort wraps the unchanged one-path ledger. Every expected
// path, cost convention, baseline and window is frozen; an absent path or
// missing caller baseline is UNKNOWN, not a zero. A flat baseline is an
// explicit no-position counterfactual, not an inferred fill. Source/rights
// and any actual return, market or strategy claim stay independently HOLD.
func C036CompareCohort(p C036CohortPlan, rows []C036CohortRow) (C036CohortReport, error) {
	fail := func() (C036CohortReport, error) {
		return C036CohortReport{}, errors.New("invalid frozen C036 paired cohort")
	}
	if !c036ID(p.BaselineID) || p.BaselineID == p.Identity.ExecutionModel || (p.BaselineMode != "FLAT" && p.BaselineMode != "CALLER_CLOSED_SYNTHETIC") || len(p.Paths) == 0 || len(p.Paths) > c036MaxCohortPaths || len(rows) > len(p.Paths) {
		return fail()
	}
	expected := map[string]C036CohortPath{}
	contractExpiry := map[string]int64{}
	previous := p.FrozenAt
	for _, x := range p.Paths {
		v := x.Plan
		if !c036ID(x.ID) || v.Identity != p.Identity || v.FrozenAt != p.FrozenAt || v.Cutoff != p.Cutoff || v.Quantity != p.Quantity || v.SpotSide != p.SpotSide || v.OpenAt < previous || len(v.Contracts) == 0 || len(v.Contracts) > c036MaxContracts {
			return fail()
		}
		if _, ok := expected[x.ID]; ok {
			return fail()
		}
		if _, e := C036BasisStudy(v, nil); e != nil {
			return fail()
		}
		// A contract identity denotes one dated contract in the frozen market/dataset.
		for _, c := range v.Contracts {
			if prior, ok := contractExpiry[c.ID]; ok && prior != c.ExpiryAt {
				return fail()
			}
			contractExpiry[c.ID] = c.ExpiryAt
		}
		previous = v.Contracts[len(v.Contracts)-1].ExpiryAt
		expected[x.ID] = x
	}
	by := map[string]C036CohortRow{}
	for _, r := range rows {
		if _, ok := expected[r.PathID]; !ok {
			return fail()
		}
		if _, ok := by[r.PathID]; ok {
			return fail()
		}
		if p.BaselineMode == "FLAT" && r.Baseline != (C036BaselineReceipt{}) {
			return fail()
		}
		by[r.PathID] = r
	}
	out := C036CohortReport{Identity: p.Identity, Scope: "SYNTHETIC_PAIRED_BASIS_COHORT_NOT_RISK_FREE_OR_REALIZED_RETURN", Economics: "TERMINAL_CHECKPOINT_DRAWDOWN_ONLY_ACTUAL_MARKET_HOLD", BaselineID: p.BaselineID, BaselineMode: p.BaselineMode, FrozenAt: p.FrozenAt, Cutoff: p.Cutoff, Quantity: p.Quantity, SpotSide: p.SpotSide, Expected: len(p.Paths), Observed: len(rows), Missing: len(p.Paths) - len(rows)}
	out.Candidate.Expected = out.Expected
	out.Baseline.Expected = out.Expected
	var known [2][]int64
	var matched []int64
	var equity, peak, dd [2]int64
	evidence := map[string]bool{}
	add := func(i int, s *C036CohortStats, valid bool, status string, failed bool, net int64) {
		if failed {
			s.Failed++
		}
		if !valid {
			s.Unknown++
			return
		}
		s.Known++
		s.KnownNetSum += net
		known[i] = append(known[i], net)
		if !s.KnownWorstSet || net < s.KnownWorst {
			s.KnownWorstSet = true
			s.KnownWorst = net
		}
		if net < 0 {
			s.Negative++
		}
		switch status {
		case "CLOSED_SYNTHETIC_LEDGER", "SYNTHETIC_CLOSED", "FAILED_CLOSED":
			s.Closed++
		case "FLAT", "FLAT_NO_ENTRY":
			s.Flat++
		case "NO_FILL":
			s.NoFill++
		}
		equity[i] += net
		if equity[i] > peak[i] {
			peak[i] = equity[i]
		}
		if peak[i]-equity[i] > dd[i] {
			dd[i] = peak[i] - equity[i]
		}
	}
	for _, x := range p.Paths {
		row, ok := by[x.ID]
		v := x.Plan
		end := v.Contracts[len(v.Contracts)-1].ExpiryAt
		a := C036CohortOutcome{PathID: x.ID, OpenAt: v.OpenAt, EndAt: end, Baseline: C036BaselineResult{Status: C036Unknown}}
		events := []C036Event(nil)
		if ok {
			events = row.Events
		}
		candidate, e := C036BasisStudy(v, events)
		if e != nil {
			return fail()
		}
		a.Candidate = candidate
		if p.BaselineMode == "FLAT" {
			a.Baseline = C036BaselineResult{Status: "FLAT", Known: true}
		} else if ok && row.Baseline != (C036BaselineReceipt{}) && row.Baseline != (C036BaselineReceipt{Status: C036Unknown}) {
			b := row.Baseline
			if b.Identity != p.Identity || b.PathID != x.ID || b.ModelID != p.BaselineID || b.Quantity != v.Quantity || b.OpenAt != v.OpenAt || b.EndAt != end || b.AvailableAt < end {
				return fail()
			}
			// A later baseline receipt is not available for this historical cohort.
			if b.AvailableAt <= p.Cutoff {
				if !c036ID(b.EvidenceID) || evidence[b.EvidenceID] || !c036CohortMoney(b.Gross) || !c036CohortCost(b.Fee) || !c036CohortCost(b.Slippage) || !c036CohortMoney(b.Carry) || !c036CohortCost(b.FailureCost) {
					return fail()
				}
				switch b.Status {
				case "FLAT", "NO_FILL":
					if b.Gross != 0 || b.Fee != 0 || b.Slippage != 0 || b.Carry != 0 || b.FailureCost != 0 {
						return fail()
					}
				case "SYNTHETIC_CLOSED":
					if b.FailureCost != 0 {
						return fail()
					}
				case "FAILED_CLOSED":
				default:
					return fail()
				}
				evidence[b.EvidenceID] = true
				a.Baseline = C036BaselineResult{Status: b.Status, Known: true, Net: b.Gross - b.Fee - b.Slippage - b.Carry - b.FailureCost, Gross: b.Gross, Fee: b.Fee, Slippage: b.Slippage, Carry: b.Carry, FailureCost: b.FailureCost, AvailableAt: b.AvailableAt, EvidenceID: b.EvidenceID}
			}
		}
		failed := !candidate.Complete && (candidate.NoFillLegs > 0 || candidate.PartialLegs > 0)
		status := candidate.Status
		if candidate.FlatNoEntry {
			status = "NO_FILL"
		}
		add(0, &out.Candidate, candidate.Complete, status, failed, candidate.Net)
		add(1, &out.Baseline, a.Baseline.Known, a.Baseline.Status, a.Baseline.Status == "FAILED_CLOSED", a.Baseline.Net)
		if candidate.Complete && a.Baseline.Known {
			a.PairedKnown = true
			a.PairedDelta = candidate.Net - a.Baseline.Net
			out.Paired++
			out.MatchedDelta += a.PairedDelta
			matched = append(matched, a.PairedDelta)
			if !out.MatchedWorstSet || a.PairedDelta < out.MatchedWorstDelta {
				out.MatchedWorstSet = true
				out.MatchedWorstDelta = a.PairedDelta
			}
		} else {
			out.Unmatched++
		}
		out.Outcomes = append(out.Outcomes, a)
	}
	tail := func(v []int64) (int, int64) {
		if len(v) == 0 {
			return 0, 0
		}
		sort.Slice(v, func(i, j int) bool { return v[i] < v[j] })
		n := (len(v) + 9) / 10
		sum := int64(0)
		for _, x := range v[:n] {
			sum += x
		}
		return n, sum
	}
	for i, s := range []*C036CohortStats{&out.Candidate, &out.Baseline} {
		s.KnownTailCount, s.KnownTailSum = tail(known[i])
		s.FullKnown = s.Known == s.Expected
		if s.FullKnown {
			s.FullNet = equity[i]
			s.FullCheckpointDrawdown = dd[i]
		}
	}
	out.MatchedTailCount, out.MatchedTailSum = tail(matched)
	out.FullPaired = out.Unmatched == 0
	return out, nil
}
