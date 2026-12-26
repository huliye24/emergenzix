package strategy

import (
	"math/rand"
)

// Stats holds results of a simulation.
// MeanFinal is the mean final wealth across trials.
// RuinProb is the estimated probability that wealth fell below a very small threshold.
// For the baseline strategy, RuinProb is 0.
//
// The simulation runs for "steps" rounds using an independent Bernoulli
// expectation each round.  A trial is considered ruined if the capital falls
// below a threshold of 1% of the original capital.
//
// The baseline strategy simply holds the capital unchanged.

// Stats holds results of a single simulation.
// It is deliberately simple and serializable.

type Stats struct {
	MeanFinal float64
	RuinProb  float64
}

// RunFixedKelly simulates a fixed-Kelly strategy over a number of trials.
// Parameters:
//   initial   – starting capital.
//   winProb   – probability of a winning trade (must be in (0,1)).
//   steps     – number of rounds per trial.
//   trials    – number of Monte-Carlo trials.
func RunFixedKelly(initial float64, winProb float64, steps int, trials int) Stats {
	if initial <= 0 {
		return Stats{}
	}
	// Kelly fraction for an even-money bet:
	f := 2*winProb - 1
	if f < 0 {
		f = 0
	}
	if f > 1 {
		f = 1
	}
	threshold := 0.01 * initial
	sumFinal := 0.0
	ruinCount := 0
	rng := rand.New(rand.NewSource(0))
	for t := 0; t < trials; t++ {
		capital := initial
		ruined := false
		for s := 0; s < steps; s++ {
			if rng.Float64() < winProb {
				capital *= 1 + f
			} else {
				capital *= 1 - f
			}
			if capital < threshold {
				ruined = true
				break
			}
		}
		if ruined {
			ruinCount++
		}
		sumFinal += capital
	}
	return Stats{
		MeanFinal: sumFinal / float64(trials),
		RuinProb:  float64(ruinCount) / float64(trials),
	}
}

// RunBaseline returns a Stats where the wealth never changes and no ruin occurs.
func RunBaseline(initial float64) Stats {
	if initial <= 0 {
		return Stats{}
	}
	return Stats{MeanFinal: initial, RuinProb: 0}
}
