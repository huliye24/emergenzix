package strategy

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"math"
	"math/big"
	"sort"
	"strings"
)

const KILQB05MaxRows = 256

type KILQB05Contract struct {
	Estimand, Metric, Unit, CostPolicy, DecisionModel string
	Budget                                            int64
}
type KILQB05Slot struct {
	ID, Seed, Dataset, Window, Source string
	Start, End                        int64
}
type KILQB05Plan struct {
	Scope, ProgramSHA, ConfigSHA, SelectionRule string
	FrozenAt, Cutoff                            int64
	SearchContract, ConfirmContract             KILQB05Contract
	Search, Confirm                             []KILQB05Slot
	K, TailK, MinConfirm                        int
	BaseReward, Beta                            float64
}
type KILQB05Attempt struct {
	PlanSHA, ProgramSHA, ConfigSHA, Role, Receipt, Status string
	Contract                                              KILQB05Contract
	Slot                                                  KILQB05Slot
	AvailableAt                                           int64
	Reward                                                float64
}

// Selection is an explicitly supplied synthetic receipt, not authentication.
type KILQB05Selection struct {
	PlanSHA, ProgramSHA, ConfigSHA, SelectionRule, SearchLedgerSHA, ReceiptSHA string
	AvailableAt                                                                int64
}
type KILQB05Summary struct {
	Expected, Received, Valid, Failed, SemanticFailed, InfrastructureFailed, Unknown, Missing int
	MeanKnown, DispersionKnown, LowerKnown                                                    bool
	Mean, SampleStd, LowerTailMean, Worst                                                     float64
}
type KILQB05Report struct {
	Status, Interpretation, GapStatus, SearchScoreEstimand     string
	Search, Confirmation                                       KILQB05Summary
	SearchScoreKnown, GapKnown, ActualVerified, SelectionKnown bool
	SearchLedgerSHA, SelectionReceiptSHA                       string
	SelectionAt                                                int64
	SearchScore, MatchedMeanGap                                float64
}

func kilQB05id(s string) bool {
	return len(s) > 0 && len(s) <= 128 && strings.TrimSpace(s) == s && !strings.ContainsAny(s, "\x00\r\n\t")
}
func kilQB05sha(s string) bool {
	if len(s) != 64 || s == strings.Repeat("0", 64) || s != strings.ToLower(s) {
		return false
	}
	_, e := hex.DecodeString(s)
	return e == nil
}
func kilQB05finite(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }
func kilQB05contract(c KILQB05Contract) bool {
	return kilQB05id(c.Estimand) && kilQB05id(c.Metric) && kilQB05id(c.Unit) && kilQB05id(c.CostPolicy) && kilQB05id(c.DecisionModel) && c.Budget > 0 && c.Budget <= 1000000000
}
func kilQB05rat(v float64) *big.Rat { return new(big.Rat).SetFloat64(v) }
func kilQB05display(v *big.Rat) (float64, bool) {
	f, _ := v.Float64()
	return f, kilQB05finite(f) && (f != 0 || v.Sign() == 0)
}
func KILQB05PlanDigest(p KILQB05Plan) string {
	if len(p.Search) > KILQB05MaxRows || len(p.Confirm) > KILQB05MaxRows || !kilQB05id(p.Scope) || !kilQB05sha(p.ProgramSHA) || !kilQB05sha(p.ConfigSHA) || !kilQB05id(p.SelectionRule) || !kilQB05contract(p.SearchContract) || !kilQB05contract(p.ConfirmContract) {
		return ""
	}
	for _, a := range [][]KILQB05Slot{p.Search, p.Confirm} {
		for _, v := range a {
			if !kilQB05id(v.ID) || !kilQB05id(v.Seed) || !kilQB05sha(v.Dataset) || !kilQB05sha(v.Window) || !kilQB05id(v.Source) {
				return ""
			}
		}
	}
	b, e := json.Marshal(p)
	if e != nil {
		return ""
	}
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}
func KILQB05SelectionDigest(s KILQB05Selection) string {
	if !kilQB05sha(s.PlanSHA) || !kilQB05sha(s.ProgramSHA) || !kilQB05sha(s.ConfigSHA) || !kilQB05id(s.SelectionRule) || !kilQB05sha(s.SearchLedgerSHA) || s.AvailableAt <= 0 {
		return ""
	}
	s.ReceiptSHA = ""
	b, e := json.Marshal(s)
	if e != nil {
		return ""
	}
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}

// Only called on bounded validated visible search rows.
func kilQB05searchLedger(rows []KILQB05Attempt) string {
	a := append([]KILQB05Attempt(nil), rows...)
	sort.Slice(a, func(i, j int) bool { return a[i].Slot.ID < a[j].Slot.ID })
	b, e := json.Marshal(a)
	if e != nil {
		return ""
	}
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}
func kilQB05mean(v []float64) *big.Rat {
	r := new(big.Rat)
	for _, x := range v {
		r.Add(r, kilQB05rat(x))
	}
	return r.Quo(r, big.NewRat(int64(len(v)), 1))
}
func kilQB05stats(r *KILQB05Summary, v []float64, min, tail int) bool {
	r.Valid = len(v)
	r.Missing = r.Expected - r.Received
	r.Unknown = r.Expected - r.Valid - r.Failed
	if len(v) < min {
		return true
	}
	mean := kilQB05mean(v)
	var ok bool
	r.Mean, ok = kilQB05display(mean)
	if !ok {
		return false
	}
	r.MeanKnown = true
	if len(v) >= 2 {
		ss := new(big.Rat)
		for _, x := range v {
			d := new(big.Rat).Sub(kilQB05rat(x), mean)
			ss.Add(ss, new(big.Rat).Mul(d, d))
		}
		ss.Quo(ss, big.NewRat(int64(len(v)-1), 1))
		f := new(big.Float).SetPrec(256).SetRat(ss)
		f.Sqrt(f)
		r.SampleStd, _ = f.Float64()
		if !kilQB05finite(r.SampleStd) || (r.SampleStd == 0 && ss.Sign() != 0) {
			return false
		}
		r.DispersionKnown = true
	}
	if len(v) >= tail {
		a := append([]float64(nil), v...)
		sort.Float64s(a)
		r.Worst = a[0]
		r.LowerTailMean, ok = kilQB05display(kilQB05mean(a[:tail]))
		if !ok {
			return false
		}
		r.LowerKnown = true
	}
	return true
}

// Search Q is an optimistic Top-K blend, never a mean or a verified return.
// MatchedMeanGap compares ONLY raw search and confirmation means under an
// identical declared estimand/metric/unit/cost/decision/budget, not Q to mean.
// Failure receipts carry no numeric reward; incomplete census remains HOLD.
func KILQB05Audit(p KILQB05Plan, rows []KILQB05Attempt, selection ...KILQB05Selection) (KILQB05Report, error) {
	bad := func() (KILQB05Report, error) {
		return KILQB05Report{Status: "INVALID"}, errors.New("invalid KILQB05 frozen synthetic evidence")
	}
	ns, nc := len(p.Search), len(p.Confirm)
	if p.Scope != "SYNTHETIC_OFFLINE" || !kilQB05sha(p.ProgramSHA) || !kilQB05sha(p.ConfigSHA) || !kilQB05id(p.SelectionRule) || !kilQB05contract(p.SearchContract) || !kilQB05contract(p.ConfirmContract) || p.FrozenAt < 0 || p.Cutoff <= p.FrozenAt || ns < 1 || ns > KILQB05MaxRows || nc < 1 || nc > KILQB05MaxRows || len(rows) > 2*KILQB05MaxRows || len(selection) > 1 || p.K < 1 || p.K > ns || p.TailK < 1 || p.TailK > nc || p.MinConfirm < 1 || p.MinConfirm > nc || !kilQB05finite(p.BaseReward) || !kilQB05finite(p.Beta) || p.Beta < 0 || p.Beta > 1 {
		return bad()
	}
	type entry struct {
		slot     KILQB05Slot
		role     string
		contract KILQB05Contract
	}
	expected := map[string]entry{}
	seeds := map[string]bool{}
	searchData, searchWindows, searchSources := map[string]bool{}, map[string]bool{}, map[string]bool{}
	check := func(s KILQB05Slot) bool {
		return kilQB05id(s.ID) && kilQB05id(s.Seed) && kilQB05sha(s.Dataset) && kilQB05sha(s.Window) && kilQB05id(s.Source) && s.Start > p.FrozenAt && s.End > s.Start && s.End <= p.Cutoff
	}
	for _, s := range p.Search {
		if !check(s) || seeds[s.Seed] {
			return bad()
		}
		if _, ok := expected[s.ID]; ok {
			return bad()
		}
		seeds[s.Seed] = true
		searchData[s.Dataset] = true
		searchWindows[s.Window] = true
		searchSources[s.Source] = true
		expected[s.ID] = entry{s, "SEARCH", p.SearchContract}
	}
	earliestConfirm := int64(math.MaxInt64)
	for _, s := range p.Confirm {
		if !check(s) || seeds[s.Seed] || searchData[s.Dataset] || searchWindows[s.Window] || searchSources[s.Source] {
			return bad()
		}
		if _, ok := expected[s.ID]; ok {
			return bad()
		}
		for _, a := range p.Search {
			if s.Start < a.End && a.Start < s.End {
				return bad()
			}
		}
		seeds[s.Seed] = true
		expected[s.ID] = entry{s, "CONFIRM", p.ConfirmContract}
		if s.Start < earliestConfirm {
			earliestConfirm = s.Start
		}
	}
	out := KILQB05Report{Status: "HOLD_INCOMPLETE_EVIDENCE", Interpretation: "SYNTHETIC_DESCRIPTIVE_ONLY_NO_PROMOTION", GapStatus: "UNKNOWN_INCOMPLETE_OR_MISMATCHED_ESTIMAND", SearchScoreEstimand: "OPTIMISTIC_TOP_K_BLEND_NOT_EXPECTED_RETURN", Search: KILQB05Summary{Expected: ns}, Confirmation: KILQB05Summary{Expected: nc}}
	ps := KILQB05PlanDigest(p)
	if ps == "" {
		return bad()
	}
	proofs := map[string]bool{}
	seen := map[string]bool{}
	sv, cv := []float64{}, []float64{}
	searchRows := []KILQB05Attempt{}
	lastSearchAvailable := int64(0)
	for _, v := range rows {
		if v.AvailableAt > p.Cutoff {
			continue
		}
		x, ok := expected[v.Slot.ID]
		if !ok || v.Slot != x.slot || v.Role != x.role || v.Contract != x.contract || v.PlanSHA != ps || v.ProgramSHA != p.ProgramSHA || v.ConfigSHA != p.ConfigSHA || seen[v.Slot.ID] || !kilQB05sha(v.Receipt) || proofs[v.Receipt] || v.AvailableAt < v.Slot.End || !kilQB05finite(v.Reward) {
			return bad()
		}
		seen[v.Slot.ID] = true
		proofs[v.Receipt] = true
		r := &out.Search
		if v.Role == "CONFIRM" {
			r = &out.Confirmation
		} else {
			searchRows = append(searchRows, v)
			if v.AvailableAt > lastSearchAvailable {
				lastSearchAvailable = v.AvailableAt
			}
		}
		r.Received++
		switch v.Status {
		case "VALID":
			if v.Role == "SEARCH" {
				sv = append(sv, v.Reward)
			} else {
				cv = append(cv, v.Reward)
			}
		case "FAILED_SEMANTIC", "FAILED_INFRASTRUCTURE":
			if v.Reward != 0 {
				return bad()
			}
			r.Failed++
			if v.Status == "FAILED_SEMANTIC" {
				r.SemanticFailed++
			} else {
				r.InfrastructureFailed++
			}
		case "UNKNOWN":
			if v.Reward != 0 {
				return bad()
			}
		default:
			return bad()
		}
	}
	if len(searchRows) == ns {
		out.SearchLedgerSHA = kilQB05searchLedger(searchRows)
		if out.SearchLedgerSHA == "" {
			return bad()
		}
	}
	// Selection must bind the entire validated search ledger, including failures,
	// and cannot exist before the last receipt or at/after confirmation start.
	if len(selection) == 1 && selection[0].AvailableAt <= p.Cutoff {
		s := selection[0]
		if s.PlanSHA != ps || s.ProgramSHA != p.ProgramSHA || s.ConfigSHA != p.ConfigSHA || s.SelectionRule != p.SelectionRule || !kilQB05sha(s.ReceiptSHA) || KILQB05SelectionDigest(s) != s.ReceiptSHA || proofs[s.ReceiptSHA] || s.AvailableAt >= earliestConfirm {
			return bad()
		}
		if out.SearchLedgerSHA != "" {
			if s.SearchLedgerSHA != out.SearchLedgerSHA || s.AvailableAt < lastSearchAvailable {
				return bad()
			}
			out.SelectionKnown = true
			out.SelectionAt = s.AvailableAt
			out.SelectionReceiptSHA = s.ReceiptSHA
		}
	}
	minConfirm := p.MinConfirm
	if !out.SelectionKnown {
		minConfirm = nc + 1
		if len(searchRows) == ns {
			out.Status = "HOLD_SELECTION_RECEIPT_MISSING"
		}
	}
	if !kilQB05stats(&out.Search, sv, 1, 1) || !kilQB05stats(&out.Confirmation, cv, minConfirm, p.TailK) {
		return bad()
	}
	if len(sv) == ns {
		a := append([]float64(nil), sv...)
		sort.Sort(sort.Reverse(sort.Float64Slice(a)))
		beta := kilQB05rat(p.Beta)
		one := new(big.Rat).Sub(big.NewRat(1, 1), beta)
		q := new(big.Rat).Add(kilQB05rat(p.BaseReward), new(big.Rat).Add(new(big.Rat).Mul(beta, kilQB05mean(a[:p.K])), new(big.Rat).Mul(one, kilQB05rat(a[0]))))
		var ok bool
		out.SearchScore, ok = kilQB05display(q)
		if !ok {
			return bad()
		}
		out.SearchScoreKnown = true
	}
	if len(sv) == ns && len(cv) == nc && out.SelectionKnown {
		out.Status = "SYNTHETIC_COMPLETE_NO_PROMOTION"
		if p.SearchContract == p.ConfirmContract {
			d := new(big.Rat).Sub(kilQB05mean(cv), kilQB05mean(sv))
			var ok bool
			out.MatchedMeanGap, ok = kilQB05display(d)
			if !ok {
				return bad()
			}
			out.GapKnown = true
			out.GapStatus = "KNOWN_CONFIRM_MINUS_SEARCH_RAW_MEAN_NOT_Q"
		} else {
			out.Status = "HOLD_INCOMPARABLE_CONTRACT"
			out.GapStatus = "UNKNOWN_DISTINCT_ESTIMAND_OR_BUDGET"
		}
	}
	return out, nil
}
