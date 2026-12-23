package historical

import (
	"fmt"
	"sync"
	"time"
)

// LeaseStatus defines possible lease states.
const (
	LeaseStatusActive   = "Active"
	LeaseStatusExpired  = "Expired"
	LeaseStatusReplaced = "Replaced"
	LeaseStatusUnknown  = "Unknown"
)

// internal representation of a lease.
type leaseState struct {
	id     string
	owner  string
	status string
	ts     time.Time
}

// HistWorkerLease manages a single-slot lease with basic semantics.
// It is deliberately minimal, avoiding any external dependencies or
// side‑effects beyond in‑memory state, making it suitable for unit tests
// and synthetic fixtures.
//
// The first time Acquire is invoked it creates a new lease. Subsequent
// attempts while the lease remains Active will fail. After a Release the
// state switches to Replaced, allowing a new lease to be issued. Heartbeats
// loss moves the state to Unknown; a new lease can be taken in this state.
//
// Attempts are counted per Acquire cycle.
//
// All methods are safe for concurrent use.
//
// It intentionally does *not* attempt to enforce time‑based expiry;
// callers can simulate expiration by setting the internal status.
//
// A minimal example is provided in the tests.
//
// Methods:
//  * Acquire
//  * Release
//  * Renew
//  * HeartbeatLost
//  * Expire
//  * Status
//  * AttemptCount
//  * Owner
//  * LeaseID
//
// See hist_worker_lease_test.go for usage.
//
//go:generate -n

type HistWorkerLease struct {
	mu      sync.Mutex
	lease   *leaseState
	attempt int
}

// NewHistWorkerLease constructs an empty lease manager.
func NewHistWorkerLease() *HistWorkerLease {
	return &HistWorkerLease{}
}

// Acquire attempts to obtain a lease for the given owner.
// It returns a lease id, the current attempt number and an error if the
// lease is already active. It increments the attempt counter on each
// successful acquire.
func (h *HistWorkerLease) Acquire(owner string) (string, int, error) {
	h.mu.Lock()
	defer h.mu.Unlock()

	if h.lease != nil && h.lease.status == LeaseStatusActive {
		return "", h.attempt, fmt.Errorf("lease already active")
	}
	h.attempt++
	id := fmt.Sprintf("lease-%d-%s", h.attempt, owner)
	h.lease = &leaseState{id: id, owner: owner, status: LeaseStatusActive, ts: time.Now()}
	return id, h.attempt, nil
}

// Release marks the current lease as Replaced.
// It returns an error if the lease id does not match the current active lease.
func (h *HistWorkerLease) Release(id string) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.lease == nil || h.lease.id != id {
		return fmt.Errorf("invalid lease id %s", id)
	}
	h.lease.status = LeaseStatusReplaced
	return nil
}

// Renew updates the timestamp of an active lease.
// It returns an error if the lease is not in Active state.
func (h *HistWorkerLease) Renew(id string) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.lease == nil || h.lease.id != id {
		return fmt.Errorf("invalid lease id %s", id)
	}
	if h.lease.status != LeaseStatusActive {
		return fmt.Errorf("cannot renew lease in state %s", h.lease.status)
	}
	h.lease.ts = time.Now()
	return nil
}

// HeartbeatLost marks the lease state as Unknown to simulate a heartbeat loss.
func (h *HistWorkerLease) HeartbeatLost() {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.lease != nil {
		h.lease.status = LeaseStatusUnknown
	}
}

// Expire marks the lease as Expired; renewal will be rejected.
func (h *HistWorkerLease) Expire() {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.lease != nil {
		h.lease.status = LeaseStatusExpired
	}
}

// Status returns the current lease status string.
func (h *HistWorkerLease) Status() string {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.lease == nil {
		return "None"
	}
	return h.lease.status
}

// AttemptCount returns how many times a lease has been successfully acquired.
func (h *HistWorkerLease) AttemptCount() int {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.attempt
}

// Owner returns the owner of the current lease, if any.
func (h *HistWorkerLease) Owner() string {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.lease == nil {
		return ""
	}
	return h.lease.owner
}

// LeaseID returns the id of the current lease, if any.
func (h *HistWorkerLease) LeaseID() string {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.lease == nil {
		return ""
	}
	return h.lease.id
}

// ID returns the ID of the current lease.
func (h *HistWorkerLease) ID() string {
	return h.LeaseID()
}
