package strategy

import "sync"

// KILMT11Reservation represents an immutable worker rollout reservation request.
// The ID must be unique per reservation.

type KILMT11Reservation struct {
	ID          string
	Path        string
	Node        int
	Policy      string
	Pool        string
	Evaluator   string
	Deadline    int
	Bounded     int
	VirtualLoss int

	result  *KILMT11Result
	done    bool
	expired bool
}

// KILMT11Result represents the outcome of a reservation token.
// Only a single boolean visit flag is required for the current tests.

type KILMT11Result struct {
	Visited bool
}

// kilmt11ReservationError represents an error from reservation management.

type kilmt11ReservationError struct{ msg string }

func (e *kilmt11ReservationError) Error() string { return e.msg }

// Error variables
var KILMT11ErrDuplicateID = &kilmt11ReservationError{"duplicate reservation ID"}
var KILMT11ErrReservationNotFound = &kilmt11ReservationError{"reservation not found"}
var KILMT11ErrDuplicateResult = &kilmt11ReservationError{"duplicate result received"}
var KILMT11ErrExpiredReservation = &kilmt11ReservationError{"reservation deadline exceeded"}

// KILMT11Manager maintains a set of reservations and processes results.
// All operations are concurrency safe via the internal mutex.

type KILMT11Manager struct {
	mu           sync.Mutex
	reservations map[string]*KILMT11Reservation
	step         int
}

// NewKILMT11Manager constructs a new KILMT11Manager.
func NewKILMT11Manager() *KILMT11Manager {
	return &KILMT11Manager{reservations: make(map[string]*KILMT11Reservation)}
}

// Advance updates the manager's logical step. It should be called before processing results that depend on the step.
func (m *KILMT11Manager) Advance(step int) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if step < m.step {
		return
	}
	m.step = step
}

// Add registers a new reservation. It returns an error if the ID already exists.
func (m *KILMT11Manager) Add(r *KILMT11Reservation) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.reservations[r.ID]; ok {
		return KILMT11ErrDuplicateID
	}
	m.reservations[r.ID] = r
	return nil
}

// ReceiveResult processes a result for the reservation identified by id.
// The step parameter represents the logical step at which the result was produced.
func (m *KILMT11Manager) ReceiveResult(id string, visited bool, step int) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	r, ok := m.reservations[id]
	if !ok {
		return KILMT11ErrReservationNotFound
	}
	if step < r.Deadline {
		r.expired = true
		delete(m.reservations, id)
		return KILMT11ErrExpiredReservation
	}
	if r.done {
		return KILMT11ErrDuplicateResult
	}
	r.result = &KILMT11Result{Visited: visited}
	r.done = true
	return nil
}

// Rollback removes a reservation from the manager without marking it completed.
func (m *KILMT11Manager) Rollback(id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.reservations[id]; !ok {
		return KILMT11ErrReservationNotFound
	}
	delete(m.reservations, id)
	return nil
}

// OutstandingCount returns the number of active (not done) reservations.
func (m *KILMT11Manager) OutstandingCount() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	count := 0
	for _, r := range m.reservations {
		if !r.done {
			count++
		}
	}
	return count
}

// AllResults returns a slice of all results processed (including placeholders for pending). The order is unspecified.
func (m *KILMT11Manager) AllResults() []*KILMT11Result {
	m.mu.Lock()
	defer m.mu.Unlock()
	res := make([]*KILMT11Result, 0, len(m.reservations))
	for _, r := range m.reservations {
		if r.result == nil {
			res = append(res, &KILMT11Result{Visited: false})
		} else {
			res = append(res, r.result)
		}
	}
	return res
}

// ReservationInfo returns a snapshot of the reservation state. Useful for tests.
func (m *KILMT11Manager) ReservationInfo(id string) (*KILMT11Reservation, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	r, ok := m.reservations[id]
	if !ok {
		return nil, KILMT11ErrReservationNotFound
	}
	copy := *r
	return &copy, nil
}

// BoundedSum aggregates the bounded count across all reservations.
func (m *KILMT11Manager) BoundedSum() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	sum := 0
	for _, r := range m.reservations {
		sum += r.Bounded
	}
	return sum
}
