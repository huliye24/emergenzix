package strategy

import (
	"errors"
	"time"
)

// PriceAnomalyDetector provides a lightweight mechanism to detect
// abnormal price movements relative to a reference price. The detector
// flags a spike when the current price deviates from the base price
// by more than the configured factor in either direction.
// It also provides a helper to test for delayed price feeds.

// PriceAnomalyDetector holds the spike factor used for comparisons.
type KRAC069PriceAnomalyDetector struct {
	// Factor represents the multiplicative threshold beyond which a
	// price is considered abnormal. For example, a factor of 1.3 will
	// flag a price that is 30%% higher or lower than the reference.
	Factor float64
}

// NewPriceAnomalyDetector creates a detector with the supplied factor.
// The factor must be strictly greater than zero; it is not interpreted
// as a percentage but a raw multiplier.
func KRAC069NewPriceAnomalyDetector(factor float64) (*KRAC069PriceAnomalyDetector, error) {
	if factor <= 0 {
		return nil, errors.New("factor must be > 0")
	}
	return &KRAC069PriceAnomalyDetector{Factor: factor}, nil
}

// IsSpike reports whether curr is a spike relative to base according
// to the detector's configured multiplier. A spike is defined when
// curr > base*Factor or curr < base/Factor.
func (p *KRAC069PriceAnomalyDetector) IsSpike(base, curr float64) bool {
	if p.Factor <= 0 {
		return false
	}
	upper := base * p.Factor
	lower := base / p.Factor
	return curr > upper || curr < lower
}

// IsDelayed reports whether the observed interval between old and
// new time exceeds the supplied maxDelay.
func KRAC069IsDelayed(old, new time.Time, maxDelay time.Duration) bool {
	if new.IsZero() || old.IsZero() {
		return false
	}
	return new.Sub(old) > maxDelay
}

// Mark anomalies directly on trade data.  This helper is convenient
// for integration with strategy steps that need a single call to
// determine if both a price spike and a delay have occurred.
func (p *KRAC069PriceAnomalyDetector) Mark(base, curr float64, old, new time.Time, maxDelay time.Duration) (spike bool, delayed bool) {
	spike = p.IsSpike(base, curr)
	delayed = KRAC069IsDelayed(old, new, maxDelay)
	return
}
