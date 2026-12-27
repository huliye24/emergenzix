package strategy

// ClassicC127 simulates transient break and recovery events over sequential price data.
// The processor detects a break when the price drops more than dropPct relative to the
// previous price while in idle state. Upon a break it records the break price. A
// recovery is detected when the price rises above the break price by more than
// recoverPct. Subsequent price drops while already broken are ignored – they
// represent a continuing decline rather than a new break signal.
//
// This stateless implementation is suitable for unit testing and for use
// in offline simulations.
type KRAC127ClassicC127Event int

const (
	KRAC127EventNone KRAC127ClassicC127Event = iota
	KRAC127EventBreak
	KRAC127EventRecover
)

type KRAC127classicState int

const (
	KRAC127stateIdle KRAC127classicState = iota
	KRAC127stateBroken
)

// ClassicC127 encapsulates break/recovery detection logic.
// dropPct and recoverPct are expressed as ratios, e.g., 0.05 for 5%.
// All methods are safe for single‑threaded use.
type KRAC127ClassicC127 struct {
	// configuration
	dropPct    float64
	recoverPct float64

	// internal state
	state          KRAC127classicState
	breakPrice     float64
	lastPrice      float64
	hadIgnoredDrop bool
}

// NewClassicC127 constructs a processor with the supplied thresholds.
func KRAC127NewClassicC127(dropPct, recoverPct float64) *KRAC127ClassicC127 {
	return &KRAC127ClassicC127{
		dropPct:    dropPct,
		recoverPct: recoverPct,
		state:      KRAC127stateIdle,
	}
}

// ProcessBar feeds a new price point into the processor and returns a
// ClassicC127Event indicating whether a break, a recovery or no event was
// detected. The method updates internal state accordingly.
func (c *KRAC127ClassicC127) ProcessBar(price float64) KRAC127ClassicC127Event {
	if c.state == KRAC127stateIdle {
		if c.lastPrice != 0 && price < c.lastPrice*(1-c.dropPct) {
			c.state = KRAC127stateBroken
			c.breakPrice = price
			c.lastPrice = price
			c.hadIgnoredDrop = false
			return KRAC127EventBreak
		}
	} else if c.state == KRAC127stateBroken {
		// recovery check
		if price > c.breakPrice*(1+c.recoverPct) {
			c.state = KRAC127stateIdle
			c.lastPrice = price
			c.hadIgnoredDrop = false
			return KRAC127EventRecover
		}
		// new break detection
		if price < c.lastPrice*(1-c.dropPct) {
			if c.lastPrice > c.breakPrice && !c.hadIgnoredDrop {
				// new break
				c.breakPrice = price
				c.lastPrice = price
				c.hadIgnoredDrop = false
				return KRAC127EventBreak
			}
			if c.lastPrice <= c.breakPrice {
				// drop during broken state but not new break
				c.hadIgnoredDrop = true
				c.lastPrice = price
				return KRAC127EventNone
			}
		}
	}
	c.lastPrice = price
	return KRAC127EventNone
}
