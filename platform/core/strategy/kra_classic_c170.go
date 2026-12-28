package strategy

import (
	"fmt"
	"math"
	"strings"
)

const C170MaxRows = 10000

type C170Identity struct{ Scope, Dataset, Version, Source, Market, ReturnUnit, QuantityUnit, TimeUnit string }
type C170Plan struct {
	Identity                                       C170Identity
	FrozenAt, FirstEnd, Step, Cutoff               int64
	Expected, MinObservations                      int
	MinRMSBP, MaxRMSBP, MinMeanTrades, MinMeanLots int64
}
type C170Observation struct {
	Identity               C170Identity
	End, AvailableAt       int64
	Known                  bool
	ReturnBP, Trades, Lots int64
}
type C170Report struct {
	Plan                                       C170Plan // immutable value copy of complete caller-declared frozen protocol
	Identity                                   C170Identity
	Expected, Due, NotDue, Known, Missing      int
	SumSquaredReturnBP, TotalTrades, TotalLots int64
	MetricsKnown, Eligible                     bool
	Status                                     string
	TradingPermitted                           bool
}

func c170ID(s string) bool { return s != "" && len(s) <= 128 && strings.TrimSpace(s) == s }

// C170Audit assesses frozen synthetic historical evidence. Volatility is
// interval RMS return (sum of squared integer BP / N), not annualized.
// Trade/lot means use the same complete denominator. Incomplete evidence
// never grants research eligibility, and no eligibility is trading authority.
func C170Audit(p C170Plan, rows []C170Observation) (C170Report, error) {
	var z C170Report
	bad := func() (C170Report, error) { return z, fmt.Errorf("invalid C170 frozen synthetic evidence") }
	id := p.Identity
	if id.Scope != "SYNTHETIC_ENGINEERING" || id.ReturnUnit != "BASIS_POINTS" || id.QuantityUnit != "BASE_LOTS" || id.TimeUnit != "UTC_UNIX_MS" || !c170ID(id.Dataset) || !c170ID(id.Version) || !c170ID(id.Source) || !c170ID(id.Market) || p.Step <= 0 || p.FirstEnd <= p.Step || p.FrozenAt <= 0 || p.FrozenAt >= p.FirstEnd-p.Step || p.Cutoff < p.FrozenAt || p.Expected < 1 || p.Expected > C170MaxRows || p.MinObservations < 1 || p.MinObservations > C170MaxRows || p.MinRMSBP < 1 || p.MaxRMSBP < p.MinRMSBP || p.MaxRMSBP > 10000 || p.MinMeanTrades < 1 || p.MinMeanTrades > 1e9 || p.MinMeanLots < 1 || p.MinMeanLots > 1e12 || len(rows) > 2*C170MaxRows || int64(p.Expected-1) > (math.MaxInt64-p.FirstEnd)/p.Step {
		return bad()
	}
	last := p.FirstEnd + int64(p.Expected-1)*p.Step
	by := map[int64]C170Observation{}
	for _, x := range rows {
		if x.AvailableAt > p.Cutoff {
			continue
		}
		if x.End < p.FirstEnd || x.End > last || (x.End-p.FirstEnd)%p.Step != 0 {
			return bad()
		}
		if x.End > p.Cutoff {
			if !x.Known {
				continue
			}
			return bad()
		}
		if x.Identity != id {
			return bad()
		}
		if _, ok := by[x.End]; ok {
			return bad()
		}
		if !x.Known {
			if x.AvailableAt != 0 || x.ReturnBP != 0 || x.Trades != 0 || x.Lots != 0 {
				return bad()
			}
		} else if x.AvailableAt < x.End || x.ReturnBP < -10000 || x.ReturnBP > 10000 || x.Trades < 0 || x.Trades > 1e9 || x.Lots < 0 || x.Lots > 1e12 || (x.Trades == 0) != (x.Lots == 0) || x.Lots < x.Trades {
			return bad()
		}
		by[x.End] = x
	}
	r := C170Report{Plan: p, Identity: id, Expected: p.Expected, Status: "UNKNOWN_INCOMPLETE_SYNTHETIC_HISTORY"}
	for i := 0; i < p.Expected; i++ {
		e := p.FirstEnd + int64(i)*p.Step
		if e > p.Cutoff {
			r.NotDue++
			continue
		}
		r.Due++
		x, ok := by[e]
		if !ok || !x.Known {
			r.Missing++
			continue
		}
		r.Known++
		r.SumSquaredReturnBP += x.ReturnBP * x.ReturnBP
		r.TotalTrades += x.Trades
		r.TotalLots += x.Lots
	}
	if r.NotDue != 0 || r.Missing != 0 {
		return r, nil
	}
	r.MetricsKnown = true
	n := int64(r.Known)
	r.Status = "INSUFFICIENT_OBSERVATIONS"
	if r.Known < p.MinObservations {
		return r, nil
	}
	r.Status = "OBSERVED_FEATURES_OUTSIDE_FROZEN_RANGE"
	if r.SumSquaredReturnBP < p.MinRMSBP*p.MinRMSBP*n || r.SumSquaredReturnBP > p.MaxRMSBP*p.MaxRMSBP*n || r.TotalTrades < p.MinMeanTrades*n || r.TotalLots < p.MinMeanLots*n {
		return r, nil
	}
	r.Eligible = true
	r.Status = "ELIGIBLE_SYNTHETIC_RESEARCH_ONLY"
	return r, nil
}
