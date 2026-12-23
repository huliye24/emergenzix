package ktb

import "fmt"

// KILInvariant represents a key invariant for the KIL validator.
// Each invariant records a business rule, a target component, a test fixture placeholder,
// an error type that would be produced when the rule is violated, and a human‑readable
// rejection reason.
//
// The catalog is intentionally lightweight – it contains only metadata used by
// tests and documentation.
//
// The invariant catalog must satisfy the following constraints:
//   * ID must be unique and non‑empty.
//   * Target must be non‑empty.
//   * Fixture must not be nil.
//   * Error must be non‑empty.
//   * RejectReason must be non‑empty.
//
// These constraints are enforced by ValidateCatalog.

type KILInvariant struct {
	ID           string
	Target       string
	Fixture      interface{}
	Error        string
	RejectReason string
}

// invariants holds the static catalog used by the tests.
var invariants = []KILInvariant{
	{
		ID:           "MN001",
		Target:       "MarketDataFeed",
		Fixture:      struct{}{}, // placeholder – real fixture would be a concrete struct
		Error:        "ErrMissingTimestamp",
		RejectReason: "Missing timestamp in market data",
	},
	{
		ID:           "MN002",
		Target:       "OrderMatcher",
		Fixture:      struct{}{},
		Error:        "ErrInvalidOrder",
		RejectReason: "Order rejected due to invalid quantity",
	},
}

// InvariantCatalog returns a copy of the static catalog.
func InvariantCatalog() []KILInvariant {
	// return a copy to avoid accidental mutation by callers
	c := make([]KILInvariant, len(invariants))
	copy(c, invariants)
	return c
}

// ValidateCatalog returns an error if any invariant violates the catalog
// constraints outlined in the package comment.
func ValidateCatalog(c []KILInvariant) error {
	seen := map[string]struct{}{}
	for _, inv := range c {
		if inv.ID == "" {
			return fmt.Errorf("missing ID in catalog entry")
		}
		if _, ok := seen[inv.ID]; ok {
			return fmt.Errorf("duplicate ID %s", inv.ID)
		}
		seen[inv.ID] = struct{}{}

		if inv.Target == "" {
			return fmt.Errorf("missing target for invariant %s", inv.ID)
		}
		if inv.Fixture == nil {
			return fmt.Errorf("nil fixture for invariant %s", inv.ID)
		}
		if inv.Error == "" {
			return fmt.Errorf("missing error for invariant %s", inv.ID)
		}
		if inv.RejectReason == "" {
			return fmt.Errorf("missing reject reason for invariant %s", inv.ID)
		}
	}
	return nil
}
