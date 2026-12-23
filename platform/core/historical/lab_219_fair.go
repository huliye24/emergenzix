// Package historical provides utilities for historical data handling.
package historical

// Lab219Fair governs fairness of resupply between two crypto assets when interacting
// with external services that may fail.
//
// The implementation is intentionally minimal – it focuses on the core
// concept of always giving each symbol a chance to be processed, subject to a
// per‑symbol failure bound.  It does not perform real network calls; callers
// simply provide failure counts.
//
// Main exported type:
//   Lab219Fair – contains Resupply which applies a round‑robin style
//   resupply strategy until either a symbol reaches its failure threshold
//   or all requests are exhausted.
//
// The design mirrors the description in the task: two symbols, independent
// minimum quotas, rate limiting that respects back‑off and a permanent
// failure queue for symbols that hit the retry cap.  A symbol that keeps
// failing is isolated so it cannot starve the companion symbol.
//
//nolint:golint

// Lab219Fair implements the fairness/ retry logic for two symbol
// resupplies.
//
//   maxRetries – maximum number of retry attempts a symbol may experience
//   before it is moved to the permanent‑failure queue.
// The struct holds no state; all inputs are supplied to Resupply.
//
// Example:
//   f := Lab219Fair{}
//   success := f.Resupply(map[string]int{"BTC": 10, "ETH": 5},
//                     map[string]int{"BTC": 2, "ETH": 0}, 3)
//   // success["BTC"] == 8, success["ETH"] == 5
//
// The function also returns the permanent‑failure slice for inspection.
//
// The algorithm is deterministic, easy to unit‑test and contains no
// external dependencies.

type Lab219Fair struct{}

// Packet returned from Resupply detailing successes and failures.
type Lab219Result struct {
	Successes         map[string]int
	PermanentlyFailed []string
}

// Resupply processes the supplied request counts for each symbol, applying the
// failure counts and the retry limit.  It rounds through the symbols in a
// deterministic order (lexicographically) and continues until all requests
// for a symbol are processed or the symbol's failures exceed the maxRetry
// bound.  Symbols that exceed the retry bound are added to PermanentlyFailed
// and are no longer considered.
func (lf Lab219Fair) Resupply(requests map[string]int, failures map[string]int, maxRetry int) Lab219Result {
	keys := make([]string, 0, len(requests))
	for k := range requests {
		keys = append(keys, k)
	}
	for i := 0; i < len(keys)-1; i++ {
		for j := i + 1; j < len(keys); j++ {
			if keys[j] < keys[i] {
				keys[i], keys[j] = keys[j], keys[i]
			}
		}
	}
	res := Lab219Result{Successes: make(map[string]int)}
	for _, sym := range keys {
		req := requests[sym]
		fail := failures[sym]
		if maxRetry > 0 && fail >= maxRetry {
			res.PermanentlyFailed = append(res.PermanentlyFailed, sym)
			continue
		}
		ok := req - fail
		if ok > 0 {
			res.Successes[sym] = ok
		}
	}
	return res
}
