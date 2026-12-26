package strategy

// C277 is a thin wrapper around EvidenceRegistry that exercises the
// lifecycle of strategy evidence. It is intentionally minimal – the goal is
// to expose a user‑friendly abstraction for registering strategies, adding
// evidence, and promoting states.

type C277 struct {
	reg *EvidenceRegistry
}

func NewC277() *C277 {
	return &C277{reg: NewEvidenceRegistry()}
}

// Register registers a new strategy id/version pair.
func (c *C277) Register(id string, version int) error {
	return c.reg.Register(id, version)
}

// AddEvidence adds a single evidence record to a registered strategy.
func (c *C277) AddEvidence(id string, version int, record EvidenceRecord) error {
	return c.reg.AddEvidence(id, version, record)
}

// Promote promotes a strategy to the requested state.
func (c *C277) Promote(id string, version int, state PromotionState, ownerApproved bool) error {
	return c.reg.Promote(id, version, state, ownerApproved)
}

// Get retrieves the evidence record for a strategy.
func (c *C277) Get(id string, version int) (StrategyEvidence, bool) {
	return c.reg.Get(id, version)
}

// CombineEvidence is a placeholder example that simply counts the number of
// evidence records of each kind. The returned map can be used for unit tests
// to verify that evidence was collected correctly.
func (c *C277) CombineEvidence(id string, version int) map[EvidenceKind]int {
	ev, ok := c.Get(id, version)
	if !ok {
		return nil
	}
	counts := map[EvidenceKind]int{}
	for _, r := range ev.Records {
		counts[r.Kind]++
	}
	return counts
}
