package strategy

import (
	"github.com/huliye24/emergenzix/platform/core/domain"
)

// KRAClassicC100 implements a simple deterministic strategy. It enters a
// long position when the close price is greater than the open price, otherwise
// it does nothing. It is intended for offline research and deterministic
// testing only.
// The strategy ID is "C100" and the version is 1.
//
// The decision uses a fixed risk amount of 100 USDT. No risk or margin
// checks are performed; the caller is responsible for validation.
//
// This strategy is deliberately minimal to provide a baseline for further
// research without affecting live trading systems.
type KRAC100KRAClassicC100 struct{}

// ID returns the strategy identifier.
func (s *KRAC100KRAClassicC100) ID() string { return "C100" }

// Version returns the strategy version number.
func (s *KRAC100KRAClassicC100) Version() int { return 1 }

// OnBar decides whether to enter a long position. If bar.Close > bar.Open the
// strategy returns an enter decision for long. The risk amount is hard‑coded
// to 100 USDT.
func (s *KRAC100KRAClassicC100) OnBar(ctx *GameMasterContext, bar domain.Bar) []domain.Decision {
	if bar.Close > bar.Open {
		return []domain.Decision{{
			Kind:       domain.DecisionEnter,
			Instrument: bar.Instrument,
			Side:       domain.Long,
			RiskUSDT:   100,
			Reason:     "close > open",
		}}
	}
	return nil
}
