// Package strategy provides a simple queue for daily improvement tasks.
//
// The queue supports two roles: DIA‑Improver and DIA‑Verifier. The rules are:
//   - An agent can claim at most one micro‑task at a time.
//   - One task can be claimed by only one agent; the other must wait until it
//     is released or its lease expires.
//   - Lease expiration allows a new agent to claim the task.
//   - Releases move the task back to the pending state.
//
// The implementation is intentionally minimal – it only exposes what the
// tests in `improvement_queue_test.go` require. Any additional features would
// need to be added in tandem with their corresponding tests.
//
// The queue is thread‑safe but the tests never run concurrently.
package strategy

import (
	"errors"
	"sync"
	"time"
)

type Status int

// possible statuses of a task
const (
	Pending Status = iota
	Claimed
	Verified
	Rejected
)

// Task represents a micro‑change that can be claimed by an agent.
//
// The queue manages only the fields needed for claim logic. More fields can
// be added later—for example a code attachment, metrics or evidence.
type Task struct {
	ID      string
	Module  string
	Status  Status
	ClaimBy string
	ClaimAt time.Time
	Lease   time.Duration
}

// Queue maintains a set of tasks and the current claim state.
// The keys for the maps are task IDs and agent names respectively.
// The queue uses a read/write mutex to keep the implementation safe in
// concurrent environments.
type Queue struct {
	mu          sync.RWMutex
	tasks       map[string]*Task
	agentClaims map[string]bool // agent → has an active claim?
}

// NewQueue creates an empty queue.
func NewQueue() *Queue {
	return &Queue{
		tasks:       make(map[string]*Task),
		agentClaims: make(map[string]bool),
	}
}

// Add inserts a new task into the queue. Returns an error if a task with the
// same ID already exists.
func (q *Queue) Add(t *Task) error {
	q.mu.Lock()
	defer q.mu.Unlock()
	if _, ok := q.tasks[t.ID]; ok {
		return errors.New("task already exists")
	}
	t.Status = Pending
	q.tasks[t.ID] = t
	return nil
}

// Claim marks a task as claimed by an agent, setting the lease clock. It
// returns the task or an error.
func (q *Queue) Claim(taskID, agent string, lease time.Duration) (*Task, error) {
	q.mu.Lock()
	defer q.mu.Unlock()

	// an agent can't claim >1 at a time
	if q.agentClaims[agent] {
		return nil, errors.New("agent already has a claim")
	}

	t, ok := q.tasks[taskID]
	if !ok {
		return nil, errors.New("unknown task")
	}

	// if the task is in a state other than Pending, it might be claimed
	// by someone else. Check lease expiration.
	if t.Status == Claimed {
		if q.expires(t) {
			// expired – unlock old claim and the old agent's slot
			delete(q.agentClaims, t.ClaimBy)
			t.Status = Pending
			t.ClaimBy = ""
			t.ClaimAt = time.Time{}
		} else {
			return nil, errors.New("task already claimed")
		}
	}

	// Now we can claim
	t.Status = Claimed
	t.ClaimBy = agent
	t.ClaimAt = time.Now()
	t.Lease = lease
	q.agentClaims[agent] = true
	return t, nil
}

// Release frees the task from its current claim. It leaves the task in the
// Pending state and removes the agent’s claim flag.
func (q *Queue) Release(taskID, agent string) error {
	q.mu.Lock()
	defer q.mu.Unlock()

	t, ok := q.tasks[taskID]
	if !ok {
		return errors.New("unknown task")
	}

	if t.ClaimBy != agent {
		return errors.New("agent not owner of claim")
	}

	t.Status = Pending
	t.ClaimBy = ""
	t.ClaimAt = time.Time{}
	t.Lease = 0
	delete(q.agentClaims, agent)
	return nil
}

// expires returns true if the lease time of the task has expired.
func (q *Queue) expires(t *Task) bool {
	if t.Lease <= 0 {
		return false
	}
	return time.Since(t.ClaimAt) > t.Lease
}
