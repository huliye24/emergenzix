package strategy

import "math"

// ComputeEMA calculates the Exponential Moving Average (EMA) for a slice of
// price data over the specified period. It returns a slice of the same length
// where each element is the EMA up to that point. The first EMA value is the
// same as the first data point.
//
// If period < 1, the function returns a slice identical to the input.
func KRAC150ComputeEMA(data []float64, period int) []float64 {
	if period < 1 || len(data) == 0 {
		return data
	}
	alpha := 2.0 / (float64(period) + 1.0)
	ema := make([]float64, len(data))
	ema[0] = data[0]
	for i := 1; i < len(data); i++ {
		ema[i] = alpha*data[i] + (1-alpha)*ema[i-1]
	}
	return ema
}

// DetectBandConvergence returns true if any point in the band where the
// absolute difference between the upper and lower series is less than or equal
// to the provided threshold.
//
// If the slices are of differing length, the function returns false.
func KRAC150DetectBandConvergence(upper, lower []float64, threshold float64) bool {
	if len(upper) != len(lower) {
		return false
	}
	for i := 0; i < len(upper); i++ {
		if math.Abs(upper[i]-lower[i]) <= threshold {
			return true
		}
	}
	return false
}

// VolumeMovingAverage computes a simple moving average of the volume slice
// using the specified period. For indices earlier than period-1, the average
// is taken over all values seen so far.
func KRAC150VolumeMovingAverage(vol []float64, period int) []float64 {
	if period < 1 || len(vol) == 0 {
		return vol
	}
	avg := make([]float64, len(vol))
	sum := 0.0
	for i := 0; i < len(vol); i++ {
		sum += vol[i]
		if i >= period {
			sum -= vol[i-period]
		}
		n := period
		if i < period {
			n = i + 1
		}
		avg[i] = sum / float64(n)
	}
	return avg
}

// VolumeChangePerc computes the percentage change between successive volume
// values. The first element is set to 0.0.
func KRAC150VolumeChangePerc(vol []float64) []float64 {
	if len(vol) == 0 {
		return vol
	}
	pct := make([]float64, len(vol))
	pct[0] = 0.0
	for i := 1; i < len(vol); i++ {
		if vol[i-1] == 0 {
			pct[i] = math.NaN()
			continue
		}
		pct[i] = (vol[i] / vol[i-1]) - 1
	}
	return pct
}

// CompareEMAAndVolume compares a simple EMA series to a single EMA and a
// single volume level. If the EMA series is within a small epsilon of the
// single EMA for any point, and the volume change is above a threshold, the
// function returns true.
func KRAC150CompareEMAAndVolume(emaSeries []float64, singleEMA []float64, epsilon float64, volPerc []float64, volThreshold float64) bool {
	if len(emaSeries) != len(singleEMA) || len(emaSeries) != len(volPerc) {
		return false
	}
	for i := 0; i < len(emaSeries); i++ {
		if math.Abs(emaSeries[i]-singleEMA[i]) <= epsilon && volPerc[i] >= volThreshold {
			return true
		}
	}
	return false
}
