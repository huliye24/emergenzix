package strategy

import (
	"errors"
	"math"
)

type T900x345C031Asset struct {
	ID           string
	Return       float64
	BetaTraining float64
	Financing    float64
	Tradable     bool
}

type T900x345C031Result struct {
	N               int
	GrossExposure   float64
	PortfolioReturn float64
	FinancingCost   float64
	NetReturn       float64
	ResidualBeta    float64
	Status          string
}

// C031BettingAgainstBeta uses caller-frozen training-period betas to build a
// beta-neutral long-low/short-high diagnostic portfolio and discloses the
// financing cost and residual market exposure.
func T900x345C031BettingAgainstBeta(assets []T900x345C031Asset, financingRate float64) (T900x345C031Result, error) {
	out := T900x345C031Result{Status: "UNKNOWN"}
	finite := func(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }
	if len(assets) == 0 || len(assets) > 100000 || financingRate < 0 || !finite(financingRate) {
		return out, errors.New("invalid BAB inputs")
	}
	seen := map[string]bool{}
	gross := 0.0
	var usable []T900x345C031Asset
	for _, a := range assets {
		if a.ID == "" || seen[a.ID] || !finite(a.Return) || !finite(a.BetaTraining) || !finite(a.Financing) {
			return out, errors.New("invalid asset or duplicate ID")
		}
		seen[a.ID] = true
		if !a.Tradable {
			continue
		}
		usable = append(usable, a)
		gross += math.Abs(1 - a.BetaTraining)
	}
	if len(usable) < 2 || gross == 0 || !finite(gross) {
		return out, nil
	}
	out.N = len(usable)
	out.GrossExposure = gross
	for _, a := range usable {
		w := (1 - a.BetaTraining) / gross
		out.PortfolioReturn += w * a.Return
		out.ResidualBeta += w * a.BetaTraining
		out.FinancingCost += math.Abs(w) * (financingRate + a.Financing)
	}
	out.NetReturn = out.PortfolioReturn - out.FinancingCost
	if !finite(out.PortfolioReturn) || !finite(out.ResidualBeta) || !finite(out.FinancingCost) || !finite(out.NetReturn) {
		return out, errors.New("BAB arithmetic overflow")
	}
	out.Status = "OK"
	return out, nil
}
