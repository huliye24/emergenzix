package strategy

import (
	"errors"
	"sync"
	"time"
)

// Errors returned by ModuleRace operations.
var (
	ErrBusy       = errors.New("module is claimed by another worker")
	ErrSelf       = errors.New("worker already holds the module lease")
	ErrNotOwner   = errors.New("worker does not own the lease to release")
	ErrNotClaimed = errors.New("module not claimed")
)

// ModuleRace implements a simple single-writer policy for modules.
// It allows a worker to acquire a lease on a module. The lease is
// considered expired after LeaseDuration; a stale lease can be
// overwritten by a new worker.
// The implementation is safe for concurrent use.
//
// It intentionally uses only standard library types.
// The secret/config is zero-configuration, suitable for the
// Staged NightSafe micro-task.

type lease struct {
	owner     string
	timestamp time.Time
}

// ModuleRace holds the lease state of modules.
// The zero value can be used.
// TODO: expose configuration.

type ModuleRace struct {
	mu            sync.Mutex
	leases        map[string]*lease
	LeaseDuration time.Duration
}

// NewModuleRace creates a ModuleRace with a default lease duration.
func NewModuleRace() *ModuleRace {
	return &ModuleRace{
		leases:        make(map[string]*lease),
		LeaseDuration: time.Second, // 1s default; overridden in tests
	}
}

// Acquire attempts to obtain a lease for a worker on a module.
// The following rules are enforced:
//   - Only one worker may own a lease at a time.
//   - A worker that already owns the lease is rejected with ErrSelf.
//   - A different worker attempting to acquire an active lease is
//     rejected with ErrBusy.
//   - If the existing lease is stale (older than LeaseDuration) it is
//     overwritten.
func (mr *ModuleRace) Acquire(workerID, module string) error {
	mr.mu.Lock()
	defer mr.mu.Unlock()

	l, exists := mr.leases[module]
	if !exists {
		mr.leases[module] = &lease{owner: workerID, timestamp: time.Now()}
		return nil
	}

	// Check for stale lease
	if time.Since(l.timestamp) > mr.LeaseDuration {
		mr.leases[module] = &lease{owner: workerID, timestamp: time.Now()}
		return nil
	}

	if l.owner == workerID {
		return ErrSelf
	}
	return ErrBusy
}

// Release relinquishes the lease of a worker on a module.
// It returns an error if no lease exists or the worker is not the
// owner.
func (mr *ModuleRace) Release(workerID, module string) error {
	mr.mu.Lock()
	defer mr.mu.Unlock()

	l, exists := mr.leases[module]
	if !exists {
		return ErrNotClaimed
	}
	if l.owner != workerID {
		return ErrNotOwner
	}
	delete(mr.leases, module)
	return nil
}

// IsStale checks if the lease is waiting longer than LeaseDuration.
func (mr *ModuleRace) IsStale(module string) bool {
	mr.mu.Lock()
	defer mr.mu.Unlock()
	l, exists := mr.leases[module]
	if !exists {
		return true
	}
	return time.Since(l.timestamp) > mr.LeaseDuration
}
