package strategy

const (
	SignalLong  = "LONG"
	SignalShort = "SHORT"
	SignalFlat  = "FLAT"
)

// KRAClassicC223Params holds configuration for the c223 strategy.
// Lookback specifies the number of candles used to compute the SMA.
// Threshold is the price difference relative to the SMA needed to
// issue a long or short signal.
//
// The zero value defaults to a sensible configuration via constructor.
//
// No external dependencies are used.

type KRAClassicC223Params struct {
	Lookback  int
	Threshold float64
}

// NewKRAClassicC223Params returns a configuration struct. Negative or zero
// lookback values default to one.
func NewKRAClassicC223Params(lookback int, threshold float64) KRAClassicC223Params {
	if lookback <= 0 {
		lookback = 1
	}
	return KRAClassicC223Params{Lookback: lookback, Threshold: threshold}
}

// Signal computes a trading signal based on the last price relative to a
// simple moving average of the lookback window. If the last price exceeds
// sma+Threshold the signal is LONG; if it falls below sma-Threshold it is
// SHORT; otherwise it is FLAT.
//
// data is expected to be in chronological order with the most recent price
// as the last element.
func Signal(data []float64, params KRAClassicC223Params) string {
	if len(data) == 0 {
		return SignalFlat
	}
	look := params.Lookback
	if look <= 0 || look > len(data) {
		look = len(data)
	}
	sum := 0.0
	for _, v := range data[:look] {
		sum += v
	}
	sma := sum / float64(look)
	last := data[len(data)-1]
	diff := last - sma
	if diff > params.Threshold {
		return SignalLong
	}
	if diff < -params.Threshold {
		return SignalShort
	}
	return SignalFlat
}

// IsReverse reports whether the transition from prev to curr represents
// a reversal of trend. A reversal is defined as a LONG to SHORT or
// SHORT to LONG transition.
func IsReverse(prev, curr string) bool {
	return (prev == SignalLong && curr == SignalShort) || (prev == SignalShort && curr == SignalLong)
}
