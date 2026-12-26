package strategy

// KraClassicC246 implements scoring for five-dimensional signal evidence.
// It evaluates contributions from state, trend, volatility, trade, and trigger.
// Currently each dimension contributes linearly and equally. Future
// extensions may introduce weightings or more sophisticated logic.

type KraClassicC246 struct{}

// C246Params holds the five independent signal dimensions for scoring.
type C246Params struct {
	State      int
	Trend      int
	Volatility int
	Trade      int
	Trigger    int
}

// Score returns the composite score derived from the provided parameters.
func (k *KraClassicC246) Score(p C246Params) int {
	return p.State + p.Trend + p.Volatility + p.Trade + p.Trigger
}
