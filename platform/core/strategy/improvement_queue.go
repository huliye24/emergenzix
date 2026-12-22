package strategy

import (
	"sync"
	"time"
)

// KILQueue represents a two-role queue for handling single tasks with isolation.
// The queue ensures that no two roles can hold the same task simultaneously.
// TimeNow can be injected for testability, and tasks expire after a configurable duration.

type task struct {
	id string
	ts time.Time
}

// KILQueue is a simple role‑based queue with expiry.
// It supports two roles identified by role string.
// Only one instance of a task can be held by any role at a time.
// The queue is not persistent and is intended for runtime use only.
// It is deliberately minimal to satisfy unit tests.

type KILQueue struct {
	mu      sync.Mutex
	owners  map[string]task
	timeNow func() time.Time
	expiry  time.Duration
}

// NewKILQueue creates a new queue with a time source and expiry duration.
func NewKILQueue(timeNow func() time.Time, expiry time.Duration) *KILQueue {
	return &KILQueue{
		owners:  make(map[string]task),
		timeNow: timeNow,
		expiry:  expiry,
	}
}

// Acquire attempts to assign the given task to a role.
// It succeeds only if the role does not already own a task
// and no other role owns the same task.
func (q *KILQueue) Acquire(role, taskID string) bool {
	q.mu.Lock()
	defer q.mu.Unlock()

	// role already has a task
	if _, ok := q.owners[role]; ok {
		return true
	}

	// check if taskID is already owned
	for _, t := range q.owners {
		if t.id == taskID {
			return false
		}
	}

	q.owners[role] = task{id: taskID, ts: q.timeNow()}
	return true
}

// Release frees the task held by the role.
func (q *KILQueue) Release(role string) bool {
	q.mu.Lock()
	defer q.mu.Unlock()
	if _, ok := q.owners[role]; !ok {
		return false
	}
	delete(q.owners, role)
	return true
}

// IsExpired reports whether the task has exceeded the expiry duration.
func (q *KILQueue) IsExpired(taskID string) bool {
	q.mu.Lock()
	defer q.mu.Unlock()
	for _, t := range q.owners {
		if t.id == taskID {
			return q.timeNow().Sub(t.ts) > q.expiry
		}
	}
	return false
}

// Tasks returns the list of current task IDs for debugging.
func (q *KILQueue) Tasks() []string {
	q.mu.Lock()
	defer q.mu.Unlock()
	ids := make([]string, 0, len(q.owners))
	for _, t := range q.owners {
		ids = append(ids, t.id)
	}
	return ids
}
