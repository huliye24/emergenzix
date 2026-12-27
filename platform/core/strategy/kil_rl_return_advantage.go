package strategy

import (
	"errors"
	"math"
)

// Episode represents a synthetic episode with rewards and terminal flags.
// Rewards contain the scalar reward received after each action, and
// Terminals is a slice of equal length indicating whether the episode
// ended immediately after the corresponding reward.  A nil or empty slice
// for Terminals indicates an unfinished episode, resulting in an
// error when computing returns.
// The Episode ID is used only for debugging or display purposes.
//
//     rewards   : []float64{ r0, r1, …, rN }
//     terminals : []bool{ t0, t1, …, tN }  (true means episode end after this step)
//     ID       : string
//
// In all functions below the input slices are treated as immutable.
// Caller may safely share them without fear of mutation.
// Each function returns an error if gamma is outside [0,1], an
// unknown terminal flag is found, lengths mismatch or a numeric
// overflow occurs.
//
// Base usage example:
//   ep := Episode{ID: "demo", Rewards: []float64{1, 2, 3}, Terminals: []bool{false, false, true}}
//   ret, err := DiscountedReturns(ep, 0.9)
//   adv, err := Advantages(ep, ret, []float64{0, 0, 0})

// Episode holds the information needed to compute returns and advantages.
// It remains minimal to avoid future coupling.
type KILRL04Episode struct {
	ID        string
	Rewards   []float64
	Terminals []bool
}

// DiscountedReturns returns the discounted return at every time step of the
// episode.  The discount factor gamma must be in [0, 1].  The result is a slice
// of the same length as Rewards.  An error is returned if gamma is invalid,
// episode length is zero, lengths of Rewards and Terminals differ, no
// terminal flag is present or a numeric overflow would occur.
func KILRL04DiscountedReturns(ep KILRL04Episode, gamma float64) ([]float64, error) {
	if len(ep.Rewards) == 0 {
		return nil, KILRL04ErrEpisodeEmpty
	}
	if gamma < 0.0 || gamma > 1.0 {
		return nil, KILRL04ErrInvalidGamma
	}
	if len(ep.Terminals) != len(ep.Rewards) {
		return nil, KILRL04ErrLengthMismatch
	}
	// check terminal existence
	if !KILRL04containsTrue(ep.Terminals) {
		return nil, KILRL04ErrMissingTerminal
	}
	returns := make([]float64, len(ep.Rewards))
	// iterate backwards
	var nextReturn float64
	for i := len(ep.Rewards) - 1; i >= 0; i-- {
		if ep.Terminals[i] {
			// terminal: discounted return is just the reward
			nextReturn = ep.Rewards[i]
		} else {
			// non-terminal: use gamma
			nextReturn = ep.Rewards[i] + gamma*nextReturn
		}
		if math.IsInf(nextReturn, 0) || math.IsNaN(nextReturn) {
			return nil, KILRL04ErrNumericalOverflow
		}
		returns[i] = nextReturn
	}
	return returns, nil
}

// Advantages returns the advantage of each step, defined as return - baseline.
// The baseline slice must be the same length as Rewards.  It may contain values
// computed from a linear baseline or be all zeros for identity.
func KILRL04Advantages(ep KILRL04Episode, returns []float64, baseline []float64) ([]float64, error) {
	if len(returns) != len(ep.Rewards) {
		return nil, KILRL04ErrLengthMismatch
	}
	if len(baseline) != len(ep.Rewards) {
		return nil, KILRL04ErrLengthMismatch
	}
	adv := make([]float64, len(ep.Rewards))
	for i := range ep.Rewards {
		val := returns[i] - baseline[i]
		if math.IsInf(val, 0) || math.IsNaN(val) {
			return nil, KILRL04ErrNumericalOverflow
		}
		adv[i] = val
	}
	return adv, nil
}

// containsTrue returns true if any element of slice is true.
func KILRL04containsTrue(b []bool) bool {
	for _, v := range b {
		if v {
			return true
		}
	}
	return false
}

// Error definitions
var (
	KILRL04ErrEpisodeEmpty      = errors.New("episode has no rewards")
	KILRL04ErrInvalidGamma      = errors.New("gamma must be in [0,1]")
	KILRL04ErrLengthMismatch    = errors.New("lengths of rewards/terminals/baseline mismatch")
	KILRL04ErrMissingTerminal   = errors.New("episode lacks terminal flag")
	KILRL04ErrNumericalOverflow = errors.New("numerical overflow or NaN encountered")
)
