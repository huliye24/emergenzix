package strategy

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"math/big"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"
)

type T900x345C031Asset struct {
	ID                              string
	Return, BetaTraining, Financing float64
	Tradable                        bool
}
type T900x345C031Result struct {
	ResidualOOSBetaStatus, ActualFinancingStatus                           string
	N                                                                      int
	GrossExposure, PortfolioReturn, FinancingCost, NetReturn, ResidualBeta float64
	Status                                                                 string
}

func c031Finite(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }

// Legacy untimed arithmetic only; beta-ranked legs equally weighted within
// leg then rescaled to one gross notional and exact training beta neutrality.
func T900x345C031BettingAgainstBeta(assets []T900x345C031Asset, financingRate float64) (T900x345C031Result, error) {
	r := T900x345C031Result{Status: "UNKNOWN", ResidualOOSBetaStatus: "UNKNOWN_NO_OOS_MARKET_EVIDENCE", ActualFinancingStatus: "UNKNOWN_NO_ACTUAL_COST_EVIDENCE"}
	bad := func() (T900x345C031Result, error) {
		return T900x345C031Result{}, errors.New("invalid C031 legacy inputs")
	}
	if len(assets) == 0 || len(assets) > 100000 || !c031Finite(financingRate) || financingRate < 0 || financingRate > 1e6 {
		return bad()
	}
	seen := map[string]bool{}
	var v []T900x345C031Asset
	for _, a := range assets {
		if !c031ID(a.ID) || seen[a.ID] || !c031Finite(a.Return) || math.Abs(a.Return) > 1e6 || !c031Finite(a.BetaTraining) || a.BetaTraining <= 0 || a.BetaTraining > 1e6 || !c031Finite(a.Financing) || a.Financing < 0 || a.Financing > 1e6 {
			return bad()
		}
		seen[a.ID] = true
		if a.Tradable {
			v = append(v, a)
		}
	}
	if len(v) < 2 {
		return r, nil
	}
	sort.Slice(v, func(i, j int) bool {
		return v[i].BetaTraining < v[j].BetaTraining || v[i].BetaTraining == v[j].BetaTraining && v[i].ID < v[j].ID
	})
	h := len(v) / 2
	if v[h-1].BetaTraining == v[h].BetaTraining {
		return r, nil
	}
	rat := func(f float64) *big.Rat { return new(big.Rat).SetFloat64(f) }
	l, higher := new(big.Rat), new(big.Rat)
	for i, a := range v {
		if i < h {
			l.Add(l, rat(a.BetaTraining))
		} else {
			higher.Add(higher, rat(a.BetaTraining))
		}
	}
	l.Quo(l, big.NewRat(int64(h), 1))
	higher.Quo(higher, big.NewRat(int64(len(v)-h), 1))
	denom := new(big.Rat).Add(l, higher)
	lw := new(big.Rat).Quo(new(big.Rat).Quo(higher, denom), big.NewRat(int64(h), 1))
	sw := new(big.Rat).Neg(new(big.Rat).Quo(new(big.Rat).Quo(l, denom), big.NewRat(int64(len(v)-h), 1)))
	gross, ret, cost, beta := new(big.Rat), new(big.Rat), new(big.Rat), new(big.Rat)
	for i, a := range v {
		w := lw
		if i >= h {
			w = sw
		}
		abs := new(big.Rat).Abs(w)
		gross.Add(gross, abs)
		ret.Add(ret, new(big.Rat).Mul(w, rat(a.Return)))
		beta.Add(beta, new(big.Rat).Mul(w, rat(a.BetaTraining)))
		cost.Add(cost, new(big.Rat).Mul(abs, new(big.Rat).Add(rat(financingRate), rat(a.Financing))))
	}
	r.N = len(v)
	r.GrossExposure, _ = gross.Float64()
	r.PortfolioReturn, _ = ret.Float64()
	r.FinancingCost, _ = cost.Float64()
	r.ResidualBeta, _ = beta.Float64()
	r.NetReturn, _ = new(big.Rat).Sub(ret, cost).Float64()
	if !c031Finite(r.PortfolioReturn) || !c031Finite(r.FinancingCost) || !c031Finite(r.NetReturn) {
		return bad()
	}
	r.Status = "OK"
	return r, nil
}

const C031MaxAssets = 4096

type C031Identity struct{ Scope, Dataset, Version, Source, Venue, BetaUnit, ReturnUnit, TimeUnit string }
type C031Estimate struct {
	Asset, ReceiptID       string
	AvailableAt, BetaMicro int64
	Known, Tradable        bool
}
type C031Plan struct {
	Identity                                                                                C031Identity
	TrainingStart, TrainingEnd, FrozenAt, OOSStart, OOSEnd, Cutoff, LongCostBP, ShortCostBP int64
	Estimates                                                                               []C031Estimate
}
type C031Outcome struct {
	Identity                        C031Identity
	Asset, PlanSHA                  string
	From, To, AvailableAt, ReturnBP int64
	Known                           bool
}
type C031Weight struct {
	Asset, ExactWeight string
	BetaMicro          int64
}
type C031Report struct {
	ResidualOOSBetaStatus, ActualFinancingStatus, ActualCostStatus   string
	Identity                                                         C031Identity
	PlanSHA                                                          string
	Cutoff                                                           int64
	Expected, Eligible, Ineligible, UnknownEstimates, Known, Missing int
	Status, Gross, ResidualTrainingBeta, RawBP, CostBP, NetBP        string
	Weights                                                          []C031Weight
	TradingPermitted                                                 bool
}

func c031ID(s string) bool {
	return s != "" && len(s) <= 128 && utf8.ValidString(s) && strings.TrimSpace(s) == s && strings.IndexFunc(s, unicode.IsControl) < 0
}
func C031PlanSHA(p C031Plan) string {
	id := p.Identity
	if id.Scope != "SYNTHETIC_ENGINEERING" || id.BetaUnit != "MICRO_BETA" || id.ReturnUnit != "BASIS_POINTS" || id.TimeUnit != "UTC_UNIX_MS" || !c031ID(id.Dataset) || !c031ID(id.Version) || !c031ID(id.Source) || !c031ID(id.Venue) || p.TrainingStart <= 0 || p.TrainingEnd <= p.TrainingStart || p.FrozenAt < p.TrainingEnd || p.OOSStart <= p.FrozenAt || p.OOSEnd <= p.OOSStart || p.Cutoff < p.FrozenAt || p.LongCostBP < 0 || p.LongCostBP > 10000 || p.ShortCostBP < 0 || p.ShortCostBP > 10000 || len(p.Estimates) < 1 || len(p.Estimates) > C031MaxAssets {
		return ""
	}
	seen, receipts := map[string]bool{}, map[string]bool{}
	for _, a := range p.Estimates {
		if !c031ID(a.Asset) || seen[a.Asset] {
			return ""
		}
		seen[a.Asset] = true
		if !a.Known {
			if a.ReceiptID != "" || a.AvailableAt != 0 || a.BetaMicro != 0 || a.Tradable {
				return ""
			}
			continue
		}
		if !c031ID(a.ReceiptID) || receipts[a.ReceiptID] || a.AvailableAt < p.TrainingEnd || a.AvailableAt > p.FrozenAt || a.BetaMicro <= 0 || a.BetaMicro > 1e9 {
			return ""
		}
		receipts[a.ReceiptID] = true
	}
	p.Cutoff = 0
	b, e := json.Marshal(p)
	if e != nil {
		return ""
	}
	h := sha256.Sum256(append([]byte("C031-plan-v1\x00"), b...))
	return hex.EncodeToString(h[:])
}

// C031Audit uses caller-supplied training estimates (no estimator/authentication),
// freezes beta-ranked groups before OOS, and guarantees exact unit-gross
// neutrality only against those frozen beta estimates, not OOS market beta.
// Costs are fixed all-in nonnegative BP per unit leg, not actual financing.
func C031Audit(p C031Plan, rows []C031Outcome) (C031Report, error) {
	var z C031Report
	bad := func() (C031Report, error) { return z, fmt.Errorf("invalid C031 frozen synthetic evidence") }
	sha := C031PlanSHA(p)
	if sha == "" || len(rows) > 2*C031MaxAssets {
		return bad()
	}
	r := C031Report{Identity: p.Identity, PlanSHA: sha, Cutoff: p.Cutoff, Expected: len(p.Estimates), Status: "HOLD_UNKNOWN_OR_INSUFFICIENT", ResidualOOSBetaStatus: "UNKNOWN_NO_OOS_MARKET_EVIDENCE", ActualFinancingStatus: "UNKNOWN_NO_ACTUAL_FINANCING_EVIDENCE", ActualCostStatus: "UNKNOWN_NO_ACTUAL_COST_EVIDENCE"}
	roster := map[string]bool{}
	var usable []C031Estimate
	for _, a := range p.Estimates {
		roster[a.Asset] = true
		if !a.Known {
			r.UnknownEstimates++
		} else if !a.Tradable {
			r.Ineligible++
		} else {
			usable = append(usable, a)
			r.Eligible++
		}
	}
	by := map[string]C031Outcome{}
	for _, x := range rows {
		if x.AvailableAt > p.Cutoff {
			continue
		}
		if !c031ID(x.Asset) || !roster[x.Asset] || x.Identity != p.Identity || x.PlanSHA != sha || x.From != p.OOSStart || x.To != p.OOSEnd {
			return bad()
		}
		if _, ok := by[x.Asset]; ok {
			return bad()
		}
		if !x.Known {
			if x.AvailableAt != 0 || x.ReturnBP != 0 {
				return bad()
			}
		} else if x.AvailableAt < x.To || x.ReturnBP < -10000 || x.ReturnBP > 1000000 {
			return bad()
		}
		by[x.Asset] = x
	}
	if r.UnknownEstimates > 0 || len(usable) < 2 {
		return r, nil
	}
	sort.Slice(usable, func(i, j int) bool {
		return usable[i].BetaMicro < usable[j].BetaMicro || usable[i].BetaMicro == usable[j].BetaMicro && usable[i].Asset < usable[j].Asset
	})
	h := len(usable) / 2
	if usable[h-1].BetaMicro == usable[h].BetaMicro {
		r.Status = "HOLD_TIED_BETA_BOUNDARY"
		return r, nil
	}
	var ls, hs int64
	for i, a := range usable {
		if i < h {
			ls += a.BetaMicro
		} else {
			hs += a.BetaMicro
		}
	}
	l, higher := big.NewRat(ls, int64(h)), big.NewRat(hs, int64(len(usable)-h))
	denom := new(big.Rat).Add(l, higher)
	lw := new(big.Rat).Quo(new(big.Rat).Quo(higher, denom), big.NewRat(int64(h), 1))
	sw := new(big.Rat).Neg(new(big.Rat).Quo(new(big.Rat).Quo(l, denom), big.NewRat(int64(len(usable)-h), 1)))
	gross, beta, cost, ret := new(big.Rat), new(big.Rat), new(big.Rat), new(big.Rat)
	for i, a := range usable {
		w, c := lw, p.LongCostBP
		if i >= h {
			w, c = sw, p.ShortCostBP
		}
		r.Weights = append(r.Weights, C031Weight{a.Asset, w.RatString(), a.BetaMicro})
		abs := new(big.Rat).Abs(w)
		gross.Add(gross, abs)
		beta.Add(beta, new(big.Rat).Mul(w, big.NewRat(a.BetaMicro, 1000000)))
		cost.Add(cost, new(big.Rat).Mul(abs, big.NewRat(c, 1)))
		if p.Cutoff >= p.OOSEnd {
			x, ok := by[a.Asset]
			if !ok || !x.Known {
				r.Missing++
			} else {
				ret.Add(ret, new(big.Rat).Mul(w, big.NewRat(x.ReturnBP, 1)))
				r.Known++
			}
		}
	}
	r.Gross = gross.RatString()
	r.ResidualTrainingBeta = beta.RatString()
	r.CostBP = cost.RatString()
	if p.Cutoff < p.OOSEnd {
		r.Status = "HOLD_OUTCOME_NOT_DUE"
		return r, nil
	}
	if r.Missing != 0 {
		return r, nil
	}
	r.RawBP = ret.RatString()
	r.NetBP = new(big.Rat).Sub(ret, cost).RatString()
	r.Status = "COMPLETE_SYNTHETIC_FROZEN_BETA_NEUTRAL_DIAGNOSTIC"
	return r, nil
}
