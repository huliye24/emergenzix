package strategy

// C254Strategy represents a simple breakout persistence strategy.
// It encapsulates a fixed threshold and a horizon over which a breakout
// must persist to be considered valid.
//
// The struct is intentionally lightweight; real calculation logic lives in
// the helper methods.

type C254Strategy struct {
	ID        string
	Name      string
	Threshold float64 // breakout threshold value
	Horizon   int     // number of consecutive periods required
}

// IsPersistentBreakout evaluates a slice of incremental values (e.g., bar
// closes).  If the last `Horizon` values are all strictly greater than
// `Threshold`, the method returns true; otherwise false.
func (s *C254Strategy) IsPersistentBreakout(history []float64) bool {
	if s.Horizon <= 0 || len(history) < s.Horizon {
		return false
	}
	for i := len(history) - s.Horizon; i < len(history); i++ {
		if !(history[i] > s.Threshold) {
			return false
		}
	}
	return true
}

// IsChildAllowed defines constraints for a child strategy relative to a
// parent within the C254 family.  A child is allowed only when its
// Threshold matches the parent, and its Horizon is equal or greater than the
// parent’s Horizon.
func IsChildAllowed(parent, child *C254Strategy) bool {
	if parent == nil || child == nil {
		return false
	}
	if child.Threshold != parent.Threshold {
		return false
	}
	if child.Horizon < parent.Horizon {
		return false
	}
	return true
}
