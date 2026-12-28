package strategy

import (
	"sort"
)

// SymbolData holds a symbol identifier and its historical prices ordered
// from oldest to newest (index 0 is the earliest). The struct is exported so
// test code and potential callers can construct sample data.
//
// Example: SymbolData{Symbol: "BTCUSDT", Prices: []float64{10200, 10300, 10450}}
//
// The slice is kept public to avoid unnecessary getters, as the framework
// focuses on concise, deterministic code.
//
// Go 1.22 – no external dependencies.

type T900x320SymbolData struct {
	Symbol string
	Prices []float64
}

// CrossSectionRelativeStrengthMomentum calculates a simple momentum score for
// each symbol based on the difference between the most recent price and the
// price 'period' ticks earlier. Symbols with insufficient data are omitted.
//
// The returned slice contains the symbols sorted by descending momentum;
// ties are broken alphabetically. The function is pure, deterministic and
// uses only the standard library, making it suitable for offline research.
//
// Parameters:
//
//	symbols – slice of SymbolData with historical price data.
//	period  – number of ticks behind the most recent to compare.
//
// Returns:
//
//	[]string – ordered symbol identifiers.
func T900x320CrossSectionRelativeStrengthMomentum(symbols []T900x320SymbolData, period int) []string {
	if period <= 0 {
		return []string{}
	}

	type sm struct {
		Symbol   string
		Momentum float64
	}
	var arr []sm

	for _, d := range symbols {
		n := len(d.Prices)
		if n <= period {
			continue
		}
		momentum := d.Prices[n-1] - d.Prices[n-1-period]
		arr = append(arr, sm{Symbol: d.Symbol, Momentum: momentum})
	}

	sort.Slice(arr, func(i, j int) bool {
		if arr[i].Momentum == arr[j].Momentum {
			return arr[i].Symbol < arr[j].Symbol
		}
		return arr[i].Momentum > arr[j].Momentum
	})

	result := make([]string, len(arr))
	for i, s := range arr {
		result[i] = s.Symbol
	}
	return result
}
