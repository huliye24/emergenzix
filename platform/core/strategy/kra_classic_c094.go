// KRA Classic C094 Simulation
//
// This file implements an offline deterministic simulation engine for
// multi‑layer partial fill and cancellation scenarios.
// It is used by unit tests in `kra_classic_c094_test.go`.

package strategy

import (
	"errors"
)

// OrderStatus represents the final state of an order after execution logic.
// It mirrors the status column that would be stored in a persistent ledger.
// The set of values is intentionally small and expressive.

type KRAC094OrderStatus string

const (
	KRAC094StatusFilled    KRAC094OrderStatus = "filled"
	KRAC094StatusPartial   KRAC094OrderStatus = "partial"
	KRAC094StatusRejected  KRAC094OrderStatus = "rejected"
	KRAC094StatusCancelled KRAC094OrderStatus = "cancelled"
)

// Order describes the relevant attributes of an order used by the simulation.
// Only the fields required by the task are exposed.
//
// * ID – user provided unique identifier.
// * Side – "buy" or "sell"; validation occurs when the order is placed.
// * Quantity – the total quantity requested at the front‑end.
// * Price – the incremental price the user is willing to pay/receive.
// * Remaining – how many units are yet to be matched.
// * Status – the latest result from Execute or Cancel.
//
// The struct does not expose any other bookkeeping to remain lightweight.

type KRAC094Order struct {
	ID        string
	Side      string
	Quantity  int
	Price     float64
	Remaining int
	Status    KRAC094OrderStatus
}

// Fill represents a single matching event. For a simulation one order may
// produce multiple fills across successive Execute calls.

type KRAC094Fill struct {
	OrderID  string
	Quantity int
	Price    float64
}

// Simulation is a deterministic, ad‑hoc order‑matching engine used for unit
// testing.  It does not connect to any external service and operates solely
// on in‑memory state.

type KRAC094Simulation struct {
	orders    map[string]*KRAC094Order
	fills     []KRAC094Fill
	cancelled map[string]struct{}
}

// NewSimulation creates an empty simulation context.
func KRAC094NewSimulation() *KRAC094Simulation {
	return &KRAC094Simulation{
		orders:    make(map[string]*KRAC094Order),
		cancelled: make(map[string]struct{}),
	}
}

// PlaceOrder registers a new order.  The function rejects duplicate IDs and
// strips all sanity checks that would typically be handled elsewhere.
func (s *KRAC094Simulation) PlaceOrder(id, side string, qty int, price float64) error {
	if _, exists := s.orders[id]; exists {
		return errors.New("order id already exists")
	}
	if qty <= 0 {
		return errors.New("quantity must be greater than zero")
	}
	if side != "buy" && side != "sell" {
		return errors.New("side must be 'buy' or 'sell'")
	}
	s.orders[id] = &KRAC094Order{
		ID:        id,
		Side:      side,
		Quantity:  qty,
		Price:     price,
		Remaining: qty,
		Status:    "",
	}
	return nil
}

// Execute attempts to match the requested order against a single market
// volume snapshot.  Only a stub  market model is used – the caller supplies
// the number of units the market can fulfil.  When marketVolume is zero or
// negative the order is rejected – no partial or full matches occur.
//
// The function respects idempotency: once an order is fully filled or
// cancelled execution is a no‑op that returns an error.
func (s *KRAC094Simulation) Execute(orderID string, marketVolume int) ([]KRAC094Fill, error) {
	order, exists := s.orders[orderID]
	if !exists {
		return nil, errors.New("order does not exist")
	}
	if order.Status == KRAC094StatusCancelled || order.Status == KRAC094StatusFilled {
		return nil, errors.New("order already completed or cancelled")
	}
	if marketVolume <= 0 {
		order.Status = KRAC094StatusRejected
		return nil, nil
	}
	matched := KRAC094min(order.Remaining, marketVolume)
	if matched <= 0 {
		order.Status = KRAC094StatusRejected
		return nil, nil
	}
	fill := KRAC094Fill{
		OrderID:  orderID,
		Quantity: matched,
		Price:    order.Price,
	}
	s.fills = append(s.fills, fill)
	order.Remaining -= matched
	if order.Remaining == 0 {
		order.Status = KRAC094StatusFilled
	} else {
		order.Status = KRAC094StatusPartial
	}
	return []KRAC094Fill{fill}, nil
}

// Cancel marks the remaining quantity of an order as cancelled.  Idempotent in
// the sense that twice calling Cancel has no additional effect.
func (s *KRAC094Simulation) Cancel(orderID string) error {
	order, exists := s.orders[orderID]
	if !exists {
		return errors.New("order does not exist")
	}
	if order.Status == KRAC094StatusCancelled || order.Status == KRAC094StatusFilled {
		return errors.New("order already completed or cancelled")
	}
	// Preserve remaining quantity to keep matched volume in position calculations.
	// order.Remaining remains unchanged.
	order.Status = KRAC094StatusCancelled
	s.cancelled[orderID] = struct{}{}
	return nil
}

// Position aggregates matched volume by side, returning a net value where
// purchases are positive and sales are negative.  The function is helper for
// tests and can be reused by higher‑level logic.
func (s *KRAC094Simulation) Position() int {
	pos := 0
	for _, order := range s.orders {
		matched := order.Quantity - order.Remaining
		if matched <= 0 {
			continue
		}
		if order.Side == "buy" {
			pos += matched
		} else if order.Side == "sell" {
			pos -= matched
		}
	}
	return pos
}

func KRAC094min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
