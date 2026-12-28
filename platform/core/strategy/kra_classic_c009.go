package strategy

import (
	"errors"
	"math"
)

type T900x324C009CarryInput struct {
	Spot          float64
	Future        float64
	FundingRate   float64
	FinancingRate float64
	FeeBps        float64
	SpotQty       float64
	FutureQty     float64
	Available     bool
}

type T900x324C009CarryResult struct {
	BasisReturn   float64
	BasisPnL      float64
	FundingPnL    float64
	FinancingCost float64
	Fees          float64
	MismatchCost  float64
	Net           float64
	Status        string
}

// C009Carry simulates a spot-long/futures-short basis carry with explicit
// financing, funding, fees and leg-size mismatch. Missing data returns UNKNOWN.
func T900x324C009Carry(in T900x324C009CarryInput) (T900x324C009CarryResult, error) {
	out := T900x324C009CarryResult{Status: "UNKNOWN"}
	finite := func(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }
	if !finite(in.Spot) || !finite(in.Future) || !finite(in.FundingRate) || !finite(in.FinancingRate) || !finite(in.FeeBps) || !finite(in.SpotQty) || !finite(in.FutureQty) ||
		in.Spot < 0 || in.Future < 0 || in.SpotQty < 0 || in.FutureQty < 0 || in.FeeBps < 0 || in.FeeBps > 10000 {
		return out, errors.New("invalid carry inputs")
	}
	if !in.Available || in.Spot <= 0 || in.Future <= 0 || in.SpotQty <= 0 || in.FutureQty <= 0 {
		return out, nil
	}
	spotNotional := in.Spot * in.SpotQty
	futureNotional := in.Future * in.FutureQty
	out.BasisReturn = (in.Future - in.Spot) / in.Spot
	out.BasisPnL = (in.Future - in.Spot) * in.FutureQty
	out.FundingPnL = in.FundingRate * futureNotional
	out.FinancingCost = in.FinancingRate * spotNotional
	out.Fees = in.FeeBps / 10000 * (spotNotional + futureNotional)
	out.MismatchCost = math.Abs(in.FutureQty-in.SpotQty) * in.Future
	out.Net = out.BasisPnL + out.FundingPnL - out.FinancingCost - out.Fees - out.MismatchCost
	if !finite(out.BasisReturn) || !finite(out.BasisPnL) || !finite(out.FundingPnL) || !finite(out.FinancingCost) || !finite(out.Fees) || !finite(out.MismatchCost) || !finite(out.Net) {
		return T900x324C009CarryResult{Status: "UNKNOWN"}, errors.New("carry arithmetic overflow")
	}
	out.Status = "OK"
	return out, nil
}
