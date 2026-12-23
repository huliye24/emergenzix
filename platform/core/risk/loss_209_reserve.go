package risk

import (
	"errors"
	"fmt"

	"github.com/huliye24/emergenzix/platform/core/domain"
)

// Loss209C3 is the identifier prefix used for this new reserve logic.
// The prefix is not used directly in computation but serves as a naming
// convention for exported types.
const Loss209C3 = "Loss209C3"

// Reserver tracks risk reservations per account and intent.
// A reservation is based on an order intent and is identified by a
// combination of account id and a unique intent reference.  The
// reservation holds the tranche details and the associated risk.
// The Reserver does not enforce account level limits – it simply
// ensures that a single intent cannot be reserved twice and provides
// helpers to compute the cumulative reserved risk.

type Reserver struct {
	keyRatios map[string]domain.Tranche
}

// NewReserver creates a fresh Reserver.
func NewReserver() *Reserver {
	return &Reserver{keyRatios: make(map[string]domain.Tranche)}
}

// reserveKey builds a unique key from account and intent.
func reserveKey(acct string, intent string) string {
	return fmt.Sprintf("%s|%s", acct, intent)
}

// Add registers a reservation.  If the key already exists, it returns
// an error indicating a duplicate reserve.
func (r *Reserver) Add(acct string, intent string, tr domain.Tranche) error {
	key := reserveKey(acct, intent)
	if _, ok := r.keyRatios[key]; ok {
		return errors.New("duplicate reservation key")
	}
	r.keyRatios[key] = tr
	return nil
}

// Reduce updates an existing reservation by reducing its quantity and
// risk.  If the reservation does not exist, an error is returned.
func (r *Reserver) Reduce(acct string, intent string, qtyDelta float64, riskDelta float64) error {
	key := reserveKey(acct, intent)
	t, ok := r.keyRatios[key]
	if !ok {
		return errors.New("missing reservation to reduce")
	}
	t.Qty -= qtyDelta
	t.RiskUSDT -= riskDelta
	if t.Qty <= 0 {
		delete(r.keyRatios, key)
		return nil
	}
	r.keyRatios[key] = t
	return nil
}

// TotalRisk returns the sum of RiskUSDT across all reservations.
func (r *Reserver) TotalRisk() float64 {
	var total float64
	for _, t := range r.keyRatios {
		total += t.RiskUSDT
	}
	return total
}

// Release removes a reservation.  It is idempotent – removing a
// non‑existent key has no effect.
func (r *Reserver) Release(acct string, intent string) {
	delete(r.keyRatios, reserveKey(acct, intent))
}
