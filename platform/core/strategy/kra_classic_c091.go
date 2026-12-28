package strategy

import (
	"fmt"
	"github.com/huliye24/emergenzix/platform/core/domain"
	"github.com/huliye24/emergenzix/platform/core/risk"
)

// ClassicC091 implements a minimal strategy demonstrating margin.
// It runs on a bar and uses the risk kernel to validate a small
// long position. The strategy is deterministic and has no side
// effects, suitable for unit tests.

type KRAC091ClassicC091 struct {
	engine *risk.Engine
}

// NewClassicC091 creates a strategy with the supplied risk engine.
func KRAC091NewClassicC091(engine *risk.Engine) (*KRAC091ClassicC091, error) {
	if engine == nil {
		return nil, fmt.Errorf("risk engine must not be nil")
	}
	return &KRAC091ClassicC091{engine: engine}, nil
}

func (s *KRAC091ClassicC091) ID() string   { return "classic_c091" }
func (s *KRAC091ClassicC091) Version() int { return 1 }

// OnBar converts a domain.Bar into a risk request, invokes the risk
// kernel, and returns a single decision that contains the calculated
// margin in the evidence.
func (s *KRAC091ClassicC091) OnBar(ctx Context, bar domain.Bar) []domain.Decision {
	// Minimal risk calculation: use bar close as entry and bar low as stop.
	req := risk.Request{
		Instrument: bar.Instrument,
		Side:       domain.Long,
		Entry:      bar.Close,
		Stop:       bar.Low,
		RiskUSDT:   1.0, // deterministic amount for tests
		EquityUSDT: ctx.EquityUSDT,
		Existing:   []domain.Tranche{},
	}
	rd := s.engine.ApproveTranche(req)
	if !rd.Approved {
		return nil
	}
	dec := domain.Decision{
		Kind:       domain.DecisionEnter,
		Instrument: bar.Instrument,
		Side:       domain.Long,
		RiskUSDT:   rd.RiskUSDT,
		Stop:       req.Stop,
		Evidence:   []string{fmt.Sprintf("notional=%.4f", rd.NotionalUSDT)},
	}
	return []domain.Decision{dec}
}
