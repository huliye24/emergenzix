package strategy

// KraClassicC105 implements a simple strategy that increases position size on rising prices and
// removes inversely added positions on falling prices. The delta represents the incremental
// size added for each upward move until a downward move removes the most recent addition.
// The strategy is deterministic and stateless between runs except for the cumulative
// position that is returned for the input price slice.

type KRAC105KraClassicC105 struct {
	// Delta is the incremental position size to add when the price rises.
	// It should be positive. If zero or negative, the strategy will not alter
	// positions.
	Delta float64
}

// Run executes the strategy over the given price series. It returns a slice of cumulative
// positions aligning with the provided prices. The first slice element corresponds to
// a zero position before processing the first price.
func (s *KRAC105KraClassicC105) Run(prices []float64) []float64 {
	positions := make([]float64, len(prices))
	if len(prices) == 0 {
		return positions
	}
	var currPos float64
	var prevPrice float64 = prices[0]
	var added bool
	// Initialize first position as zero (before processing any price movement).
	positions[0] = currPos
	for i := 1; i < len(prices); i++ {
		p := prices[i]
		if p > prevPrice {
			if !added {
				currPos += s.Delta
				added = true
			}
		} else if p < prevPrice {
			if added {
				currPos -= s.Delta
				if currPos < 0 {
					currPos = 0
				}
				added = false
			}
		}
		positions[i] = currPos
		prevPrice = p
	}
	return positions
}
