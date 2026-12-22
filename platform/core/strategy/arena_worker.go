package strategy

import (
	"errors"
	"fmt"
	"time"
)

// Lease represents a game campaign lease used by an Arena worker.
// The Lease must be claimed by one worker at a time, and heartbeats
// keep the lease alive for the duration of its TTL.
// The TTL is measured from the most recent heartbeat.
// If no heartbeat is received within the TTL, the lease is considered
// expired and can be claimed by another worker.
// An expired lease cannot be completed.
// The ArtifacHash field is kept for reference. In a real implementation
// it would be compared to the artifact shipped with the campaign.
// For this simplified test worker it is only stored.
//
// Note: Discipline this struct outside of tests; keep no secret data.
//
// The struct fields are exported for test access but should be treated
// as internal implementation detail.
//
// Example usage in tests:
//   lease := &Lease{ID:"camp1", HostRole:"ARENA_CPU", TTL:200*time.Millisecond}
//   w := NewArenaWorker("w1","ARENA_CPU", reg)
//   w.Claim(lease)
//   w.Heartbeat(lease)
//   // ...
//   w.Complete(lease, evidenceRecord)
//
// Eventual race conditions are avoided by call sequencing in tests.
// TODO: Add concurrency protection if used concurrently.
//
//
//

// Lease holds the state for a single campaign lease.
type Lease struct {
	ID            string
	HostRole      string
	TTL           time.Duration
	ArtifactHash  string
	LastHeartbeat time.Time
	ClaimedBy     string
	Completed     bool
}

// Expired reports whether the lease has expired due to lack of heartbeat.
func (l *Lease) Expired() bool {
	if l.TTL == 0 {
		return false
	}
	return time.Now().After(l.LastHeartbeat.Add(l.TTL))
}

// ArenaWorker performs the simple arena CPU worker contract for tests.
// It accepts jobs from a lease, sends heartbeats, writes immutable evidence
// through EvidenceRegistry, and completes or fails the job. It enforces the
// constraints described in the task: single ownership, heartbeat validity,
// immutable result, and no duplicate completion.
type ArenaWorker struct {
	ID       string
	HostRole string // should be "ARENA_CPU"
	registry *EvidenceRegistry
}

// NewArenaWorker constructs a worker with the given identifier and host role.
func NewArenaWorker(id, host string, reg *EvidenceRegistry) *ArenaWorker {
	return &ArenaWorker{ID: id, HostRole: host, registry: reg}
}

// Claim attempts to take control of the lease.
// It returns an error if the lease is already claimed by another active worker
// or if the host role is not appropriate for an arena worker.
func (w *ArenaWorker) Claim(l *Lease) error {
	if l == nil {
		return errors.New("lease is nil")
	}
	if l.HostRole != w.HostRole {
		return fmt.Errorf("cannot claim lease for host %s; worker role %s", l.HostRole, w.HostRole)
	}
	if l.HostRole != "ARENA_CPU" {
		return fmt.Errorf("unrestricted host role %s for arena worker", l.HostRole)
	}
	if l.ClaimedBy != "" && !l.Expired() {
		return fmt.Errorf("lease already claimed by %s", l.ClaimedBy)
	}
	l.ClaimedBy = w.ID
	l.LastHeartbeat = time.Now()
	return nil
}

// Heartbeat updates the lease's last heartbeat to keep the lease alive.
func (w *ArenaWorker) Heartbeat(l *Lease) error {
	if l == nil {
		return errors.New("lease is nil")
	}
	if l.ClaimedBy != w.ID {
		return errors.New("worker not owner of lease")
	}
	l.LastHeartbeat = time.Now()
	return nil
}

// Complete records immutable evidence and marks the lease as completed.
// It returns an error if the lease is already completed or has expired.
func (w *ArenaWorker) Complete(l *Lease, rec EvidenceRecord) error {
	if l == nil {
		return errors.New("lease is nil")
	}
	if l.ClaimedBy != w.ID {
		return errors.New("worker not owner of lease")
	}
	if l.Completed {
		return errors.New("lease already completed")
	}
	if l.Expired() {
		return errors.New("lease expired")
	}
	// Register evidence for the strategy. For the simplified tests we
	// assume strategy ID is the lease ID and version is 1.
	if err := w.registry.AddEvidence(l.ID, 1, rec); err != nil {
		return fmt.Errorf("adding evidence: %w", err)
	}
	l.Completed = true
	return nil
}

// Fail marks the lease as completed without adding evidence.
// In realistic scenarios this would record a failure reason.
func (w *ArenaWorker) Fail(l *Lease, reason string) error {
	if l == nil {
		return errors.New("lease is nil")
	}
	if l.ClaimedBy != w.ID {
		return errors.New("worker not owner of lease")
	}
	if l.Completed {
		return errors.New("lease already completed")
	}
	if l.Expired() {
		return errors.New("lease expired")
	}
	// Simply mark as completed for test purposes.
	l.Completed = true
	return nil
}
