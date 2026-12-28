package strategy

import "github.com/huliye24/emergenzix/platform/core/domain"

// TSMOM implements a simple time‑series momentum strategy.
// It looks back a fixed number of bars and decides to enter a long or short
// position if the most recent close differs from the close "ObservationPeriod"
// periods ago. If the closes are equal or there is insufficient data the
// decision is to wait.
//
// The strategy is deterministic and suitable for offline testing.
type KRAC004TSMOM struct {
	// ObservationPeriod is the number of bars to look back from the latest bar.
	ObservationPeriod int
}

// NewTSMOM constructs a strategy with the given observation period.
func KRAC004NewTSMOM(period int) *KRAC004TSMOM {
	return &KRAC004TSMOM{ObservationPeriod: period}
}

// Decide returns a Decision based on the supplied bars. The bars slice must
// be ordered chronologically with the oldest first. If len(bars) is less
// than ObservationPeriod+1 the decision is DecisionWait.
func (t *KRAC004TSMOM) Decide(bars []domain.Bar) domain.Decision {
	if len(bars) < t.ObservationPeriod+1 {
		return domain.Decision{Kind: domain.DecisionWait}
	}
	latest := bars[len(bars)-1]
	prior := bars[len(bars)-t.ObservationPeriod-1]
	if latest.Close > prior.Close {
		return domain.Decision{
			Kind:       domain.DecisionEnter,
			Instrument: latest.Instrument,
			Side:       domain.Long,
		}
	}
	if latest.Close < prior.Close {
		return domain.Decision{
			Kind:       domain.DecisionEnter,
			Instrument: latest.Instrument,
			Side:       domain.Short,
		}
	}
	return domain.Decision{Kind: domain.DecisionWait}
}
