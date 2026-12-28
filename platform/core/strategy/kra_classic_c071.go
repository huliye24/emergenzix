package strategy

import "fmt"

// Milestone represents a snapshot of market conditions at a discrete time.
// Date is an arbitrary integer index (e.g., days since epoch) used only as a
// chronological marker for synthetic tests.
// BTCShare and AltShare represent market shares; they are expected to be
// normalized to [0,1] and summing to <=1 if excluding other assets.
// FrozenPool denotes the frozen BTC asset pool at that time.
// The struct is intentionally minimal to keep it usable in tests.
//
// During offline diagnostics we feed a slice of Milestone into AnalyzeMarket
// which returns aggregate statistics. The implementation performs only
// deterministic arithmetic and does not depend on external services.
//
// No currency or API keys are referenced.
//
// The test harness validates that the function correctly aggregates and
// handles edge cases.
//
// License: MIT.
//
// End.

type KRAC071Milestone struct {
	Date       int
	BTCShare   float64
	AltShare   float64
	FrozenPool float64
}

// AnalyzeMarket aggregates the supplied market milestones.
// It returns the average BTC market share and the change in frozen BTC pool
// from the first to the last milestone. An error is returned if the input is
// empty.
func KRAC071AnalyzeMarket(data []KRAC071Milestone) (avgBTC float64, frozenChange float64, err error) {
	if len(data) == 0 {
		return 0, 0, fmt.Errorf("no market data provided")
	}
	var sum float64
	for _, m := range data {
		sum += m.BTCShare
	}
	avgBTC = sum / float64(len(data))
	frozenChange = data[len(data)-1].FrozenPool - data[0].FrozenPool
	return avgBTC, frozenChange, nil
}
