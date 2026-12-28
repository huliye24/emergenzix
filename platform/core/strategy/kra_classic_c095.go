package strategy

// ClassicC095 provides a simple regulator that stops further order attempts once a
// configurable number of consecutive failures occur. The regulator is intended for
// offline simulations of “continuous try‑order failure” scenarios. It keeps a
// counter of consecutive failures and becomes inactive when the threshold is
// reached. A Reset call restores the regulator to its initial state. When the
// threshold is set to a non‑positive value the regulator never deactivates.
//
// The logic is deliberately straightforward so that deterministic unit tests
// can exercise it without external dependencies.

// ClassicC095 holds the configuration and state for the regulator.
// The fields are kept unexported to encapsulate behavior.
//
// Fields:
//   maxConsecutive – the maximum count of consecutive failures before deactivation.
//   consecutive    – the current consecutive failure count.
//   active          – whether future order attempts are allowed.

type KRAC095ClassicC095 struct {
	maxConsecutive int
	consecutive    int
	active         bool
}

// NewClassicC095 creates a new regulator that will be inactive after
// `maxConsecutive` consecutive failures. A non‑positive `maxConsecutive`
// disables deactivation forever.
func KRAC095NewClassicC095(maxConsecutive int) *KRAC095ClassicC095 {
	if maxConsecutive <= 0 {
		// Use the maximum int value so that the threshold is never reached.
		maxConsecutive = int(^uint(0) >> 1)
	}
	return &KRAC095ClassicC095{maxConsecutive: maxConsecutive, active: true}
}

// RecordResult should be called after each simulated order attempt. If
// `success` is true the failure counter is reset; otherwise the counter is
// incremented. When the counter reaches the configured maximum the regulator
// becomes inactive for the remainder of the run.
func (c *KRAC095ClassicC095) RecordResult(success bool) {
	if !c.active {
		return
	}
	if success {
		c.consecutive = 0
		return
	}
	c.consecutive++
	if c.consecutive >= c.maxConsecutive {
		c.active = false
	}
}

// Active reports whether the regulator allows further order attempts. Once
// the threshold is reached this returns false until Reset is called.
func (c *KRAC095ClassicC095) Active() bool {
	return c.active
}

// Reset restores the regulator to its initial active state and clears the
// failure counter, permitting new attempts again. The threshold is preserved.
func (c *KRAC095ClassicC095) Reset() {
	c.consecutive = 0
	c.active = true
}
