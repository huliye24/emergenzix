package strategy

import (
	"github.com/huliye24/emergenzix/platform/core/domain"
)

// KRAClassicC018 implements the Avellaneda–Stoikov inventory‑risk
// market‑making strategy for offline simulation.
// It is a minimal deterministic implementation that demonstrates the
// core decision logic: maintain a flat inventory and place paired
// limit orders around the current mid‑price.
//
// The strategy does not interact with an order book; it only produces
// domain.Decision objects for a single instrument, given a market bar.
//
// In a full integration this strategy would be combined with a risk
// supervisor, an execution adapter, and an order‑book simulator.

// KRAClassicC018 is stateless – all decisions are computed directly from
// the input bar and the Context. This keeps the implementation deterministic
// and easy to test.
type T900x333KRAClassicC018 struct{}

// NewKRAClassicC018 creates a new instance.
func T900x333NewKRAClassicC018() *T900x333KRAClassicC018 { return &T900x333KRAClassicC018{} }

// ID returns the unique strategy identifier.
func (k *T900x333KRAClassicC018) ID() string { return "kra_classic_c018" }

// Version returns the strategy version.
func (k *T900x333KRAClassicC018) Version() int { return 1 }

// OnBar generates market‑making decisions for a single closed bar.
// The implementation follows the Avellaneda–Stoikov model in a very
// light‑weight form:
//   - If the bar has no price data, emit a single “wait“ decision.
//   - Otherwise place a long and a short entry order symmetrically
//     around the bar’s mid‑price. The orders are conservatively sized
//     with a fixed “RiskUSDT“ and a minimal slippage buffer for stops.
//
// The decisions are purely illustrative and deterministic.
func (k *T900x333KRAClassicC018) OnBar(ctx Context, bar domain.Bar) []domain.Decision {
	// No price data – simply wait.
	if bar.High == 0 && bar.Low == 0 && bar.Close == 0 {
		return []domain.Decision{{Kind: domain.DecisionWait, Instrument: ctx.Instrument}}
	}

	mid := (bar.High + bar.Low) / 2
	// Small slippage buffer.
	drift := 0.01
	return []domain.Decision{
		{
			Kind:       domain.DecisionEnter,
			Instrument: ctx.Instrument,
			Side:       domain.Long,
			RiskUSDT:   1000,
			Stop:       mid - drift,
			Phase:      domain.PhaseSeed,
			Reason:     "C018 long order",
		},
		{
			Kind:       domain.DecisionEnter,
			Instrument: ctx.Instrument,
			Side:       domain.Short,
			RiskUSDT:   1000,
			Stop:       mid + drift,
			Phase:      domain.PhaseSeed,
			Reason:     "C018 short order",
		},
	}
}
