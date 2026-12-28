package strategy

import "github.com/huliye24/emergenzix/platform/core/domain"

// KRAClassicC097 is a placeholder strategy that makes no decisions.
// It serves as a unit test target for the registration and resolution
// logic, ensuring that the strategy registry works as expected.
//
// The strategy has ID "C097Classic" and version 1. On each bar it returns
// an empty decision slice. All other logic is deliberately omitted.
//
// The accompanying test verifies that a strategy instance can be
// registered, resolved, examined for metadata, and observed to produce
// no decisions.

type KRAC097KRAClassicC097 struct{}

// NewKRAClassicC097 returns an instance of the strategy.
func KRAC097NewKRAClassicC097() *KRAC097KRAClassicC097 {
	return &KRAC097KRAClassicC097{}
}

// ID returns the strategy identifier.
func (s *KRAC097KRAClassicC097) ID() string { return "C097Classic" }

// Version returns the strategy version number.
func (s *KRAC097KRAClassicC097) Version() int { return 1 }

// OnBar receives market context and bar data and produces decisions.
// For this mock strategy, zero decisions are returned.
func (s *KRAC097KRAClassicC097) OnBar(ctx Context, bar domain.Bar) []domain.Decision { return nil }
