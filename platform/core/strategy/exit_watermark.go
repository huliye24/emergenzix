package strategy

import "sync"

// exitKey uniquely identifies an account and instrument.
type exitKey struct {
	account    string
	instrument string
}

// ExitWatermark maintains a per‑pair watermark to block stale decision signals.
// A watermark is the maximum timestamp that is considered "old" for the
// corresponding account‑instrument pair. Any signal with a timestamp that is
// less than or equal to the stored watermark will be rejected.
//
// All public methods are safe for concurrent use.
//
// The watermark is updated by three stages of lifecycle:
// 1. Exit – when the user manually exits a position.
// 2. Recovery – when the system reconciles after a manual exit.
// 3. Close – when a market bar closes and is processed by the strategy.
// Each update pushes the watermark forward to the supplied timestamp.
//
// The initial watermark value for a key is zero, meaning all timestamps are
// considered valid. An explicit assertion in pure logic guarantees that the
// watermark never moves backward.
//
// This component is deliberately simple so that unit tests can focus on
// behaviour without side effects.
//
// State is held in-memory only. Persistence is handled elsewhere in the
// production system.

type ExitWatermark struct {
	mu sync.RWMutex
	wm map[exitKey]int64
}

// NewExitWatermark constructs an empty watermark table.
func NewExitWatermark() *ExitWatermark {
	return &ExitWatermark{wm: map[exitKey]int64{}}
}

// update sets the watermark for the key to the maximum of the current
// value and ts. It is the core logic used by all updates.
func (e *ExitWatermark) update(account, instrument string, ts int64) {
	e.mu.Lock()
	defer e.mu.Unlock()
	k := exitKey{account: account, instrument: instrument}
	if cur, ok := e.wm[k]; !ok || ts > cur {
		e.wm[k] = ts
	}
}

// UpdateExit records the timestamp of a manual exit. All subsequent signals
// on the same account‑instrument pair with a time <= ts will be considered
// "old".
func (e *ExitWatermark) UpdateExit(account, instrument string, ts int64) {
	e.update(account, instrument, ts)
}

// UpdateRecovery records the timestamp of a reconciliation / recovery event.
// The watermark is also moved forward, ensuring that once a recovery has
// happened, signals older than that time are not re‑evaluated.
func (e *ExitWatermark) UpdateRecovery(account, instrument string, ts int64) {
	e.update(account, instrument, ts)
}

// UpdateClose records the timestamp of a processed bar close. This is used
// to protect against signals that might be processed out of order around
// bar boundaries.
func (e *ExitWatermark) UpdateClose(account, instrument string, ts int64) {
	e.update(account, instrument, ts)
}

// Allowed reports whether the timestamp ts is newer than the stored
// watermark for the given account‑instrument pair. It returns true if
// ts > watermark.
func (e *ExitWatermark) Allowed(account, instrument string, ts int64) bool {
	e.mu.RLock()
	defer e.mu.RUnlock()
	k := exitKey{account: account, instrument: instrument}
	if cur, ok := e.wm[k]; ok {
		return ts > cur
	}
	return true
}

// Watermark returns the current watermark for a key, mainly for testing.
func (e *ExitWatermark) Watermark(account, instrument string) int64 {
	e.mu.RLock()
	defer e.mu.RUnlock()
	k := exitKey{account: account, instrument: instrument}
	if cur, ok := e.wm[k]; ok {
		return cur
	}
	return 0
}
