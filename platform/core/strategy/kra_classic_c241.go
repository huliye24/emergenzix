package strategy

// MarketState represents the classification of market activity.
// It is deliberately simple and deterministic, using only data from
// GameMasterContext so that it can be used in offline research
// without relying on live market feeds.
//
// Value strings are stable and lower‑case to avoid accidental
// case‑sensitive comparison bugs in downstream code.

type MarketState string

const (
	StateTrend          MarketState = "trend"
	StateMeanReversion  MarketState = "meanreversion"
	StateHighVolatility MarketState = "highvolatility"
	StateLowVolatility  MarketState = "lowvolatility"
)

// DetermineMarketState classifies the market activity based on
// the DivergenceScore present in the supplied GameMasterContext.
// The heuristics are intentionally simple:
//   * DivergenceScore > 0.8  -> trend
//   * 0.6 < DivergenceScore <= 0.8 -> meanreversion
//   * 0.3 < DivergenceScore <= 0.6  -> highvolatility
//   * DivergenceScore <= 0.3         -> lowvolatility
//
// The mapping is deterministic and can be reproduced with synthetic
// data, making it suitable for offline testing.
func DetermineMarketState(ctx *GameMasterContext) MarketState {
	if ctx == nil {
		return StateLowVolatility
	}
	score := ctx.DivergenceScore
	switch {
	case score > 0.8:
		return StateTrend
	case score > 0.6:
		return StateMeanReversion
	case score > 0.3:
		return StateHighVolatility
	default:
		return StateLowVolatility
	}
}

// String implements fmt.Stringer for MarketState.
func (s MarketState) String() string { return string(s) }
