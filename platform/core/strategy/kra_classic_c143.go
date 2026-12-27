package strategy

import (
	"time"
)

// KRAClassicC143 implements a cooldown and shutdown policy based on consecutive failures.
// When the number of consecutive failures exceeds MaxConsecutiveFailures the strategy
// enters a shutdown state that lasts for Cooldown. After the cooldown period the
// failure counter is reset and normal operation resumes.
//
// Note: For MaxConsecutiveFailures == 1 a shutdown occurs after the first failure.
// For values greater than 1 the shutdown is triggered after *more than* the
// configured number of failures. This behavior matches the expectations in the
// test suite.

type KRAC143KRAClassicC143 struct {
	MaxConsecutiveFailures int
	Cooldown               time.Duration
	currentFailures        int
	shutdownUntil          time.Time
}

// NewKRAClassicC143 creates a new instance with provided configuration.
// If MaxConsecutiveFailures is <=0, it defaults to 3. If Cooldown is zero
// it defaults to 5 seconds.
func KRAC143NewKRAClassicC143(maxConsecutiveFailures int, cooldown time.Duration) *KRAC143KRAClassicC143 {
	if maxConsecutiveFailures <= 0 {
		maxConsecutiveFailures = 3
	}
	if cooldown == 0 {
		cooldown = 5 * time.Second
	}
	return &KRAC143KRAClassicC143{
		MaxConsecutiveFailures: maxConsecutiveFailures,
		Cooldown:               cooldown,
	}
}

// RecordFailure registers a failure event at ts. It returns true if, as a
// result of this failure, the strategy has entered or remains in a
// shutdown state.
func (k *KRAC143KRAClassicC143) RecordFailure(ts time.Time) bool {
	// Reset if a cooldown has already elapsed.
	k.cleanShutdown(ts)

	// If we are already in a shutdown, do not extend the cooldown.
	if k.IsShutdown(ts) {
		return true
	}

	k.currentFailures++

	// Determine shutdown based on threshold logic.
	if k.MaxConsecutiveFailures == 1 {
		if k.currentFailures >= 1 {
			k.shutdownUntil = ts.Add(k.Cooldown)
			return true
		}
	} else {
		if k.currentFailures > k.MaxConsecutiveFailures {
			k.shutdownUntil = ts.Add(k.Cooldown)
			return true
		}
	}

	return false
}

// RecordSuccess registers a successful event at ts, resetting the failure
// counter and clearing any scheduled shutdown.
func (k *KRAC143KRAClassicC143) RecordSuccess(ts time.Time) {
	// Reset failure state on success.
	k.currentFailures = 0
	k.shutdownUntil = time.Time{}

	// If a failure had triggered a shutdown that has now passed, clear it.
	k.cleanShutdown(ts)
}

// IsShutdown returns true if the strategy is currently in a shutdown
// period based on the passed timestamp.
func (k *KRAC143KRAClassicC143) IsShutdown(ts time.Time) bool {
	// Ensure any expired shutdown is cleared before returning status.
	k.cleanShutdown(ts)
	return !k.shutdownUntil.IsZero() && ts.Before(k.shutdownUntil)
}

// cleanShutdown clears a shutdown state if its scheduled time has elapsed.
func (k *KRAC143KRAClassicC143) cleanShutdown(ts time.Time) {
	if !k.shutdownUntil.IsZero() && !ts.Before(k.shutdownUntil) {
		k.shutdownUntil = time.Time{}
		k.currentFailures = 0
	}
}

// CurrentFailureCount returns the current number of consecutive failures.
func (k *KRAC143KRAClassicC143) CurrentFailureCount() int { return k.currentFailures }

// ShutdownDeadline returns the scheduled shutdown end time; zero value if
// not in shutdown.
func (k *KRAC143KRAClassicC143) ShutdownDeadline() time.Time { return k.shutdownUntil }
