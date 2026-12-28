package historical

import (
	"errors"
	"fmt"
	"math"
)

// IntervalScore computes coverage, average width, mean interval score and
// count for fixed prediction intervals given lower and upper bounds and realized values.
// alpha is the nominal confidence level (between 0 and 1 exclusive).
// It returns an error if inputs are invalid.
func T900x152IntervalScore(lowers, uppers, realized []float64, alpha float64) (coverage float64, avgWidth float64, meanScore float64, count int, err error) {
	// Basic validation
	if alpha <= 0 || alpha >= 1 {
		return 0, 0, 0, 0, fmt.Errorf("alpha must be in (0,1), got %v", alpha)
	}
	n := len(lowers)
	if n == 0 {
		return 0, 0, 0, 0, errors.New("input slices must be non-empty")
	}
	if len(uppers) != n || len(realized) != n {
		return 0, 0, 0, 0, errors.New("lower, upper and realized slices must have equal length")
	}
	var totalWidth, totalScore float64
	var covCount int
	for i := 0; i < n; i++ {
		low := lowers[i]
		up := uppers[i]
		y := realized[i]
		// Check finiteness
		if math.IsInf(low, 0) || math.IsInf(up, 0) || math.IsInf(y, 0) || math.IsNaN(low) || math.IsNaN(up) || math.IsNaN(y) {
			return 0, 0, 0, 0, fmt.Errorf("finite values required, got %v %v %v", low, up, y)
		}
		if low > up {
			return 0, 0, 0, 0, fmt.Errorf("lower bound %v greater than upper %v at index %d", low, up, i)
		}
		width := up - low
		if math.IsInf(width, 0) {
			return 0, 0, 0, 0, fmt.Errorf("width overflow at index %d", i)
		}
		score := width
		if y < low {
			diff := low - y
			penalty := (2 / alpha) * diff
			if math.IsInf(penalty, 0) {
				return 0, 0, 0, 0, fmt.Errorf("penalty overflow on low miss at index %d", i)
			}
			score += penalty
		} else if y > up {
			diff := y - up
			penalty := (2 / alpha) * diff
			if math.IsInf(penalty, 0) {
				return 0, 0, 0, 0, fmt.Errorf("penalty overflow on high miss at index %d", i)
			}
			score += penalty
		}
		if math.IsInf(score, 0) {
			return 0, 0, 0, 0, fmt.Errorf("score overflow at index %d", i)
		}
		totalWidth += width
		totalScore += score
		if y >= low && y <= up {
			covCount++
		}
	}
	return float64(covCount) / float64(n), totalWidth / float64(n), totalScore / float64(n), n, nil
}
