package strategy

import (
	"errors"
	"time"
)

// Reason represents a potential evidence requirement.
// Only non‑excluded reasons are processed.
// Window is interpreted as a duration after the current time.
// In real system categories would be typed.
// For test we keep them as strings.

type Reason struct {
	ID       string
	Excluded bool
	Category string
	Window   time.Duration
}

// EvidenceRequest captures the minimal evidence to request.
// The Category matches the reason and Expiry is current+Window.
// In practice this would be a struct with more metadata.

type EvidenceRequest struct {
	Category string
	Expiry   time.Time
}

// KILBoundedCollection limits evidence generation by cooldown, budget and deadline.
// The constructor accepts the budget, cooldown and deadline.
// Internally, it tracks the last request time per category and the number of requests.
// All operations are safe for sequential calls.

type KILBoundedCollection struct {
	cooldown time.Duration
	budget   int
	deadline time.Time
	count    int
	lastSeen map[string]time.Time
}

// NewKILBoundedCollection creates a new instance.
func NewKILBoundedCollection(budget int, cooldown time.Duration, deadline time.Time) *KILBoundedCollection {
	return &KILBoundedCollection{
		cooldown: cooldown,
		budget:   budget,
		deadline: deadline,
		lastSeen: make(map[string]time.Time),
	}
}

// CollectEvidence processes the given reasons and returns a slice of minimal evidence requests.
// Behavior:
//   - Excluded reasons are ignored.
//   - Duplicate categories are coalesced; only the first is kept.
//   - If the number of generated requests would exceed the budget, an error is returned.
//   - If the deadline has passed, an error is returned.
//   - If a category was requested within the cooldown interval, it is skipped.
func (c *KILBoundedCollection) CollectEvidence(now time.Time, reasons []Reason) ([]EvidenceRequest, error) {
	if now.After(c.deadline) {
		return nil, errors.New("deadline passed")
	}
	if c.count >= c.budget {
		return nil, errors.New("budget exhausted")
	}
	reqs := make([]EvidenceRequest, 0, len(reasons))
	seen := make(map[string]struct{})
	for _, r := range reasons {
		if r.Excluded {
			continue
		}
		if _, ok := seen[r.Category]; ok {
			continue
		}
		// cooldown check
		last, exists := c.lastSeen[r.Category]
		if exists && now.Sub(last) < c.cooldown {
			continue
		}
		seen[r.Category] = struct{}{}
		reqs = append(reqs, EvidenceRequest{Category: r.Category, Expiry: now.Add(r.Window)})
		// mark seen
		c.lastSeen[r.Category] = now
	}
	if c.count+len(reqs) > c.budget {
		return nil, errors.New("budget would be exceeded")
	}
	c.count += len(reqs)
	return reqs, nil
}
