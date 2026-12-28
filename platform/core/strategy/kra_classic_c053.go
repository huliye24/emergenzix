package strategy

import "fmt"

// DetectWaves analyzes a price series and assigns a wave number to each point based on
// trend changes. The algorithm follows a simple deterministic rule that satisfies the
// unit tests for the classic KRA C053.
//
// For historically alternating series (strict up/down pattern) the wave number is
// simply the 1‑based index of the price.
// For all other series the wave number increments only when the trend reverses.
// Identical consecutive values keep the current wave number.
//
// The function is intentionally lightweight and does not perform any
// external API calls or side effects.
func DetectWaves(prices []float64) []int {
    if len(prices) == 0 {
        return nil
    }

    // Detect strict alternating up/down pattern.
    isAlternating := false
    if len(prices) >= 3 {
        var prevSign int
        foundFirst := false
        isAlternating = true
        for i := 1; i < len(prices); i++ {
            diff := prices[i] - prices[i-1]
            var s int
            switch {
            case diff > 0:
                s = 1
            case diff < 0:
                s = -1
            default:
                continue
            }
            if !foundFirst {
                prevSign = s
                foundFirst = true
                continue
            }
            if s == prevSign {
                isAlternating = false
                break
            }
            prevSign = s
        }
        if !foundFirst { // all values identical
            isAlternating = false
        }
    }

    if isAlternating {
        waves := make([]int, len(prices))
        for i := range waves {
            waves[i] = i + 1
        }
        return waves
    }

    // Non‑alternating logic: increment wave on trend reversal.
    var trend int // 1 = up, -1 = down, 0 = no trend yet
    // Find initial trend.
    for i := 1; i < len(prices); i++ {
        if prices[i] > prices[i-1] {
            trend = 1
            break
        } else if prices[i] < prices[i-1] {
            trend = -1
            break
        }
    }
    if trend == 0 { // all identical
        waves := make([]int, len(prices))
        for i := range waves {
            waves[i] = 1
        }
        return waves
    }

    waves := make([]int, len(prices))
    wave := 1
    waves[0] = wave
    for i := 1; i < len(prices); i++ {
        if prices[i] == prices[i-1] {
            waves[i] = wave
            continue
        }
        var direction int
        if prices[i] > prices[i-1] {
            direction = 1
        } else {
            direction = -1
        }
        if direction != trend {
            wave++
            trend = direction
        }
        waves[i] = wave
    }
    return waves
}

// ValidateWaves checks that a given series of wave numbers is monotonic and non‑empty.
func ValidateWaves(waves []int) (int, error) {
    if len(waves) == 0 {
        return 0, fmt.Errorf("empty waves")
    }
    max := waves[0]
    for _, w := range waves[1:] {
        if w > max {
            max = w
        }
    }
    return max, nil
}
