package strategy

// KRAClassicC298 implements a simple correlation check between accounts
// as part of a multi‑account stress experiment (KRA C298).
// The goal is to detect when two accounts share the *same* identity or are
// otherwise "highly correlated".
//
// In this minimal implementation correlation is defined as 1.0 when the
// accounts share the same ID and 0.0 otherwise.  This suffices for unit
// tests that exercise the new logic while keeping the behaviour naïve.
// The design mimics patterns used in the existing strategy code (e.g.
// Brain181C1, etc.).

type KRAClassicC298 struct{}

// Account represents a simple account with a unique identifier.  The
// struct follows the conventions in other test files and can be extended
// in the future.
type Account struct {
	ID string
}

// Correlation returns 1.0 if the two accounts are identical (same ID) and
// 0.0 otherwise.  The number is intentionally limited to the 0.0/1.0
// range to keep the calculation simple.
func (k *KRAClassicC298) Correlation(a, b Account) float64 {
	if a.ID == b.ID {
		return 1.0
	}
	return 0.0
}

// Evaluate checks all pairs of accounts in the slice.  If any pair has a
// correlation greater than or equal to `threshold`, the function returns
// true indicating a potential near‑duplicate or highly correlated set.
func (k *KRAClassicC298) Evaluate(accounts []Account, threshold float64) bool {
	for i := 0; i < len(accounts); i++ {
		for j := i + 1; j < len(accounts); j++ {
			if k.Correlation(accounts[i], accounts[j]) >= threshold {
				return true
			}
		}
	}
	return false
}
