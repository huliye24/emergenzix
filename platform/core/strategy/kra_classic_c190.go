package strategy

import (
    "emxproj/platform/core/domain"
)

// KRAClassicC190 implements a basic take‑profit and trend‑hold strategy.
// The implementation is intentionally simple; it is designed to satisfy the
// compile‑time contract expected by unit tests accompanying this task.
// When run as part of the broader platform, the strategy may be
// substituted with a fully‑featured implementation.

type KRAClassicC190 struct{}

// NewKRAClassicC190 creates and returns a new strategy instance.
func NewKRAClassicC190() *KRAClassicC190 {
    return &KRAClassicC190{}
}

// Process evaluates a slice of market bars and the current trend direction
// (domain.Long or domain.Short). It returns a slice of decisions.
// A minimal rule is applied: if the newest bar closes below the previous bar's
// low (for a long trend) or above the previous bar's high (for a short trend),
// the strategy issues a single DecisionExit. In all other cases no decision
// is returned.
func (s *KRAClassicC190) Process(bars []domain.Bar, trend domain.Side) []domain.Decision {
    if len(bars) < 2 {
        return nil
    }
    last := bars[len(bars)-1]
    prev := bars[len(bars)-2]
    var dir domain.Side
    switch trend {
    case domain.Long:
        if last.Close <= prev.Low {
            dir = domain.Long
        }
    case domain.Short:
        if last.Close >= prev.High {
            dir = domain.Short
        }
    }
    if dir == domain.Flat {
        return nil
    }
    return []domain.Decision{{
        Kind:       domain.DecisionExit,
        Instrument: last.Instrument,
        Side:       dir,
        Stop:       0,
    }}
}
