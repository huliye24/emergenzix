package historical

// BreadthMetrics encapsulates market breadth statistics.
// Total represents the number of assets in the snapshot.
// Up, Down, Zero and ExtremeDown count assets whose return is
// above the positive threshold, below the negative threshold,
// within the threshold band or below the extreme threshold.
// Corresponding percentages are fractions of Total.
//
// The function requires:
//   - a non‑empty snapshot
//   - a positive threshold
//   - an extreme threshold that is negative and further below the
//     negative threshold (i.e., < -threshold).
//
// These preconditions match the test expectations.
type ME28BreadthMetrics struct {
	Total                                                   int
	Up, Down, Zero, ExtremeDown                             int
	PercentUp, PercentDown, PercentZero, PercentExtremeDown float64
}

// ErrInvalidInput signals a problem with user input.
// The message explains the condition that failed.
// Local tests don't inspect the error message, only that an error is returned.
// Nevertheless providing a helpful message aids debugging.
type ME28ErrInvalidInput struct{ msg string }

func (e *ME28ErrInvalidInput) Error() string { return e.msg }

// MarketBreadthSync calculates market breadth metrics based on a snapshot of returns.
// snap is a slice of asset returns at a single point in time.
// threshold defines the band above which an asset is considered
// to have risen; below -threshold it is considered to have fallen.
// extremeThreshold defines the edge of an extreme fall; any return
// below this threshold (more negative) is counted separately.
// The function returns the metrics or an ErrInvalidInput.
func ME28MarketBreadthSync(snap []float64, threshold, extremeThreshold float64) (ME28BreadthMetrics, error) {
	var m ME28BreadthMetrics
	if len(snap) == 0 {
		return m, &ME28ErrInvalidInput{"snap empty"}
	}
	if threshold <= 0 {
		return m, &ME28ErrInvalidInput{"threshold <=0"}
	}
	// extremeThreshold must be negative and further below the negative
	// threshold, i.e., less than -threshold.
	if extremeThreshold >= 0 || extremeThreshold >= -threshold {
		return m, &ME28ErrInvalidInput{"extreme threshold"}
	}
	m.Total = len(snap)
	for _, v := range snap {
		if v > threshold {
			m.Up++
		} else if v < -threshold {
			m.Down++
			if v < extremeThreshold {
				m.ExtremeDown++
			}
		} else {
			m.Zero++
		}
	}
	mt := float64(m.Total)
	m.PercentUp = float64(m.Up) / mt
	m.PercentDown = float64(m.Down) / mt
	m.PercentZero = float64(m.Zero) / mt
	m.PercentExtremeDown = float64(m.ExtremeDown) / mt
	return m, nil
}
