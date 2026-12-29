package positionlab

import (
	"errors"
	"fmt"
	"math"
)

type SizingMethod string

const (
	SizeFixedNotional  SizingMethod = "fixed_notional"
	SizeFixedRisk      SizingMethod = "fixed_risk"
	SizeVolatility     SizingMethod = "volatility_scaled"
	SizePortfolioRisk  SizingMethod = "portfolio_risk_budget"
)

type SizingInput struct {
	Equity              float64 `json:"equity"`
	EntryPrice          float64 `json:"entry_price"`
	StopPrice           float64 `json:"stop_price"`
	FixedNotional       float64 `json:"fixed_notional,omitempty"`
	RiskFraction        float64 `json:"risk_fraction,omitempty"`
	VolatilityFraction  float64 `json:"volatility_fraction,omitempty"`
	TargetVolFraction   float64 `json:"target_vol_fraction,omitempty"`
	CurrentOpenRisk     float64 `json:"current_open_risk,omitempty"`
	MaxPortfolioRisk    float64 `json:"max_portfolio_risk,omitempty"`
	MaxLeverage         float64 `json:"max_leverage"`
	FeeBps              float64 `json:"fee_bps,omitempty"`
	SlippageBps         float64 `json:"slippage_bps,omitempty"`
}

type SizingResult struct {
	Method                SizingMethod `json:"method"`
	Quantity              float64      `json:"quantity"`
	Notional              float64      `json:"notional"`
	EstimatedStopRisk     float64      `json:"estimated_stop_risk"`
	RiskFractionOfEquity  float64      `json:"risk_fraction_of_equity"`
	BindingConstraint     string       `json:"binding_constraint"`
}

func (in SizingInput) validate() error {
	values := []float64{in.Equity, in.EntryPrice, in.StopPrice, in.MaxLeverage,
		in.FixedNotional, in.RiskFraction, in.VolatilityFraction, in.TargetVolFraction,
		in.CurrentOpenRisk, in.MaxPortfolioRisk, in.FeeBps, in.SlippageBps}
	for _, v := range values {
		if !finite(v) {
			return errors.New("sizing input contains a non-finite value")
		}
	}
	if in.Equity <= 0 || in.EntryPrice <= 0 || in.StopPrice <= 0 || in.MaxLeverage <= 0 {
		return errors.New("equity, entry, stop and max leverage must be positive")
	}
	if in.FeeBps < 0 || in.SlippageBps < 0 || in.CurrentOpenRisk < 0 {
		return errors.New("costs and current open risk cannot be negative")
	}
	return nil
}

// StopRiskPerUnit includes a two-sided fee/slippage reserve in addition to
// price distance. It is a planning estimate, not a guarantee of fill price.
func StopRiskPerUnit(in SizingInput) (float64, error) {
	if err := in.validate(); err != nil {
		return 0, err
	}
	if in.StopPrice == in.EntryPrice {
		return 0, errors.New("stop distance must be positive")
	}
	costRate := (in.FeeBps + in.SlippageBps) / 10000
	costReserve := (in.EntryPrice + in.StopPrice) * costRate
	risk := math.Abs(in.EntryPrice-in.StopPrice) + costReserve
	if !finite(risk) || risk <= 0 {
		return 0, errors.New("invalid per-unit stop risk")
	}
	return risk, nil
}

func SizePosition(in SizingInput, method SizingMethod) (SizingResult, error) {
	if err := in.validate(); err != nil {
		return SizingResult{}, err
	}
	perUnitRisk, err := StopRiskPerUnit(in)
	if err != nil {
		return SizingResult{}, err
	}

	var qty float64
	var binding string
	switch method {
	case SizeFixedNotional:
		if in.FixedNotional <= 0 {
			return SizingResult{}, errors.New("fixed notional must be positive")
		}
		qty = in.FixedNotional / in.EntryPrice
		binding = "fixed_notional"
	case SizeFixedRisk:
		if in.RiskFraction <= 0 || in.RiskFraction > 1 {
			return SizingResult{}, errors.New("risk fraction must be in (0, 1]")
		}
		qty = (in.Equity * in.RiskFraction) / perUnitRisk
		binding = "risk_fraction"
	case SizeVolatility:
		if in.VolatilityFraction <= 0 || in.TargetVolFraction <= 0 {
			return SizingResult{}, errors.New("volatility and target volatility must be positive")
		}
		qty = (in.Equity * in.TargetVolFraction) / (in.EntryPrice * in.VolatilityFraction)
		binding = "volatility_target"
	case SizePortfolioRisk:
		if in.MaxPortfolioRisk <= 0 || in.MaxPortfolioRisk <= in.CurrentOpenRisk {
			return SizingResult{}, errors.New("portfolio risk budget must exceed current open risk")
		}
		qty = (in.MaxPortfolioRisk - in.CurrentOpenRisk) / perUnitRisk
		binding = "remaining_portfolio_risk"
	default:
		return SizingResult{}, fmt.Errorf("unknown sizing method %q", method)
	}
	if !finite(qty) || qty <= 0 {
		return SizingResult{}, errors.New("sizing produced non-positive or non-finite quantity")
	}

	maxQty := (in.Equity * in.MaxLeverage) / in.EntryPrice
	if qty > maxQty {
		qty = maxQty
		binding = "max_leverage"
	}
	notional := qty * in.EntryPrice
	stopRisk := qty * perUnitRisk
	return SizingResult{
		Method: method, Quantity: qty, Notional: notional,
		EstimatedStopRisk: stopRisk, RiskFractionOfEquity: stopRisk / in.Equity,
		BindingConstraint: binding,
	}, nil
}

type SizingCandidate struct {
	Method SizingMethod `json:"method"`
	Result SizingResult `json:"result"`
}

func CompareSizingArms(in SizingInput) ([]SizingCandidate, error) {
	methods := []SizingMethod{SizeFixedNotional, SizeFixedRisk, SizeVolatility, SizePortfolioRisk}
	out := make([]SizingCandidate, 0, len(methods))
	for _, method := range methods {
		result, err := SizePosition(in, method)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", method, err)
		}
		out = append(out, SizingCandidate{Method: method, Result: result})
	}
	return out, nil
}
