package strategy

import "github.com/huliye24/emergenzix/platform/core/domain"

// NetProfit computes net profit from entry to exit after deducting cost.
// It assumes the entry price is the Open of the first bar and the exit
// price is the Close of the last bar. If less than two bars are
// provided it returns 0 and false for exit.
func NetProfit(bars []domain.Bar, cost float64) (float64, bool) {
	if len(bars) < 2 {
		return 0, false
	}
	profit := bars[len(bars)-1].Close - bars[0].Open
	profit -= cost
	return profit, true
}

// FirstNetProfitExit returns true if the first net‑profit window has been
// achieved, i.e. the net profit from the entry (first bar open) to the
// last bar close, after deducting cost, is positive.
func FirstNetProfitExit(bars []domain.Bar, cost float64) bool {
	if len(bars) < 2 {
		return false
	}
	profit := bars[len(bars)-1].Close - bars[0].Open
	profit -= cost
	return profit > 0
}
