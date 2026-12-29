package state64

// LegacyState64Descriptor identifies the existing six-bit descriptive baseline.
// It describes the current Compute semantics; it does not evaluate a model.
type LegacyState64Descriptor struct {
	ModelID      string    `json:"model_id"`
	ModelVersion string    `json:"model_version"`
	Purpose      string    `json:"purpose"`
	BitNames     [6]string `json:"bit_names"`
	Packing      string    `json:"packing"`
	Trend        string    `json:"trend"`
	Momentum     string    `json:"momentum"`
	Volume       string    `json:"volume"`
	TakerBuy     string    `json:"taker_buy"`
	Volatility   string    `json:"volatility"`
	AsOf         string    `json:"as_of"`
	Availability string    `json:"availability"`

	DescriptiveOnly                       bool `json:"descriptive_only"`
	NotT328Validated                      bool `json:"not_t328_validated"`
	NoIndependentBullBearModel            bool `json:"no_independent_bull_bear_model"`
	NoStateProbabilities                  bool `json:"no_state_probabilities"`
	NoFullOrderBookLiquidityDynamics      bool `json:"no_full_order_book_liquidity_dynamics"`
	NoValidatedCausalVelocityAcceleration bool `json:"no_validated_causal_velocity_acceleration"`
}

// DescribeLegacyState64 returns a value snapshot of the legacy baseline's
// metadata. BitNames is copied by value from the package's canonical ordering,
// which callers must treat as read-only.
func DescribeLegacyState64() LegacyState64Descriptor {
	return LegacyState64Descriptor{
		ModelID:                               "state64",
		ModelVersion:                          "legacy-descriptive-v1",
		Purpose:                               "Six-bit descriptive market feature snapshot; neither an entry signal nor a prediction.",
		BitNames:                              BitNames,
		Packing:                               "MSB-first in BitNames order; six binary features encode an integer 0..63.",
		Trend:                                 "Daily and 4h closes: EMA200 (seed first close), percentage change over 20 bars. Up strictly above +0.5%, down strictly below -0.5%, otherwise range; index < 220 or zero earlier EMA yields unknown. A trend bit is 1 only for up; a zero bit alone cannot distinguish down, range or unknown.",
		Momentum:                              "Latest closed 4h close strictly above the immediately preceding closed 4h close.",
		Volume:                                "Latest closed 4h Bar.Volume strictly above the median of the preceding 20 closed 4h Bar.Volume values.",
		TakerBuy:                              "Latest closed 4h quote volume > 0 and taker-buy quote volume / quote volume > 0.5; a zero bit alone is not a missing-data verdict.",
		Volatility:                            "ATR14 uses the arithmetic mean of the most recent up to 14 true ranges (first bar high-low; subsequent max of high-low and absolute distances from previous close). Bit is 1 only when latest closed 4h ATR14 exceeds median of the preceding 20 ATR14 values.",
		AsOf:                                  "Compute requires positive asOfMs, filters each input to CloseTime <= asOfMs before sorting by close time, and errors if either has fewer than 220 closed bars; exactly 220 bars do not yet establish a known trend.",
		Availability:                          "Compute checks close time, not source ingestion or per-feature availability. ObservedState is a separate contract validating 0 < BarEnd <= cutoff and each 0 < Inputs timestamp <= cutoff; direction is independent of packed bits. State64 alone does not establish point-in-time data availability.",
		DescriptiveOnly:                       true,
		NotT328Validated:                      true,
		NoIndependentBullBearModel:            true,
		NoStateProbabilities:                  true,
		NoFullOrderBookLiquidityDynamics:      true,
		NoValidatedCausalVelocityAcceleration: true,
	}
}
