package strategy

import (
	"errors"
	"fmt"
	"math"

	"github.com/huliye24/emergenzix/platform/core/domain"
)

// ClassicC091 separates the risk budget from the margin required for a
// position. It is an offline research primitive and never places orders.
type KRAC091ClassicC091 struct {
	RiskBudget  float64
	MaxLeverage float64
}

func KRAC091NewClassicC091(riskBudget, maxLeverage float64) (*KRAC091ClassicC091, error) {
	if math.IsNaN(riskBudget) || math.IsInf(riskBudget, 0) || riskBudget <= 0 ||
		math.IsNaN(maxLeverage) || math.IsInf(maxLeverage, 0) || maxLeverage <= 0 || maxLeverage > 100 {
		return nil, errors.New("risk budget and max leverage must be positive and bounded")
	}
	return &KRAC091ClassicC091{RiskBudget: riskBudget, MaxLeverage: maxLeverage}, nil
}

func (s *KRAC091ClassicC091) ID() string   { return "classic_c091" }
func (s *KRAC091ClassicC091) Version() int { return 1 }

func (s *KRAC091ClassicC091) OnBar(ctx Context, bar domain.Bar) []domain.Decision {
	if s == nil || ctx.EquityUSDT <= 0 || math.IsNaN(ctx.EquityUSDT) || math.IsInf(ctx.EquityUSDT, 0) ||
		bar.Close <= 0 || bar.Low <= 0 || bar.Low >= bar.Close || math.IsNaN(bar.Close) || math.IsNaN(bar.Low) ||
		math.IsInf(bar.Close, 0) || math.IsInf(bar.Low, 0) {
		return nil
	}
	stopDistance := bar.Close - bar.Low
	qty := s.RiskBudget / stopDistance
	notional := qty * bar.Close
	margin := notional / s.MaxLeverage
	if math.IsNaN(notional) || math.IsInf(notional, 0) || math.IsNaN(margin) || math.IsInf(margin, 0) || margin > ctx.EquityUSDT {
		return nil
	}
	return []domain.Decision{{
		Kind: domain.DecisionEnter, Instrument: bar.Instrument, Side: domain.Long,
		RiskUSDT: s.RiskBudget, Stop: bar.Low,
		Evidence: []string{fmt.Sprintf("notional=%.4f", notional), fmt.Sprintf("margin=%.4f", margin)},
	}}
}
