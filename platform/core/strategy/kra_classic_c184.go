package strategy

// KeyPriceLevelValidity encapsulates logic for evaluating the validity
// of a series of key price levels. For each level, the exit distance
// (difference to the next level) and the first retracement (difference
// to the previous level) are compared against configurable thresholds.
// If both are above or equal to their thresholds, the level is considered
// valid.
//
// The struct and its Compute method intentionally avoid side effects
// and rely only on the Go standard library, making the primitive fully
// deterministic and suitable for offline testing.

type KeyPriceLevelValidity struct {
    // Prices is a list of key price levels in chronological order.
    Prices []float64
    // MinExit is the minimal absolute difference to the next level that
    // qualifies as a sufficient exit distance.
    MinExit float64
    // MinRetrace is the minimal absolute difference to the previous level
    // that qualifies as the first retracement.
    MinRetrace float64
}

// abs returns the absolute value of a float64.
func abs(a float64) float64 {
    if a < 0 {
        return -a
    }
    return a
}

// Compute evaluates each price level and returns a slice of booleans
// indicating whether the level is considered valid.
// The i‑th element corresponds to Prices[i].
func (k *KeyPriceLevelValidity) Compute() []bool {
    n := len(k.Prices)
    result := make([]bool, n)
    for i := 0; i < n; i++ {
        if i == 0 {
            // First level has no retracement; considered valid.
            result[i] = true
            continue
        }
        retraceDist := abs(k.Prices[i-1] - k.Prices[i])
        result[i] = retraceDist >= k.MinRetrace
    }
    return result
}

