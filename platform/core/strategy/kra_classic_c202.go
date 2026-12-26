package strategy

import (
	"time"
)

// Trade represents a frozen outcome for a single trade.
// No additional fields are required for the offline simulation.
// The No field is retained only for identity and debugging.
// The Time field must be in UTC; dates are extracted using the local
// goroutine's time zone.
// The NetProfit field denotes the realized profit or loss after all
// charges. Positive values are gains.
//
// Example: Trade{No: "T1", Time: time.Date(2024,1,1,10,0,0,0,time.UTC), NetProfit: 10.5}
//
// All fields are exported to allow test construction.
//
// The struct is simple and immutable.
//
// 2026-12-26: Created for KRA C202.

type Trade struct {
	No        string
	Time      time.Time
	NetProfit float64
}

// Result contains aggregated per‑day statistics for a C202 analysis.
// NetProfitByDate maps the calendar day (YYYY‑MM‑DD) to the sum of
// NetProfit values for trades on that day.
// TradeCountByDate maps the same key to the number of trades executed.
// Overtrade is true when any day’s trade count exceeds the supplied
// threshold.

type Result struct {
	NetProfitByDate  map[string]float64
	TradeCountByDate map[string]int
	Overtrade        bool
}

// AnalyzeC202 processes the slice of frozen trades and produces a Result.
// The overtradeThresh parameter is the maximum allowed number of trades per
// calendar day; exceeding it sets Result.Overtrade to true.
//
// An empty trades slice yields empty maps and Overtrade false. The function
// does not modify the input slice.
func AnalyzeC202(trades []Trade, overtradeThresh int) Result {
	res := Result{
		NetProfitByDate:  make(map[string]float64),
		TradeCountByDate: make(map[string]int),
		Overtrade:        false,
	}
	for _, t := range trades {
		date := t.Time.UTC().Format("2006-01-02")
		res.NetProfitByDate[date] += t.NetProfit
		res.TradeCountByDate[date] += 1
	}
	if overtradeThresh > 0 {
		for _, cnt := range res.TradeCountByDate {
			if cnt > overtradeThresh {
				res.Overtrade = true
				break
			}
		}
	}
	return res
}
