package strategy

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"math"
	"unicode/utf8"
)

type T900x324C009CarryInput struct {
	Spot, Future, FundingRate, FinancingRate, FeeBps, SpotQty, FutureQty float64
	Available                                                            bool
}
type T900x324C009CarryResult struct {
	BasisReturn, BasisPnL, FundingPnL, FinancingCost, Fees, MismatchCost, Net float64
	Status                                                                    string
}

// The legacy inception-only interface can report a quoted basis, not carry
// profit. A complete hypothetical round trip needs the typed receipt protocol.
func T900x324C009Carry(in T900x324C009CarryInput) (T900x324C009CarryResult, error) {
	r := T900x324C009CarryResult{Status: "UNKNOWN"}
	for _, v := range []float64{in.Spot, in.Future, in.FundingRate, in.FinancingRate, in.FeeBps, in.SpotQty, in.FutureQty} {
		if math.IsNaN(v) || math.IsInf(v, 0) || math.Abs(v) > 1e9 {
			return r, fmt.Errorf("invalid input")
		}
	}
	if in.Spot < 0 || in.Future < 0 || in.SpotQty < 0 || in.FutureQty < 0 || in.FeeBps < 0 || in.FeeBps > 10000 || in.FinancingRate < 0 || in.FinancingRate > 1 || math.Abs(in.FundingRate) > 1 {
		return r, fmt.Errorf("invalid input")
	}
	if !in.Available || in.Spot <= 0 || in.Future <= 0 || in.SpotQty <= 0 || in.FutureQty <= 0 {
		return r, nil
	}
	basis := (in.Future - in.Spot) / in.Spot
	if math.IsNaN(basis) || math.IsInf(basis, 0) {
		return r, fmt.Errorf("invalid basis")
	}
	r.BasisReturn = basis
	r.Status = "UNKNOWN_EXIT_AND_SETTLEMENT"
	return r, nil
}

type C009Plan struct {
	Scope, Dataset, Version, Source, Instrument, SpotVenue, FutureVenue, Unit, FundingPolicy string
	FrozenAt, Start, End, Cutoff, SpotQty, FutureQty, FeePPM, FinancingPPM                   int64
	FundingAt                                                                                []int64
}
type C009Receipt struct {
	PlanSHA, Kind                                string
	EventAt, AvailableAt, PriceTicks, FundingPPM int64
}
type C009Report struct {
	PlanSHA, Status, Source, Economics                                                                                             string
	Expected, Known, Pending, Missing                                                                                              int
	EntryBasisTicks, ExitBasisTicks                                                                                                int64
	MatchedQty, ResidualSpotQty, ResidualFutureQty                                                                                 int64
	SpotPnLMicro, FuturePnLMicro, MatchedBasisPnLMicro, ResidualPnLMicro, FundingPnLMicro, FinancingCostMicro, FeesMicro, NetMicro int64
	BasisKnown, NetKnown, ActualVerified                                                                                           bool
}

func C009PlanSHA(p C009Plan) string {
	if p.Scope != "SYNTHETIC_HOLDOUT" || p.Unit != "PRICE_TICKS_QUANTITY_ATOMS_RATES_PPM" || p.FrozenAt <= 0 || p.Start <= p.FrozenAt || p.End <= p.Start || p.Cutoff < p.FrozenAt || p.SpotQty < 1 || p.SpotQty > 10000 || p.FutureQty < 1 || p.FutureQty > 10000 || p.FeePPM < 0 || p.FeePPM > 1000000 || p.FinancingPPM < 0 || p.FinancingPPM > 1000000 || len(p.FundingAt) > 64 {
		return ""
	}
	if (p.FundingPolicy != "NO_FUNDING" || len(p.FundingAt) != 0) && (p.FundingPolicy != "FROZEN_SETTLEMENTS" || len(p.FundingAt) == 0) {
		return ""
	}
	for _, s := range []string{p.Dataset, p.Version, p.Source, p.Instrument, p.SpotVenue, p.FutureVenue} {
		if len(s) < 1 || len(s) > 128 || !utf8.ValidString(s) {
			return ""
		}
	}
	last := p.Start
	for _, t := range p.FundingAt {
		if t <= last || t >= p.End {
			return ""
		}
		last = t
	}
	p.Cutoff = 0
	b, e := json.Marshal(p)
	if e != nil {
		return ""
	}
	return fmt.Sprintf("%x", sha256.Sum256(b))
}

// C009Evaluate models a fixed long-spot, short-future hypothetical round trip.
// All four terminal leg marks are required; funding is a dated settled-rate
// receipt strictly inside the hold window, not an entry forecast. Financing is a frozen whole-hold-period rate
// on the spot entry notional; fee PPM applies to all four notional amounts.
// Prices already include caller-declared hypothetical spread/slippage. All
// monetary quantities are exact integer micro quote-ticks times quantity-atoms.
// Unequal quantities contribute actual residual mark PnL, not arbitrary fees.
// No real execution, funding verification, returns distribution or order.
func C009Evaluate(p C009Plan, receipts []C009Receipt) (C009Report, error) {
	var z C009Report
	h := C009PlanSHA(p)
	expected := 4 + len(p.FundingAt)
	if h == "" || len(receipts) > 2*expected {
		return z, fmt.Errorf("invalid protocol")
	}
	type key struct {
		k string
		t int64
	}
	times := map[key]bool{{"SPOT_ENTRY", p.Start}: true, {"FUTURE_ENTRY", p.Start}: true, {"SPOT_EXIT", p.End}: true, {"FUTURE_EXIT", p.End}: true}
	for _, t := range p.FundingAt {
		times[key{"FUNDING", t}] = true
	}
	by := map[key]C009Receipt{}
	for _, r := range receipts {
		if r.AvailableAt > p.Cutoff {
			continue
		}
		if r.Kind != "SPOT_ENTRY" && r.Kind != "FUTURE_ENTRY" && r.Kind != "SPOT_EXIT" && r.Kind != "FUTURE_EXIT" && r.Kind != "FUNDING" {
			return z, fmt.Errorf("invalid receipt kind")
		}
		k := key{r.Kind, r.EventAt}
		if r.PlanSHA != h || !times[k] || r.AvailableAt < r.EventAt || r.PriceTicks < 1 || r.PriceTicks > 1000000 || r.FundingPPM < -1000000 || r.FundingPPM > 1000000 || (r.Kind != "FUNDING" && r.FundingPPM != 0) {
			return z, fmt.Errorf("invalid receipt")
		}
		if _, ok := by[k]; ok {
			return z, fmt.Errorf("duplicate receipt")
		}
		by[k] = r
	}
	r := C009Report{PlanSHA: h, Status: "UNKNOWN", Expected: expected, Source: "CALLER_SYNTHETIC_UNVERIFIED", Economics: "HYPOTHETICAL_ROUNDTRIP_ONLY_NO_REALIZED_DRAWDOWN_OR_LEFT_TAIL"}
	for k := range times {
		if k.t > p.Cutoff {
			r.Pending++
		} else if _, ok := by[k]; ok {
			r.Known++
		} else {
			r.Missing++
		}
	}
	if r.Missing == 0 && r.Pending > 0 {
		r.Status = "PENDING"
	}
	se, sok := by[key{"SPOT_ENTRY", p.Start}]
	fe, fok := by[key{"FUTURE_ENTRY", p.Start}]
	sx, xok := by[key{"SPOT_EXIT", p.End}]
	fx, yok := by[key{"FUTURE_EXIT", p.End}]
	if sok && fok && xok && yok {
		r.BasisKnown = true
		r.EntryBasisTicks = fe.PriceTicks - se.PriceTicks
		r.ExitBasisTicks = fx.PriceTicks - sx.PriceTicks
	}
	r.MatchedQty = p.SpotQty
	if p.FutureQty < r.MatchedQty {
		r.MatchedQty = p.FutureQty
	}
	r.ResidualSpotQty = p.SpotQty - r.MatchedQty
	r.ResidualFutureQty = p.FutureQty - r.MatchedQty
	if r.Known != expected {
		return r, nil
	}
	const micro int64 = 1000000
	spotMove := sx.PriceTicks - se.PriceTicks
	futureMove := fe.PriceTicks - fx.PriceTicks
	r.SpotPnLMicro = spotMove * p.SpotQty * micro
	r.FuturePnLMicro = futureMove * p.FutureQty * micro
	r.MatchedBasisPnLMicro = (r.EntryBasisTicks - r.ExitBasisTicks) * r.MatchedQty * micro
	r.ResidualPnLMicro = (spotMove*r.ResidualSpotQty + futureMove*r.ResidualFutureQty) * micro
	for _, t := range p.FundingAt {
		f := by[key{"FUNDING", t}]
		r.FundingPnLMicro += f.PriceTicks * p.FutureQty * f.FundingPPM
	}
	r.FinancingCostMicro = se.PriceTicks * p.SpotQty * p.FinancingPPM
	r.FeesMicro = ((se.PriceTicks+sx.PriceTicks)*p.SpotQty + (fe.PriceTicks+fx.PriceTicks)*p.FutureQty) * p.FeePPM
	r.NetMicro = r.SpotPnLMicro + r.FuturePnLMicro + r.FundingPnLMicro - r.FinancingCostMicro - r.FeesMicro
	r.Status = "HYPOTHETICAL_COMPLETE"
	r.NetKnown = true
	return r, nil
}
