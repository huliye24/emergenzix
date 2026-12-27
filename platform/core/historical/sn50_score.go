package historical

import (
	"errors"
	"math"
	"time"
)

// ScoreResult holds a simple metric for score evaluation.
// TotalPctError represents the mean absolute percentage error
// between a simulated price path and the settled ground truth.
// The struct is intentionally minimal and ready for future
// extensions.
//
// Exported: ScoreResult

type ScoreResult struct {
	TotalPctError float64
}

// ScoreSynthCrypto provides a public API for evaluating synthetic
// crypto price paths against settled data.
// The struct currently has no fields but groups the scoring
// logic together. It mirrors the style used in other
// historical modules.
//
// Exported: ScoreSynthCrypto

type ScoreSynthCrypto struct{}

// ErrLengthMismatch is returned if the simulated and settled price
// slices differ in length.
var ErrLengthMismatch = errors.New("simulated and settled price slices have different lengths")

// ErrZeroSettled is returned if a settled price of zero occurs
// which would cause a division‑by‑zero.
var ErrZeroSettled = errors.New("settled price contains zero value, cannot compute percent error")

// Score computes the average absolute percent error between
// simulated and settled price arrays. It returns a ScoreResult.
// A zero average indicates identical input sequences.
// The start time argument is currently unused but kept for
// possible future extensions.
func (ScoreSynthCrypto) Score(sim []float64, settled []float64, _ time.Time) (ScoreResult, error) {
	if len(sim) != len(settled) {
		return ScoreResult{}, ErrLengthMismatch
	}
	var sum float64
	for i, s := range sim {
		if settled[i] == 0 {
			return ScoreResult{}, ErrZeroSettled
		}
		diff := math.Abs((settled[i]-s)/settled[i]) * 100
		sum += diff
	}
	avgErr := 0.0
	if len(sim) > 0 {
		avgErr = sum / float64(len(sim))
	}
	return ScoreResult{TotalPctError: avgErr}, nil
}
