package strategy

import "github.com/huliye24/emergenzix/platform/core/domain"

// KRAClassicC036 implements the Strategy interface for the
// basis convergence experiment. It currently returns no decisions and
// serves as a placeholder for future logic.
// The ID is set to the issue ID "C036" and the version is 1.
// Additional logic can be added without affecting registration.

type T900x348KRAClassicC036 struct{}

// ID returns the strategy identifier.
func (k *T900x348KRAClassicC036) ID() string {
	return "C036"
}

// Version returns the strategy version.
func (k *T900x348KRAClassicC036) Version() int {
	return 1
}

// OnBar decides actions based on a market bar and context. This
// implementation is intentionally minimal – it produces no decisions.
func (k *T900x348KRAClassicC036) OnBar(ctx Context, bar domain.Bar) []domain.Decision {
	return nil
}
