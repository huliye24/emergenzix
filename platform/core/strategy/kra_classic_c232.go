package strategy

import "github.com/huliye24/emergenzix/platform/core/domain"

// KRAClassicC232 implements a minimal strategy for testing.
// It presents ID "c232" and version 1 with no decision logic.
// The strategy conforms to the Strategy interface so it can be registered
// with the Registry tests.

type KRAClassicC232 struct{}

func (s KRAClassicC232) ID() string   { return "c232" }
func (s KRAClassicC232) Version() int { return 1 }
func (s KRAClassicC232) OnBar(ctx Context, bar domain.Bar) []domain.Decision {
	return nil
}
