package strategy

import "github.com/huliye24/emergenzix/platform/core/domain"

// ClassicC103Input holds the input bars for the strategy.
type KRAC103ClassicC103Input struct {
	Bars []domain.Bar
}

// ClassicC103Result holds the result of the strategy.
type KRAC103ClassicC103Result struct {
	Signal string
}

// ClassicC103 determines whether the most recent movement is a trend up or a reversal.
// If the closing price of the last bar is higher than the previous, the result
// is "trend". If it is lower, the result is "reversal". If equal, the result
// is "neutral".
func KRAC103ClassicC103(in KRAC103ClassicC103Input) KRAC103ClassicC103Result {
	if len(in.Bars) < 2 {
		return KRAC103ClassicC103Result{Signal: "unknown"}
	}
	last := in.Bars[len(in.Bars)-1]
	prev := in.Bars[len(in.Bars)-2]
	if last.Close > prev.Close {
		return KRAC103ClassicC103Result{Signal: "trend"}
	}
	if last.Close < prev.Close {
		return KRAC103ClassicC103Result{Signal: "reversal"}
	}
	return KRAC103ClassicC103Result{Signal: "neutral"}
}
