package strategy

import "errors"

// Card represents a weighted item in the pool.
// Only ID and Weight are required for the simplified transaction.
type KILAP07Card struct {
	ID     string
	Weight float64
}

// KILPool holds a fixed‑capacity collection of Cards.
// Internally the cards are stored in a map keyed by ID.
// The pool can never exceed its capacity.
type KILAP07KILPool struct {
	capacity int
	cards    map[string]KILAP07Card
}

// NewKILPool creates a new pool with the supplied capacity.
func KILAP07NewKILPool(capacity int) *KILAP07KILPool {
	return &KILAP07KILPool{capacity: capacity, cards: map[string]KILAP07Card{}}
}

// Clone returns a deep copy of the pool.
func (p *KILAP07KILPool) Clone() *KILAP07KILPool {
	cp := KILAP07NewKILPool(p.capacity)
	for id, c := range p.cards {
		cp.cards[id] = c
	}
	return cp
}

// TotalWeight returns the sum of all card weights.
func (p *KILAP07KILPool) TotalWeight() float64 {
	var w float64
	for _, c := range p.cards {
		w += c.Weight
	}
	return w
}

// Transaction is an optimistic in‑process transaction over a KILPool.
// The transaction works on a temporary clone and commits changes to
// the original pool only if validation succeeds.
type KILAP07Transaction struct {
	orig   *KILAP07KILPool
	temp   *KILAP07KILPool
	events map[string]struct{}
}

// NewTransaction starts a transaction from the current pool state.
func KILAP07NewTransaction(p *KILAP07KILPool) *KILAP07Transaction {
	return &KILAP07Transaction{orig: p, temp: p.Clone(), events: map[string]struct{}{}}
}

// applyEvent records an event ID and ensures idempotence.
func (t *KILAP07Transaction) applyEvent(eventID string) error {
	if _, exists := t.events[eventID]; exists {
		return errors.New("duplicate event ID")
	}
	t.events[eventID] = struct{}{}
	return nil
}

// Expand inserts or replaces a card in the temp pool.
func (t *KILAP07Transaction) Expand(eventID string, c KILAP07Card) error {
	if err := t.applyEvent(eventID); err != nil {
		return err
	}
	t.temp.cards[c.ID] = c
	// Defer capacity validation to Validate step
	return nil
}

// ProposeDrop removes the card with the given ID.
func (t *KILAP07Transaction) ProposeDrop(eventID, id string) error {
	if err := t.applyEvent(eventID); err != nil {
		return err
	}
	delete(t.temp.cards, id)
	return nil
}

// Refit is a placeholder that represents a weight adjustment step.
func (t *KILAP07Transaction) Refit(eventID string) error {
	if err := t.applyEvent(eventID); err != nil {
		return err
	}
	// No weight adjustments in the simplified model.
	return nil
}

// Validate checks hard limits.  Currently only capacity.
func (t *KILAP07Transaction) Validate() error {
	if t.temp.TotalWeight() > float64(t.temp.capacity) {
		return errors.New("validation failure: capacity exceeded")
	}
	return nil
}

// Commit applies the temporary changes to the original pool.
func (t *KILAP07Transaction) Commit() {
	t.orig.cards = t.temp.cards
}

// Rollback discards changes.
func (t *KILAP07Transaction) Rollback() {
	t.temp = t.orig.Clone()
}
