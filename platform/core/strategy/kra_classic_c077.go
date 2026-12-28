package strategy

import "time"

// MarketDataRecord represents a snapshot of market liquidity data.
// It records basic metrics for a single timestamp.
// Fields are used by ComputeLiquidity.
type KRAC077MarketDataRecord struct {
	Timestamp time.Time
	Volume    float64
	Spread    float64
	Fee       float64
}

// LiquidityMetrics holds average volume, spread, and fee for
// weekdays (Mon‑Fri) and weekends (Sat‑Sun).
// These are the metrics calculated by ComputeLiquidity.
// All fields are exported so tests can compare them.

type KRAC077LiquidityMetrics struct {
	AvgVolumeWeekday float64
	AvgSpreadWeekday float64
	AvgFeeWeekday    float64
	AvgVolumeWeekend float64
	AvgSpreadWeekend float64
	AvgFeeWeekend    float64
}

// ComputeLiquidity calculates average volume, spread, and fee for
// weekdays (Mon‑Fri) and weekends (Sat‑Sun) from a slice of
// MarketDataRecord. It returns zeroed LiquidityMetrics if the input
// slice is nil or empty.
func KRAC077ComputeLiquidity(records []KRAC077MarketDataRecord) KRAC077LiquidityMetrics {
	if len(records) == 0 {
		return KRAC077LiquidityMetrics{}
	}

	var wkSumVol, wkSumSpd, wkSumFee float64
	var wkCnt int

	var weSumVol, weSumSpd, weSumFee float64
	var weCnt int

	for _, r := range records {
		wd := r.Timestamp.Weekday()
		if wd == time.Saturday || wd == time.Sunday {
			weSumVol += r.Volume
			weSumSpd += r.Spread
			weSumFee += r.Fee
			weCnt++
		} else {
			wkSumVol += r.Volume
			wkSumSpd += r.Spread
			wkSumFee += r.Fee
			wkCnt++
		}
	}

	var m KRAC077LiquidityMetrics
	if wkCnt > 0 {
		m.AvgVolumeWeekday = wkSumVol / float64(wkCnt)
		m.AvgSpreadWeekday = wkSumSpd / float64(wkCnt)
		m.AvgFeeWeekday = wkSumFee / float64(wkCnt)
	}
	if weCnt > 0 {
		m.AvgVolumeWeekend = weSumVol / float64(weCnt)
		m.AvgSpreadWeekend = weSumSpd / float64(weCnt)
		m.AvgFeeWeekend = weSumFee / float64(weCnt)
	}
	return m
}
