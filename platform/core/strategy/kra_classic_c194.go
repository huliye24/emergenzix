package strategy

import "fmt"

// KraClassicC194 implements a simple trading assumption detector.
// It records an entry price together with an expected price direction
// ("UP" or "DOWN"). On each subsequent price report the strategy
// evaluates whether the expectation is violated.  If the assumption
// fails, the strategy flags an exit.
//
// The struct is intentionally minimal – it is used only in unit tests
// where deterministic, offline behaviour is required.
//
// Example usage:
//
//  var k KraClassicC194
//  k.Enter(100.0, 1, "UP")
//  exit, _ := k.EvaluateSignal(95.0, 2) // exit == true
//
// The last exit timestamp is exposed for test inspection.
//
// The design mirrors other simple KRA implementation files in this
// repository.

type KraClassicC194 struct {
	assumption assumption
	entryPrice float64
	entryTS    int64
	exited     bool
	exitTS     int64
}

type assumption string

const (
	AssumeUp   assumption = "UP"
	AssumeDown assumption = "DOWN"
)

// NewKraClassicC194 returns an empty strategy instance.
func NewKraClassicC194() *KraClassicC194 {
	return &KraClassicC194{}
}

// Enter records the initial assumption for the strategy.  It must be
// called once; subsequent calls are considered errors.
func (k *KraClassicC194) Enter(price float64, ts int64, a string) error {
	ast := assumption(a)
	if ast != AssumeUp && ast != AssumeDown {
		return fmt.Errorf("unsupported assumption %q", a)
	}
	if k.entryTS != 0 {
		return fmt.Errorf("strategy already entered at ts %d", k.entryTS)
	}
	k.assumption = ast
	k.entryPrice = price
	k.entryTS = ts
	return nil
}

// EvaluateSignal checks whether the given price violates the recorded
// assumption.  If the assumption fails, the strategy records an exit
// timestamp and returns true.
func (k *KraClassicC194) EvaluateSignal(price float64, ts int64) (bool, error) {
	if k.entryTS == 0 {
		// No active entry, nothing to evaluate.
		return false, nil
	}
	if k.exited {
		// Already exited, ignore further signals.
		return false, nil
	}
	switch k.assumption {
	case AssumeUp:
		if price < k.entryPrice {
			k.exited = true
			k.exitTS = ts
			return true, nil
		}
	case AssumeDown:
		if price > k.entryPrice {
			k.exited = true
			k.exitTS = ts
			return true, nil
		}
	}
	return false, nil
}

// Exited reports whether the strategy has exited.
func (k *KraClassicC194) Exited() bool { return k.exited }

// ExitTimestamp returns the timestamp of the exit, if any.
func (k *KraClassicC194) ExitTimestamp() int64 { return k.exitTS }

// EntryTimestamp returns the recorded entry time.
func (k *KraClassicC194) EntryTimestamp() int64 { return k.entryTS }

// CurrentAssumption exposes the active assumption after Enter.
func (k *KraClassicC194) CurrentAssumption() assumption { return k.assumption }
