package strategy

// DoublePanicParams defines threshold values for the double panic indicator.
// A trade signal is produced when current indices exceed these thresholds.
//
// FearThreshold: the minimum value of the fear/fear index.
// VolThreshold:  the minimum volatility value.
type KRAC157DoublePanicParams struct {
	FearThreshold float64
	VolThreshold  float64
}

// DoublePanicInput holds the latest indicator values.
//
// FearIndex: computed fear/fear indicator value.
// Volatility: computed volatility metric.
// The struct is intentionally minimal as this is a pure logic test.

type KRAC157DoublePanicInput struct {
	FearIndex  float64
	Volatility float64
}

// DoublePanicTrigger returns true when both the fear index exceeds the
// FearThreshold and the volatility exceeds the VolThreshold.
// It is a side‑effect free predicate and can be tested deterministically.
func KRAC157DoublePanicTrigger(in KRAC157DoublePanicInput, p KRAC157DoublePanicParams) bool {
	return in.FearIndex > p.FearThreshold && in.Volatility > p.VolThreshold
}
