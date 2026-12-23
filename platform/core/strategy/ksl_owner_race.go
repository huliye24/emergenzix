package strategy

import (
	"errors"
	"sync"
	"time"
)

// FakeClock is a deterministic clock for tests.
type FakeClock struct {
	mu  sync.Mutex
	now time.Time
}

func NewFakeClock(start time.Time) *FakeClock { return &FakeClock{now: start} }
func (c *FakeClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}
func (c *FakeClock) Advance(d time.Duration) {
	c.mu.Lock()
	c.now = c.now.Add(d)
	c.mu.Unlock()
}

type ownerApproval struct {
	digest  string
	scope   string
	expires time.Time
	revoked bool
}

// KSLOwnerRace validates owner approvals and prevents concurrent/late rewrites.
type KSLOwnerRace struct {
	mu        sync.Mutex
	clock     *FakeClock
	approvals map[string]ownerApproval
	finalised bool
}

func NewKSLOwnerRace(clock *FakeClock) *KSLOwnerRace {
	return &KSLOwnerRace{clock: clock, approvals: map[string]ownerApproval{}}
}

func (k *KSLOwnerRace) AddApproval(owner, digest string, ttl time.Duration, scope string) error {
	if owner == "" || owner == "*" {
		return errors.New("invalid owner")
	}
	if digest == "" || scope == "" || ttl <= 0 {
		return errors.New("invalid approval fields")
	}
	k.mu.Lock()
	defer k.mu.Unlock()
	if k.finalised {
		return errors.New("approval already finalised")
	}
	if _, exists := k.approvals[owner]; exists {
		return errors.New("duplicate approval for owner")
	}
	k.approvals[owner] = ownerApproval{digest: digest, scope: scope, expires: k.clock.Now().Add(ttl)}
	return nil
}

func (k *KSLOwnerRace) Verify(owner, digest, scope string) error {
	k.mu.Lock()
	defer k.mu.Unlock()
	a, ok := k.approvals[owner]
	if !ok {
		return errors.New("owner approval not found")
	}
	if a.revoked {
		return errors.New("owner approval revoked")
	}
	if !k.clock.Now().Before(a.expires) {
		return errors.New("owner approval expired")
	}
	if a.digest != digest {
		return errors.New("owner approval digest mismatch")
	}
	if a.scope != scope {
		return errors.New("owner approval scope mismatch")
	}
	k.finalised = true
	return nil
}

func (k *KSLOwnerRace) Revoke(owner string) error {
	k.mu.Lock()
	defer k.mu.Unlock()
	a, ok := k.approvals[owner]
	if !ok {
		return errors.New("owner approval not found")
	}
	a.revoked = true
	k.approvals[owner] = a
	return nil
}
