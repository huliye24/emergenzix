package core

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"syscall"
	"time"
)

// Lease is a single-writer ownership record for a task. The file lock around
// read/modify/write serializes access across processes; the TTL lets a dead
// owner's lease expire.
type Lease struct {
	Task        string `json:"task"`
	Owner       string `json:"owner"`
	AcquiredAt  string `json:"acquired_at"`
	HeartbeatAt string `json:"heartbeat_at"`
	ExpiresAt   string `json:"expires_at"`
}

type LeaseStore struct {
	dir string
}

func NewLeaseStore(dir string) (*LeaseStore, error) {
	if dir == "" {
		return nil, errors.New("empty lease directory")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	return &LeaseStore{dir: dir}, nil
}

func leaseKey(task string) string {
	sum := sha256.Sum256([]byte(task))
	return hex.EncodeToString(sum[:16])
}

func (s *LeaseStore) paths(task string) (lock, lease string) {
	k := leaseKey(task)
	return filepath.Join(s.dir, k+".lock"), filepath.Join(s.dir, k+".lease")
}

func (s *LeaseStore) withLock(task string, fn func(leasePath string) error) error {
	lockPath, leasePath := s.paths(task)
	f, err := os.OpenFile(lockPath, os.O_CREATE|os.O_RDWR, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX); err != nil {
		return err
	}
	defer syscall.Flock(int(f.Fd()), syscall.LOCK_UN)
	return fn(leasePath)
}

func readLease(path string) (*Lease, error) {
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var l Lease
	if err := json.Unmarshal(data, &l); err != nil {
		return nil, fmt.Errorf("corrupt lease: %w", err)
	}
	if l.Task == "" || l.Owner == "" || l.ExpiresAt == "" {
		return nil, errors.New("incomplete lease record")
	}
	return &l, nil
}

func writeLease(path string, l Lease) error {
	payload, err := json.Marshal(l)
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	f, err := os.OpenFile(tmp, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	if _, err := f.Write(payload); err != nil {
		f.Close()
		return err
	}
	if err := f.Sync(); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

func parseLeaseTime(s string) (time.Time, error) {
	t, err := time.Parse(time.RFC3339Nano, s)
	if err != nil {
		return time.Time{}, fmt.Errorf("invalid lease time %q: %w", s, err)
	}
	return t, nil
}

// Acquire obtains ownership of task for ttl. A live lease held by another
// owner is rejected; an expired lease may be taken over. Re-acquiring as the
// same owner refreshes the lease.
func (s *LeaseStore) Acquire(task, owner string, ttl time.Duration, now time.Time) (Lease, error) {
	if task == "" || owner == "" {
		return Lease{}, errors.New("task and owner are required")
	}
	if ttl <= 0 {
		return Lease{}, errors.New("ttl must be positive")
	}
	var result Lease
	err := s.withLock(task, func(leasePath string) error {
		current, err := readLease(leasePath)
		if err != nil {
			return err
		}
		if current != nil {
			expires, err := parseLeaseTime(current.ExpiresAt)
			if err != nil {
				return err
			}
			if now.Before(expires) && current.Owner != owner {
				return fmt.Errorf("lease held by %q until %s", current.Owner, current.ExpiresAt)
			}
		}
		at := now.UTC().Format(time.RFC3339Nano)
		result = Lease{
			Task: task, Owner: owner, AcquiredAt: at, HeartbeatAt: at,
			ExpiresAt: now.Add(ttl).UTC().Format(time.RFC3339Nano),
		}
		return writeLease(leasePath, result)
	})
	return result, err
}

// Renew extends a live lease owned by owner.
func (s *LeaseStore) Renew(task, owner string, ttl time.Duration, now time.Time) (Lease, error) {
	if task == "" || owner == "" || ttl <= 0 {
		return Lease{}, errors.New("task, owner, and positive ttl are required")
	}
	var result Lease
	err := s.withLock(task, func(leasePath string) error {
		current, err := readLease(leasePath)
		if err != nil {
			return err
		}
		if current == nil {
			return errors.New("lease not found")
		}
		if current.Owner != owner {
			return fmt.Errorf("lease owned by %q", current.Owner)
		}
		expires, err := parseLeaseTime(current.ExpiresAt)
		if err != nil {
			return err
		}
		if !now.Before(expires) {
			return errors.New("lease expired")
		}
		result = *current
		result.HeartbeatAt = now.UTC().Format(time.RFC3339Nano)
		result.ExpiresAt = now.Add(ttl).UTC().Format(time.RFC3339Nano)
		return writeLease(leasePath, result)
	})
	return result, err
}

// Release removes the lease if owned by owner. Releasing a missing lease is
// idempotent; releasing another owner's lease fails.
func (s *LeaseStore) Release(task, owner string) error {
	if task == "" || owner == "" {
		return errors.New("task and owner are required")
	}
	return s.withLock(task, func(leasePath string) error {
		current, err := readLease(leasePath)
		if err != nil {
			return err
		}
		if current == nil {
			return nil
		}
		if current.Owner != owner {
			return fmt.Errorf("lease owned by %q", current.Owner)
		}
		return os.Remove(leasePath)
	})
}

func (s *LeaseStore) Status(task string, now time.Time) (Lease, bool, error) {
	var result Lease
	var live bool
	err := s.withLock(task, func(leasePath string) error {
		current, err := readLease(leasePath)
		if err != nil {
			return err
		}
		if current == nil {
			return nil
		}
		expires, err := parseLeaseTime(current.ExpiresAt)
		if err != nil {
			return err
		}
		result = *current
		live = now.Before(expires)
		return nil
	})
	return result, live, err
}
