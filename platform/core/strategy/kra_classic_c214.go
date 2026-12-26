package strategy

// Option represents a traded option with its paid or received premium.
// Positive Premium indicates premium received (e.g., writing a contract),
// negative indicates premium paid (e.g., buying a contract). All amounts are
// expressed in the same currency (USD for the repository's convention).
// The type is deliberately minimal to keep the test deterministic.
//
// It intentionally does not depend on other domain models to avoid
// circular imports.
type Option struct {
	Instrument string
	Premium    float64
}

// Portfolio aggregates a collection of options. The struct is immutable after
// construction; consumers should create a new value if they wish to change
// the composition.
type Portfolio struct {
	Options []Option
}

// NewPortfolio constructs a portfolio from a slice of options. It stores
// the slice directly; callers should not modify the original slice after
// passing it in.
func NewPortfolio(opts []Option) *Portfolio {
	return &Portfolio{Options: opts}
}

// TotalPremium returns the sum of the Premium field for all options in the
// portfolio. A zero‑sized portfolio yields zero.
func (p *Portfolio) TotalPremium() float64 {
	var sum float64
	for _, o := range p.Options {
		sum += o.Premium
	}
	return sum
}
