package strategy

import (
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"github.com/huliye24/emergenzix/platform/core/domain"
	"sort"
	"strings"
)

// Legacy adapter remains inert. No source strategy rule is verified and no
// comparison creates domain decisions, orders or registrations.
type KRAClassicC216 struct{}

func (*KRAClassicC216) ID() string                                      { return "C216" }
func (*KRAClassicC216) Version() int                                    { return 1 }
func (*KRAClassicC216) OnBar(_ Context, _ domain.Bar) []domain.Decision { return nil }

const c216MaxTrials = 256
const c216MaxSlots = 1024
const c216MaxPrice int64 = 1000000000
const c216MaxQty int64 = 1000
const c216MaxMult int64 = 1000
const c216MaxTime int64 = 253402300799999

// Hypothetical European cash-settled LONG options only. Integer quote ticks
// per underlying unit, multiplied by units/contract and contract count.
// Fees/slippage are predeclared round-trip quote ticks per contract. No
// perpetual substitution, funding (0 for this synthetic option), naked
// shorts, exercise timing optimization or real executable-liquidity claim.
type C216Plan struct {
	Partition, DatasetSHA, SourceSHA, Underlying, MoneyUnit, RuleVersion, FillConvention string
	FrozenAt, Cutoff, Step, FeePerContract, SlippagePerContract, RiskBudget, MaxQty      int64
	Seed                                                                                 uint64
	Slots                                                                                int
	Specs                                                                                []C216Spec
}
type C216Spec struct {
	ID, ContractID, Kind, SettlementRule string
	Start, Expiry, Strike, Multiplier    int64
}
type C216Quote struct {
	At, AvailableAt, PremiumTicks, VolRiskTicks        int64
	PremiumKnown, VolRiskKnown, FillKnown, FillAllowed bool
}
type C216Trial struct {
	Spec                                                           C216Spec
	DatasetSHA, SourceSHA, Underlying, MoneyUnit, RuleVersion      string
	Quotes                                                         []C216Quote
	SettlementKnown                                                bool
	SettlementAt, SettlementAvailableAt, UnderlyingSettlementTicks int64
}
type C216Outcome struct {
	Status                                                               string
	EntryAt, Qty, GrossTicks, CostTicks, NetTicks, MarkPathDrawdownTicks int64
	NetKnown, DrawdownKnown                                              bool
}
type C216TrialResult struct {
	ID                                 string
	Hold, Random, FixedRisk, Candidate C216Outcome
}
type C216Summary struct {
	Expected, Known, Closed, NoFill, NoTrade, Unknown, Loss, DrawdownKnownCount, TailCount int
	NetTicks, WorstTicks, TailSumTicks, WorstMarkPathDrawdownTicks                         int64
	Complete, DrawdownComplete                                                             bool
}
type C216Report struct {
	Scope, Empirical, SourceRuleStatus, EconomicStatus        string
	DatasetSHA, SourceSHA, Underlying, MoneyUnit, RuleVersion string
	Seed                                                      uint64
	Hold, Random, FixedRisk, Candidate                        C216Summary
	PairedKnown                                               int
	PairedComplete                                            bool
	RandomMinusHoldTicks, FixedRiskMinusHoldTicks             int64
	Trials                                                    []C216TrialResult
}

func c216SHA(s string) bool {
	if len(s) != 64 || s == strings.Repeat("0", 64) {
		return false
	}
	for _, c := range s {
		if !(c >= '0' && c <= '9' || c >= 'a' && c <= 'f') {
			return false
		}
	}
	return true
}
func c216ID(s string) bool  { return len(s) > 0 && len(s) <= 128 && strings.TrimSpace(s) == s }
func c216Time(v int64) bool { return v > 0 && v <= c216MaxTime }
func c216Choice(seed uint64, id string, n int) int {
	var s [8]byte
	binary.BigEndian.PutUint64(s[:], seed)
	digest := sha256.Sum256(append(s[:], []byte(id)...))
	// Fixed deterministic pseudorandom baseline; no optimization or filtering
	// by future quote availability/outcomes. Not a statistical randomness claim.
	return int(binary.BigEndian.Uint64(digest[:8]) % uint64(n))
}
func c216Outcome(p C216Plan, t C216Trial, index int, risk bool) C216Outcome {
	q := t.Quotes[index]
	r := C216Outcome{Status: "UNKNOWN", EntryAt: q.At}
	if !q.FillKnown || q.AvailableAt != q.At {
		return r
	}
	if !q.FillAllowed {
		r.Status = "NO_FILL"
		r.NetKnown = true
		r.DrawdownKnown = true
		return r
	}
	if !q.PremiumKnown {
		return r
	}
	qty := int64(1)
	if risk {
		if !q.VolRiskKnown {
			return r
		}
		u := q.PremiumTicks
		if q.VolRiskTicks > u {
			u = q.VolRiskTicks
		}
		// Caller supplied point-in-time synthetic per-unit volatility-risk proxy;
		// risk denominator is at least the long premium plus all fixed costs.
		per := u*t.Spec.Multiplier + p.FeePerContract + p.SlippagePerContract
		qty = p.RiskBudget / per
		if qty > p.MaxQty {
			qty = p.MaxQty
		}
		if qty == 0 {
			r.Status = "NO_TRADE_BUDGET"
			r.NetKnown = true
			r.DrawdownKnown = true
			return r
		}
	}
	r.Qty = qty
	r.Status = "OPEN_UNKNOWN"
	if !t.SettlementKnown || t.SettlementAvailableAt > p.Cutoff {
		return r
	}
	payoff := t.UnderlyingSettlementTicks - t.Spec.Strike
	if t.Spec.Kind == "PUT" {
		payoff = -payoff
	}
	if payoff < 0 {
		payoff = 0
	}
	r.GrossTicks = (payoff - q.PremiumTicks) * t.Spec.Multiplier * qty
	r.CostTicks = (p.FeePerContract + p.SlippagePerContract) * qty
	r.NetTicks = r.GrossTicks - r.CostTicks
	r.Status = "CLOSED"
	r.NetKnown = true
	// Synthetic mark-to-premium path, all roundtrip costs reserved at entry.
	// No real executable quotes/equity; missing/late marks leave drawdown unknown,
	// without erasing known terminal net.
	peak := int64(0)
	dd := r.CostTicks
	for j := index + 1; j < len(t.Quotes); j++ {
		mark := t.Quotes[j]
		if !mark.PremiumKnown || mark.AvailableAt != mark.At {
			return r
		}
		equity := (mark.PremiumTicks-q.PremiumTicks)*t.Spec.Multiplier*qty - r.CostTicks
		if equity > peak {
			peak = equity
		}
		if peak-equity > dd {
			dd = peak - equity
		}
	}
	if r.NetTicks > peak {
		peak = r.NetTicks
	}
	if peak-r.NetTicks > dd {
		dd = peak - r.NetTicks
	}
	r.MarkPathDrawdownTicks = dd
	r.DrawdownKnown = true
	return r
}
func c216Summary(a []C216Outcome) C216Summary {
	r := C216Summary{Expected: len(a)}
	nets := make([]int64, 0, len(a))
	var total, worstDD int64
	for _, x := range a {
		switch x.Status {
		case "CLOSED":
			r.Closed++
		case "NO_FILL":
			r.NoFill++
		case "NO_TRADE_BUDGET":
			r.NoTrade++
		default:
			r.Unknown++
		}
		if x.NetKnown {
			r.Known++
			nets = append(nets, x.NetTicks)
			total += x.NetTicks
			if x.NetTicks < 0 {
				r.Loss++
			}
		}
		if x.DrawdownKnown {
			r.DrawdownKnownCount++
			if x.MarkPathDrawdownTicks > worstDD {
				worstDD = x.MarkPathDrawdownTicks
			}
		}
	}
	if r.Expected > 0 && r.Known == r.Expected {
		r.Complete = true
		r.NetTicks = total
		sort.Slice(nets, func(i, j int) bool { return nets[i] < nets[j] })
		r.WorstTicks = nets[0]
		r.TailCount = (len(nets) + 9) / 10
		for _, v := range nets[:r.TailCount] {
			r.TailSumTicks += v
		}
	}
	if r.Expected > 0 && r.DrawdownKnownCount == r.Expected {
		r.DrawdownComplete = true
		r.WorstMarkPathDrawdownTicks = worstDD
	}
	return r
}

// C216Compare runs three explicitly frozen synthetic baseline conventions on
// exactly the same contract and path per trial. Candidate remains UNKNOWN:
// unverified source rule must never be invented. Drawdown is worst synthetic
// mark-path loss across scenarios, never actual account equity.
func C216Compare(p C216Plan, trials []C216Trial) (C216Report, error) {
	bad := func() (C216Report, error) {
		return C216Report{}, errors.New("invalid frozen synthetic option comparison")
	}
	n := len(p.Specs)
	if p.Partition != "SYNTHETIC" || !c216SHA(p.DatasetSHA) || !c216SHA(p.SourceSHA) || !c216ID(p.Underlying) || p.MoneyUnit != "QUOTE_TICKS" || !c216ID(p.RuleVersion) || p.FillConvention != "SYNTHETIC_LONG_OPTION_PREMIUM_CASH_SETTLEMENT" || !c216Time(p.FrozenAt) || !c216Time(p.Cutoff) || p.FrozenAt >= p.Cutoff || p.Step <= 0 || p.Slots < 2 || p.Slots > c216MaxSlots || n < 1 || n > c216MaxTrials || n*p.Slots > 65536 || len(trials) > n || p.MaxQty < 1 || p.MaxQty > c216MaxQty || p.RiskBudget <= 0 || p.RiskBudget > 1000000000000000 {
		return bad()
	}
	for _, x := range []int64{p.FeePerContract, p.SlippagePerContract} {
		if x < 0 || x > c216MaxPrice {
			return bad()
		}
	}
	if p.Step > c216MaxTime/int64(p.Slots) {
		return bad()
	}
	duration := p.Step * int64(p.Slots)
	specs := map[string]C216Spec{}
	contracts := map[string]C216Spec{}
	for _, s := range p.Specs {
		if !c216ID(s.ID) || !c216ID(s.ContractID) || s.Kind != "CALL" && s.Kind != "PUT" || s.SettlementRule != "EUROPEAN_CASH_LONG" || !c216Time(s.Start) || !c216Time(s.Expiry) || s.Start <= p.FrozenAt || s.Start > p.Cutoff-duration || s.Expiry != s.Start+duration || s.Strike <= 0 || s.Strike > c216MaxPrice || s.Multiplier < 1 || s.Multiplier > c216MaxMult {
			return bad()
		}
		if _, ok := specs[s.ID]; ok {
			return bad()
		}
		// One trial per canonical contract: repeated IDs would inflate the cohort or
		// introduce contradictory quotes in the same frozen synthetic world.
		if _, ok := contracts[s.ContractID]; ok {
			return bad()
		}
		specs[s.ID] = s
		contracts[s.ContractID] = s
	}
	by := map[string]C216Trial{}
	// All trials share the plan's dataset, underlying and source. A known
	// settlement at the same expiry must therefore be one price and arrival.
	// Do not impute a missing settlement from another option.
	settlements := map[int64][2]int64{}
	for _, t := range trials {
		s, ok := specs[t.Spec.ID]
		if !ok || t.Spec != s || t.DatasetSHA != p.DatasetSHA || t.SourceSHA != p.SourceSHA || t.Underlying != p.Underlying || t.MoneyUnit != p.MoneyUnit || t.RuleVersion != p.RuleVersion || len(t.Quotes) != p.Slots {
			return bad()
		}
		if _, dup := by[s.ID]; dup {
			return bad()
		}
		if t.SettlementKnown {
			if t.SettlementAt != s.Expiry || !c216Time(t.SettlementAvailableAt) || t.SettlementAvailableAt < t.SettlementAt || t.UnderlyingSettlementTicks < 0 || t.UnderlyingSettlementTicks > c216MaxPrice {
				return bad()
			}
			key := [2]int64{t.UnderlyingSettlementTicks, t.SettlementAvailableAt}
			if prior, exists := settlements[s.Expiry]; exists && prior != key {
				return bad()
			}
			settlements[s.Expiry] = key
		} else if t.SettlementAt != 0 || t.SettlementAvailableAt != 0 || t.UnderlyingSettlementTicks != 0 {
			return bad()
		}
		for i, q := range t.Quotes {
			if q.At != s.Start+int64(i)*p.Step || q.PremiumKnown && (q.PremiumTicks < 0 || q.PremiumTicks > c216MaxPrice) || !q.PremiumKnown && q.PremiumTicks != 0 || q.VolRiskKnown && (q.VolRiskTicks <= 0 || q.VolRiskTicks > c216MaxPrice) || !q.VolRiskKnown && q.VolRiskTicks != 0 || !q.FillKnown && q.FillAllowed {
				return bad()
			}
			if q.PremiumKnown || q.VolRiskKnown || q.FillKnown {
				if !c216Time(q.AvailableAt) || q.AvailableAt < q.At {
					return bad()
				}
			} else if q.AvailableAt != 0 {
				return bad()
			}
			// Zero premium can be a mark but not a synthetic entry fill under this convention.
			if q.PremiumKnown && q.PremiumTicks == 0 && q.FillAllowed {
				return bad()
			}
		}
		by[s.ID] = t
	}
	out := C216Report{Scope: "SYNTHETIC_LONG_EUROPEAN_OPTION_PAIRED_BASELINES", Empirical: "HOLD", SourceRuleStatus: "UNKNOWN_UNVERIFIED_SOURCE", EconomicStatus: "SYNTHETIC_CONVENTION_ONLY", DatasetSHA: p.DatasetSHA, SourceSHA: p.SourceSHA, Underlying: p.Underlying, MoneyUnit: p.MoneyUnit, RuleVersion: p.RuleVersion, Seed: p.Seed}
	hold, random, risk, candidate := make([]C216Outcome, 0, n), make([]C216Outcome, 0, n), make([]C216Outcome, 0, n), make([]C216Outcome, 0, n)
	var dr, df int64
	for _, s := range p.Specs {
		r := C216TrialResult{ID: s.ID, Hold: C216Outcome{Status: "UNKNOWN"}, Random: C216Outcome{Status: "UNKNOWN"}, FixedRisk: C216Outcome{Status: "UNKNOWN"}, Candidate: C216Outcome{Status: "UNKNOWN_SOURCE_RULE"}}
		if t, ok := by[s.ID]; ok {
			r.Hold = c216Outcome(p, t, 0, false)
			r.Random = c216Outcome(p, t, c216Choice(p.Seed, s.ID, p.Slots), false)
			r.FixedRisk = c216Outcome(p, t, 0, true)
		}
		if r.Hold.NetKnown && r.Random.NetKnown && r.FixedRisk.NetKnown {
			out.PairedKnown++
			dr += r.Random.NetTicks - r.Hold.NetTicks
			df += r.FixedRisk.NetTicks - r.Hold.NetTicks
		}
		out.Trials = append(out.Trials, r)
		hold = append(hold, r.Hold)
		random = append(random, r.Random)
		risk = append(risk, r.FixedRisk)
		candidate = append(candidate, r.Candidate)
	}
	out.Hold = c216Summary(hold)
	out.Random = c216Summary(random)
	out.FixedRisk = c216Summary(risk)
	out.Candidate = c216Summary(candidate)
	if out.PairedKnown == n {
		out.PairedComplete = true
		out.RandomMinusHoldTicks = dr
		out.FixedRiskMinusHoldTicks = df
	}
	return out, nil
}
