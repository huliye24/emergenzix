package strategy

import (
	"errors"
	"github.com/huliye24/emergenzix/platform/core/domain"
)

// sign returns the sign of a float64 value: 1 for positive,
// -1 for negative, and 0 for zero.
func KRAC064sign(v float64) int {
	if v > 0 {
		return 1
	}
	if v < 0 {
		return -1
	}
	return 0
}

// PersistenceRate calculates the fraction of consecutive elements in
// rates that maintain the same sign. Zeros are ignored in the comparison
// because they do not convey direction. An error is returned if the
// input contains fewer than two elements.
func KRAC064PersistenceRate(rates []float64) (float64, error) {
	if len(rates) < 2 {
		return 0, errors.New("insufficient data: need at least two rates")
	}
	var same, total int
	var lastSign int
	initialized := false
	for _, v := range rates {
		s := KRAC064sign(v)
		if s == 0 {
			// zero does not affect sign tracking
			continue
		}
		if !initialized {
			lastSign = s
			initialized = true
			continue
		}
		total++
		if s == lastSign {
			same++
		}
		lastSign = s
	}
	if total == 0 {
		return 0, nil
	}
	return float64(same) / float64(total), nil
}

// IsHighPersistence determines whether the persistence rate of rates
// meets or exceeds threshold. Thresholds less than or equal to 0 are
// treated as always high, and thresholds greater than or equal to 1
// are treated as always low.
func KRAC064IsHighPersistence(rates []float64, threshold float64) bool {
	if threshold <= 0 {
		return true
	}
	if threshold >= 1 {
		return false
	}
	p, err := KRAC064PersistenceRate(rates)
	if err != nil {
		return false
	}
	return p >= threshold
}

// SuggestPosition returns a Tranche with the side chosen based on the
// persistence of the supplied rates. The default threshold for a
// “high” persistence is 0.5.
func KRAC064SuggestPosition(rates []float64) domain.Tranche {
	side := domain.Short
	if KRAC064IsHighPersistence(rates, 0.5) {
		side = domain.Long
	}
	return domain.Tranche{Side: side}
}

// SuggestDecision produces a Decision with kind DecisionEnter and sets
// the side according to the persistence of the supplied rates. The
// side is Long when persistence is high, Flat otherwise.
func KRAC064SuggestDecision(rates []float64) domain.Decision {
	side := domain.Flat
	if KRAC064IsHighPersistence(rates, 0.5) {
		side = domain.Long
	}
	return domain.Decision{Kind: domain.DecisionEnter, Side: side}
}

// default values for returning empty instrument and other fields
// left zero-valued.
