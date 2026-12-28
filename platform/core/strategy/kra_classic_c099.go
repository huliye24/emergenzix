package strategy

import "math"

// PriceEvent represents a simplified market snapshot used by the
// KraClassicC099 strategy for offline diagnostic testing.
//
// It intentionally contains only the fields required for the worst‑case
// roll‑over scenarios described in the README and test spec.
//
// Fields:
//   Price      – the most recent price point.
//   Funding    – e.g. funding rate; abnormal values trigger a close.
//   DepthEmpty – true if the order book depth is empty.
//
// The struct is immutable – callers should not modify its fields after
// creation because the strategy logic relies on stable input.
//
// Example:
//   e := PriceEvent{Price: 100.0, Funding: 0.02, DepthEmpty: false}
//
// The struct is exported for use in tests and potential external tooling.

type KRAC099PriceEvent struct {
	Price      float64
	Funding    float64
	DepthEmpty bool
}

// KraClassicC099 records no internal state; however the type mirrors the
// convention used by other strategy implementations.
//
// The only exported method is Evaluate, which inspects a slice of
// PriceEvent and returns a slice of decisions for each event.
//
// Decision options are:
//   "HOLD" – keep the position.
//   "CLOSE" – roll or exit the position based on worst‑case triggers.
//
// The algorithm is deterministic and uses only the standard library.
//
// It implements the following simplified worst‑case rules:
//   • Consecutive price jumps of the same direction (≥3) cause a close.
//   • A price swing from the previous direction causes a close.
//   • An abnormal funding rate (|Funding| > 1.0) triggers a close.
//   • An empty depth triggers a close.
//   • Otherwise the strategy holds.
//
// These rules provide a deterministic offline test surface and can be
// exercised by unit tests that enumerate edge‑case sequences.

type KRAC099KraClassicC099 struct{}

// NewKraClassicC099 returns a new strategy instance.
func KRAC099NewKraClassicC099() *KRAC099KraClassicC099 {
	return &KRAC099KraClassicC099{}
}

// Evaluate processes each event in order and returns the decision string
// for that event.
func (k *KRAC099KraClassicC099) Evaluate(events []KRAC099PriceEvent) []string {
	decisions := make([]string, len(events))
	var lastPrice float64
	var trend int  // 1 for up, -1 for down, 0 for no trend yet
	var consec int // consecutive changes in the same direction
	var prevChange int
	var prevMagnitude float64

	for i, e := range events {
		// Default hold
		decide := "HOLD"

		// immediate hard rules based on market conditions
		if e.DepthEmpty || math.Abs(e.Funding) > 1.0 {
			decide = "CLOSE"
		}

		if i == 0 {
			decisions[i] = decide
			lastPrice = e.Price
			prevChange = 0
			continue
		}

		// compute directional change
		change := 0
		if e.Price > lastPrice {
			change = 1
		} else if e.Price < lastPrice {
			change = -1
		}

		magnitude := math.Abs(e.Price - lastPrice)
		// update consecutive counter and trend only if not closing due to hard rule
		if decide == "HOLD" {
			if change != 0 {
				if change == trend {
					consec++
				} else {
					consec = 1
					trend = change
				}
			} else {
				// no price movement – reset trend and consec
				trend = 0
				consec = 0
			}

			// check consecutive rise rule
			if consec >= 3 {
				decide = "CLOSE"
			}

			// check swing rule: prior change exists and direction flips
			if prevChange != 0 && change != 0 && change == -prevChange && magnitude >= prevMagnitude {
				decide = "CLOSE"
			}
		}

		decisions[i] = decide
		// update state for next iteration
		prevChange = change
		prevMagnitude = magnitude
		lastPrice = e.Price
	}

	return decisions
}
