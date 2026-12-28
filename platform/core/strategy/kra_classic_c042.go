package strategy

// KRAClassicC042 implements a simplified disposal‑effect strategy.
// It decides whether to sell based on the realized cost and unrealised PnL.

// KRAClassicC042 is a marker type – no state is maintained.
type T900x357KRAClassicC042 struct{}

// SellDecision returns true when unrealisedPnL is less than or equal to
// the realizedCost.  This simplistic rule emulates a cost‑aware
// disposal strategy for the purposes of this kata.
func (k *T900x357KRAClassicC042) SellDecision(realizedCost, unrealisedPnL float64) bool {
	return unrealisedPnL <= realizedCost
}
