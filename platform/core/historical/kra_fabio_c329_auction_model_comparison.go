package historical

import (
	"errors"
	"github.com/huliye24/emergenzix/platform/core/ledger"
	"math/big"
	"sort"
	"strings"
)

const KRAFABIOC329MaxOpportunities = 4096
const KRAFABIOC329MaxScenarios = 8
const KRAFABIOC329MaxMoney int64 = 1000000000000
const KRAFABIOC329MaxEquityPoints = 100000

// All monetary fields are signed integer micro-units of one declared quote
// currency. Positive fees/funding are costs; negative values are rebates or
// funding received. This primitive consumes already evaluated synthetic ledgers;
// it never generates signals, matches fills, or estimates executable liquidity.
type KRAFABIOC329Plan struct {
	DatasetSHA, WorldSHA, Partition, MoneyUnit, DataMode, MissingPolicy string
	Start, End, Cutoff, RiskBudget, InitialEquity                       int64
	FundingConvention, MarkVersion                                      string
	Scenarios                                                           []string  // includes BASE and at least one preregistered stress
	ModelVersions                                                       [5]string // IVB, LVN, FAILURE, PRICE, NO_TRADE
	Opportunities                                                       []KRAFABIOC329Opportunity
	FundingTimes                                                        []int64 // frozen expected settlement ticks
	EquityTimes                                                         []int64 // optional common expected equity mark grid
}
type KRAFABIOC329Opportunity struct {
	ID, Regime              string
	DecisionAt, AvailableAt int64
	DataKnown               bool
}
type KRAFABIOC329Row struct {
	DatasetSHA, WorldSHA, MoneyUnit, DataMode, MissingPolicy, Scenario, Model, ModelVersion, OpportunityID string
	DecisionAt, ReceiptAt                                                                                  int64
	Intent, Fill                                                                                           string // CANDIDATE/REJECT/ABSTAIN; FULL/PARTIAL/NONE
	RequestedQty, FilledQty, FillAt, ExitAt, RiskBudget, RiskUsed                                          int64
	GrossKnown, CostKnown, TurnoverKnown                                                                   bool
	Gross, Fee, Funding, Spread, Slippage, Turnover                                                        int64
	FundingExpected, FundingObserved                                                                       int64
	FundingCharges                                                                                         []KRAFABIOC329Funding
}
type KRAFABIOC329Funding struct{ At, AvailableAt, Cost int64 }
type KRAFABIOC329EquityPoint struct{ At, AvailableAt, Equity int64 }
type KRAFABIOC329EquityPath struct {
	WorldSHA, Scenario, Model                                        string
	DatasetSHA, MoneyUnit, ModelVersion, MarkVersion, MarkReceiptSHA string
	MarkVerified                                                     bool // caller attestation, not independent verification
	Complete                                                         bool
	Points                                                           []KRAFABIOC329EquityPoint
}
type KRAFABIOC329ModelResult struct {
	// Legacy float fields retained for source compatibility. MaxDrawdown=-1
	// is an invalid fraction sentinel when DrawdownStatus=UNKNOWN. A true
	// zero drawdown requires a complete caller-attested synthetic mark path.
	// NetProfit requires NetKnown==Expected>0; integer micros are canonical.
	NetProfit, MaxDrawdown                                                                         float64
	Status, DrawdownStatus                                                                         string
	Expected, Observed, DataKnown, Candidate, Rejected, Abstained, Full, Partial, Unfilled         int
	GrossKnown, NetKnown, TurnoverKnown, HoldKnown, DelayKnown, Win, Loss, Flat                    int
	GrossMicros, NetMicros, FeeMicros, FundingMicros, SpreadMicros, SlippageMicros, TurnoverMicros int64
	GainsMicros, LossMicros, WorstNetMicros, TailDecileMeanMicros                                  int64
	TailCount                                                                                      int
	ProfitLossRatio, AverageWinLossRatio, TailDecileMeanExact, DrawdownFraction                    string
	TotalHoldMillis, TotalDelayMillis                                                              int64
}
type KRAFABIOC329Difference struct {
	Scenario, Model, Reference string
	Expected, Paired           int
	DifferenceMicros           int64
	Status                     string
}
type KRAFABIOC329Group struct {
	Scenario, Model string
	Result          KRAFABIOC329ModelResult
}
type KRAFABIOC329Report struct {
	Status, DatasetSHA, WorldSHA, MoneyUnit, DataMode, Empirical, ExecutableLiquidity string
	ExpectedRows, ObservedRows, MissingRows                                           int
	Groups                                                                            []KRAFABIOC329Group
	Paired, Stress                                                                    []KRAFABIOC329Difference
}

func KRAFABIOC329Models() [5]string { return [5]string{"IVB", "LVN", "FAILURE", "PRICE", "NO_TRADE"} }
func KRAFABIOC329ID(s string) bool  { return len(s) > 0 && len(s) <= 128 && strings.TrimSpace(s) == s }
func KRAFABIOC329SHA(s string) bool {
	if len(s) != 64 {
		return false
	}
	for _, c := range s {
		if !(c >= '0' && c <= '9' || c >= 'a' && c <= 'f') {
			return false
		}
	}
	return true
}
func KRAFABIOC329Money(v int64) bool            { return v >= -KRAFABIOC329MaxMoney && v <= KRAFABIOC329MaxMoney }
func KRAFABIOC329Key(s, m, id string) [3]string { return [3]string{s, m, id} }
func KRAFABIOC329Net(r KRAFABIOC329Row) (int64, bool) {
	if r.Fill == "NONE" {
		return 0, true
	}
	if !r.GrossKnown || !r.CostKnown || r.FundingObserved != r.FundingExpected {
		return 0, false
	}
	return r.Gross - r.Fee - r.Funding - r.Spread - r.Slippage, true
}

// Legacy one-ledger adapter cannot establish five identical opportunity
// universes; return explicitly UNKNOWN, never fabricated zero performance.
func KRAFABIOC329CompareModels(_ *ledger.Book) map[string]KRAFABIOC329ModelResult {
	out := map[string]KRAFABIOC329ModelResult{}
	for _, m := range KRAFABIOC329Models() {
		out[m] = KRAFABIOC329ModelResult{Status: "UNKNOWN", DrawdownStatus: "UNKNOWN", MaxDrawdown: -1}
	}
	return out
}

// KRAFABIOC329Audit compares the exact five-arm/scenario census. Missing rows
// prevent all aggregate comparisons, never a selected subset. Each row carries
// the frozen world and opportunity IDs, normalized model version, decision and
// retrospective receipt times. Price-only is never executable order flow.
func KRAFABIOC329Audit(p KRAFABIOC329Plan, rows []KRAFABIOC329Row, paths []KRAFABIOC329EquityPath) (KRAFABIOC329Report, error) {
	bad := KRAFABIOC329Report{Status: "INVALID", Empirical: "HOLD", ExecutableLiquidity: "HOLD"}
	fail := func() (KRAFABIOC329Report, error) { return bad, errors.New("invalid frozen comparison") }
	n := len(p.Opportunities)
	models := KRAFABIOC329Models()
	if !KRAFABIOC329SHA(p.DatasetSHA) || !KRAFABIOC329SHA(p.WorldSHA) || p.Partition != "SYNTHETIC" || !KRAFABIOC329ID(p.MoneyUnit) || (p.DataMode != "PRICE_ONLY" && p.DataMode != "L2_AND_TRADES") || p.MissingPolicy != "NO_IMPUTATION" || p.FundingConvention != "FILL_OPEN_EXIT_CLOSED" || p.MarkVersion != "" && !KRAFABIOC329ID(p.MarkVersion) || p.Start <= 0 || p.End <= p.Start || p.Cutoff < p.End || p.Cutoff-p.Start > 315360000000 || p.RiskBudget <= 0 || p.RiskBudget > KRAFABIOC329MaxMoney || p.InitialEquity <= 0 || p.InitialEquity > KRAFABIOC329MaxMoney || n > KRAFABIOC329MaxOpportunities || len(p.Scenarios) < 2 || len(p.Scenarios) > KRAFABIOC329MaxScenarios || len(rows) > n*len(p.Scenarios)*len(models) || len(paths) > len(p.Scenarios)*len(models) || len(p.FundingTimes) > 4096 || len(p.EquityTimes) > KRAFABIOC329MaxEquityPoints {
		return fail()
	}
	for i, t := range p.FundingTimes {
		if t < p.Start || t > p.End || i > 0 && t <= p.FundingTimes[i-1] {
			return fail()
		}
	}
	if len(p.EquityTimes) > 0 {
		if len(p.EquityTimes) < 2 || p.EquityTimes[0] != p.Start || p.EquityTimes[len(p.EquityTimes)-1] != p.End {
			return fail()
		}
		for i, t := range p.EquityTimes {
			if i > 0 && t <= p.EquityTimes[i-1] {
				return fail()
			}
		}
	}
	scenarios := map[string]bool{}
	for _, s := range p.Scenarios {
		if !KRAFABIOC329ID(s) || scenarios[s] {
			return fail()
		}
		scenarios[s] = true
	}
	if !scenarios["BASE"] {
		return fail()
	}
	versions := map[string]string{}
	for i, m := range models {
		if !KRAFABIOC329ID(p.ModelVersions[i]) {
			return fail()
		}
		versions[m] = p.ModelVersions[i]
	}
	opportunities := map[string]KRAFABIOC329Opportunity{}
	for _, o := range p.Opportunities {
		if !KRAFABIOC329ID(o.ID) || (o.Regime != "TREND" && o.Regime != "RANGE" && o.Regime != "UNKNOWN") || o.DecisionAt < p.Start || o.DecisionAt >= p.End || o.AvailableAt < 0 || (o.DataKnown && (o.AvailableAt <= 0 || o.AvailableAt > o.DecisionAt)) || (!o.DataKnown && o.AvailableAt != 0) {
			return fail()
		}
		if _, ok := opportunities[o.ID]; ok {
			return fail()
		}
		opportunities[o.ID] = o
	}
	by := map[[3]string]KRAFABIOC329Row{}
	totalCharges := 0
	for _, r := range rows {
		if len(r.FundingCharges) > 200000-totalCharges {
			return fail()
		}
		totalCharges += len(r.FundingCharges)
		o, ok := opportunities[r.OpportunityID]
		v, modelOK := versions[r.Model]
		key := KRAFABIOC329Key(r.Scenario, r.Model, r.OpportunityID)
		if !ok || !modelOK || !scenarios[r.Scenario] || r.WorldSHA != p.WorldSHA || r.DatasetSHA != p.DatasetSHA || r.MoneyUnit != p.MoneyUnit || r.DataMode != p.DataMode || r.MissingPolicy != p.MissingPolicy || r.RiskBudget != p.RiskBudget || r.RiskUsed < 0 || r.RiskUsed > p.RiskBudget || r.ModelVersion != v || r.DecisionAt != o.DecisionAt || r.ReceiptAt < r.DecisionAt || r.ReceiptAt > p.Cutoff || r.RequestedQty < 0 || r.RequestedQty > KRAFABIOC329MaxMoney || r.FilledQty < 0 || r.FilledQty > r.RequestedQty || r.FundingExpected < 0 || r.FundingExpected > 100000 || r.FundingObserved < 0 || r.FundingObserved > r.FundingExpected || int64(len(r.FundingCharges)) != r.FundingObserved {
			return fail()
		}
		if _, dup := by[key]; dup {
			return fail()
		}
		if r.Intent != "CANDIDATE" && r.Intent != "REJECT" && r.Intent != "ABSTAIN" {
			return fail()
		}
		if (r.Intent == "CANDIDATE") != (r.RequestedQty > 0) || (!o.DataKnown && r.Intent == "CANDIDATE") {
			return fail()
		}
		if r.Model == "NO_TRADE" && (r.Intent != "ABSTAIN" || r.Fill != "NONE") {
			return fail()
		}
		for _, x := range []int64{r.Gross, r.Fee, r.Funding, r.Spread, r.Slippage, r.Turnover} {
			if !KRAFABIOC329Money(x) {
				return fail()
			}
		}
		if r.Spread < 0 || r.Slippage < 0 || r.Turnover < 0 || (!r.GrossKnown && r.Gross != 0) || (!r.CostKnown && (r.Fee != 0 || r.Funding != 0 || r.Spread != 0 || r.Slippage != 0)) || (!r.TurnoverKnown && r.Turnover != 0) {
			return fail()
		}
		switch r.Fill {
		case "NONE":
			if r.RiskUsed != 0 || r.FilledQty != 0 || r.FillAt != 0 || r.ExitAt != 0 || r.Gross != 0 || r.Fee != 0 || r.Funding != 0 || r.Spread != 0 || r.Slippage != 0 || r.Turnover != 0 || r.FundingExpected != 0 || r.FundingObserved != 0 {
				return fail()
			}
		case "FULL", "PARTIAL":
			if r.Intent != "CANDIDATE" || r.RiskUsed <= 0 || r.FilledQty <= 0 || (r.Fill == "FULL" && r.FilledQty != r.RequestedQty) || (r.Fill == "PARTIAL" && r.FilledQty >= r.RequestedQty) || r.FillAt < r.DecisionAt || r.FillAt >= p.End || r.ReceiptAt < r.FillAt || r.ExitAt != 0 && (r.ExitAt < r.FillAt || r.ExitAt > p.End || r.ReceiptAt < r.ExitAt) || r.ExitAt == 0 && r.GrossKnown {
				return fail()
			}
		default:
			return fail()
		}
		if r.Fill != "NONE" {
			// Frozen synthetic convention: the fill tick is excluded, the exit tick
			// included. Actual venue event order is unknown and never inferred.
			end := r.ExitAt
			if end == 0 {
				end = p.End
			}
			left := sort.Search(len(p.FundingTimes), func(i int) bool { return p.FundingTimes[i] > r.FillAt })
			right := sort.Search(len(p.FundingTimes), func(i int) bool { return p.FundingTimes[i] > end })
			expected := p.FundingTimes[left:right]
			if r.FundingExpected != int64(len(expected)) {
				return fail()
			}
			var sum int64
			last := int64(0)
			for _, f := range r.FundingCharges {
				idx := sort.Search(len(expected), func(i int) bool { return expected[i] >= f.At })
				if idx == len(expected) || expected[idx] != f.At || f.At <= last || f.AvailableAt < f.At || f.AvailableAt > r.ReceiptAt || !KRAFABIOC329Money(f.Cost) {
					return fail()
				}
				last = f.At
				sum += f.Cost
			}
			if r.CostKnown && sum != r.Funding || !r.CostKnown && len(r.FundingCharges) > 0 {
				return fail()
			}
		}
		by[key] = r
	}
	eq := map[[2]string]KRAFABIOC329EquityPath{}
	totalPoints := 0
	for _, x := range paths {
		key := [2]string{x.Scenario, x.Model}
		_, ok := versions[x.Model]
		if x.WorldSHA != p.WorldSHA || x.DatasetSHA != p.DatasetSHA || x.MoneyUnit != p.MoneyUnit || x.ModelVersion != versions[x.Model] || x.MarkVersion != p.MarkVersion || !scenarios[x.Scenario] || !ok || len(x.Points) > KRAFABIOC329MaxEquityPoints-totalPoints {
			return fail()
		}
		if _, dup := eq[key]; dup {
			return fail()
		}
		totalPoints += len(x.Points)
		if !x.Complete && len(x.Points) != 0 || x.MarkVerified && (!x.Complete || !KRAFABIOC329SHA(x.MarkReceiptSHA) || !KRAFABIOC329ID(x.MarkVersion)) || !x.MarkVerified && x.MarkReceiptSHA != "" {
			return fail()
		}
		for i, v := range x.Points {
			if v.At < p.Start || v.At > p.End || v.AvailableAt < v.At || v.AvailableAt > p.Cutoff || v.Equity < 0 || v.Equity > KRAFABIOC329MaxMoney || i > 0 && v.At <= x.Points[i-1].At {
				return fail()
			}
		}
		if x.Complete {
			if len(p.EquityTimes) == 0 || len(x.Points) != len(p.EquityTimes) || x.Points[0].Equity != p.InitialEquity {
				return fail()
			}
			for i, v := range x.Points {
				if v.At != p.EquityTimes[i] {
					return fail()
				}
			}
		}
		eq[key] = x
	}
	out := KRAFABIOC329Report{Status: "UNKNOWN", DatasetSHA: p.DatasetSHA, WorldSHA: p.WorldSHA, MoneyUnit: p.MoneyUnit, DataMode: p.DataMode, Empirical: "HOLD", ExecutableLiquidity: "HOLD", ExpectedRows: n * len(p.Scenarios) * len(models), ObservedRows: len(rows)}
	out.MissingRows = out.ExpectedRows - out.ObservedRows
	if n == 0 || out.MissingRows != 0 {
		return out, nil
	}
	ss := append([]string(nil), p.Scenarios...)
	sort.Strings(ss)
	ids := make([]string, 0, n)
	for id := range opportunities {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	out.Status = "SYNTHETIC_COMPARISON_ONLY"
	for _, s := range ss {
		for _, m := range models {
			r := KRAFABIOC329ModelResult{Expected: n, Observed: n, Status: "NET_KNOWN_DRAWDOWN_UNKNOWN", DrawdownStatus: "UNKNOWN", MaxDrawdown: -1}
			netValues := make([]int64, 0, n)
			for _, id := range ids {
				row := by[KRAFABIOC329Key(s, m, id)]
				o := opportunities[id]
				if o.DataKnown {
					r.DataKnown++
				}
				switch row.Intent {
				case "CANDIDATE":
					r.Candidate++
				case "REJECT":
					r.Rejected++
				case "ABSTAIN":
					r.Abstained++
				}
				switch row.Fill {
				case "FULL":
					r.Full++
				case "PARTIAL":
					r.Partial++
				case "NONE":
					r.Unfilled++
				}
				if row.Fill == "NONE" || row.GrossKnown {
					r.GrossKnown++
					r.GrossMicros += row.Gross
				}
				if row.Fill == "NONE" || row.TurnoverKnown {
					r.TurnoverKnown++
					r.TurnoverMicros += row.Turnover
				}
				if row.Fill != "NONE" {
					r.DelayKnown++
					r.TotalDelayMillis += row.FillAt - row.DecisionAt
					if row.ExitAt != 0 {
						r.HoldKnown++
						r.TotalHoldMillis += row.ExitAt - row.FillAt
					}
				}
				if net, ok := KRAFABIOC329Net(row); ok {
					r.NetKnown++
					r.NetMicros += net
					netValues = append(netValues, net)
					r.FeeMicros += row.Fee
					r.FundingMicros += row.Funding
					r.SpreadMicros += row.Spread
					r.SlippageMicros += row.Slippage
					if net > 0 {
						r.Win++
						r.GainsMicros += net
					} else if net < 0 {
						r.Loss++
						r.LossMicros -= net
					} else {
						r.Flat++
					}
				}
			}
			if r.NetKnown == n {
				r.NetProfit = float64(r.NetMicros) / 1e6
				if r.LossMicros > 0 {
					r.ProfitLossRatio = big.NewRat(r.GainsMicros, r.LossMicros).RatString()
					if r.Win > 0 {
						a := new(big.Rat).Quo(big.NewRat(r.GainsMicros, int64(r.Win)), big.NewRat(r.LossMicros, int64(r.Loss)))
						r.AverageWinLossRatio = a.RatString()
					}
				}
				sort.Slice(netValues, func(i, j int) bool { return netValues[i] < netValues[j] })
				r.WorstNetMicros = netValues[0]
				r.TailCount = (n + 9) / 10
				for _, v := range netValues[:r.TailCount] {
					r.TailDecileMeanMicros += v
				}
				r.TailDecileMeanExact = big.NewRat(r.TailDecileMeanMicros, int64(r.TailCount)).RatString()
				r.TailDecileMeanMicros /= int64(r.TailCount)
			} else {
				r.Status = "UNKNOWN"
				out.Status = "UNKNOWN"
			}
			xp, has := eq[[2]string{s, m}]
			if has && xp.Complete && r.NetKnown == n {
				if xp.Points[len(xp.Points)-1].Equity-p.InitialEquity != r.NetMicros {
					return fail()
				}
				// No fills means no positions, fees, or external cash flows in this
				// synthetic ledger; any nonconstant path is contradictory.
				if r.Unfilled == n {
					for _, v := range xp.Points {
						if v.Equity != p.InitialEquity {
							return fail()
						}
					}
				}
				if xp.MarkVerified {
					peak := p.InitialEquity
					maxDD := new(big.Rat)
					for _, v := range xp.Points {
						if v.Equity > peak {
							peak = v.Equity
						}
						dd := big.NewRat(peak-v.Equity, peak)
						if dd.Cmp(maxDD) > 0 {
							maxDD.Set(dd)
						}
					}
					r.DrawdownFraction = maxDD.RatString()
					r.MaxDrawdown, _ = maxDD.Float64()
					r.DrawdownStatus = "SYNTHETIC_MARKS_ATTESTED"
					r.Status = "OK"
				}
			}
			out.Groups = append(out.Groups, KRAFABIOC329Group{s, m, r})
		}
	}
	difference := func(s, m, refS, refM string) KRAFABIOC329Difference {
		d := KRAFABIOC329Difference{Scenario: s, Model: m, Reference: refS + "/" + refM, Expected: n, Status: "UNKNOWN"}
		for _, id := range ids {
			x, xk := KRAFABIOC329Net(by[KRAFABIOC329Key(s, m, id)])
			y, yk := KRAFABIOC329Net(by[KRAFABIOC329Key(refS, refM, id)])
			if xk && yk {
				d.Paired++
				d.DifferenceMicros += x - y
			}
		}
		if d.Paired == n {
			d.Status = "OK"
		} else {
			out.Status = "UNKNOWN"
		}
		return d
	}
	for _, s := range ss {
		for _, m := range models[:3] {
			for _, ref := range []string{"PRICE", "NO_TRADE"} {
				out.Paired = append(out.Paired, difference(s, m, s, ref))
			}
		}
		if s != "BASE" {
			for _, m := range models {
				out.Stress = append(out.Stress, difference(s, m, "BASE", m))
			}
		}
	}
	return out, nil
}
