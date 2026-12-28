package strategy

// ProtectivePrice implements a simple protective price rule for strategy C089.
// The rule tracks a price level that can be updated when not frozen.
// A frozen state prevents any updates, mimicking a risk‑limit lock.
// This abstraction is intentionally minimal for offline testing.

type KRAC089ProtectivePrice struct {
	frozen bool
	level  float64
}

// Update sets a new price level if the rule is not frozen.
func (p *KRAC089ProtectivePrice) Update(level float64) {
	if p.frozen {
		return
	}
	p.level = level
}

// Get returns the current price level.
func (p *KRAC089ProtectivePrice) Get() float64 { return p.level }

// Freeze sets the rule to a frozen state, blocking future updates.
func (p *KRAC089ProtectivePrice) Freeze() { p.frozen = true }

// Unfreeze clears the frozen state, allowing updates again.
func (p *KRAC089ProtectivePrice) Unfreeze() { p.frozen = false }
