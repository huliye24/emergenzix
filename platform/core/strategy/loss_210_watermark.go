package strategy

import "sync"

// lossKey uniquely identifies an account and instrument for the 210 loss watermark.
// It is intentionally distinct from exitKey to avoid accidental reuse.
type lossKey struct {
	account    string
	instrument string
}

// Loss210C1Watermark tracks the highest timestamp considered outdated for a
// particular account‑instrument pair, so that signals older than that time can
// be safely rejected. The watermark is updated on three kinds of events:
//   * Close – when a market bar has closed and is processed by the strategy.
//   * Exit – when a manual exit (or loss‑triggered exit) has occurred.
//   * Recovery – when the system reconciles after an exit.
// It is effectively the same logic as ExitWatermark but kept separate for
// clarity in the strategy layer.
//
// All methods are safe for concurrent use.

type Loss210C1Watermark struct {
	mu sync.RWMutex
	wm map[lossKey]int64
}

// NewLoss210C1Watermark creates an empty watermark table.
func NewLoss210C1Watermark() *Loss210C1Watermark {
	return &Loss210C1Watermark{wm: map[lossKey]int64{}}
}

// internal update sets the watermark for the key to max(current, ts).
func (w *Loss210C1Watermark) update(account, instrument string, ts int64) {
	w.mu.Lock()
	defer w.mu.Unlock()
	k := lossKey{account: account, instrument: instrument}
	if cur, ok := w.wm[k]; !ok || ts > cur {
		w.wm[k] = ts
	}
}

// UpdateClose records the timestamp of a processed bar close.
func (w *Loss210C1Watermark) UpdateClose(account, instrument string, ts int64) {
	w.update(account, instrument, ts)
}

// UpdateExit records when a manual exit or loss‑triggered exit occurs.
func (w *Loss210C1Watermark) UpdateExit(account, instrument string, ts int64) {
	w.update(account, instrument, ts)
}

// UpdateRecovery records a reconciliation/recovery event.
func (w *Loss210C1Watermark) UpdateRecovery(account, instrument string, ts int64) {
	w.update(account, instrument, ts)
}

// Allowed reports whether the signal timestamp ts is newer than the stored
// watermark for the given account‑instrument pair.
func (w *Loss210C1Watermark) Allowed(account, instrument string, ts int64) bool {
	w.mu.RLock()
	defer w.mu.RUnlock()
	k := lossKey{account: account, instrument: instrument}
	if cur, ok := w.wm[k]; ok {
		return ts > cur
	}
	return true
}

// Watermark exposes the current watermark for testing.
func (w *Loss210C1Watermark) Watermark(account, instrument string) int64 {
	w.mu.RLock()
	defer w.mu.RUnlock()
	k := lossKey{account: account, instrument: instrument}
	if cur, ok := w.wm[k]; ok {
		return cur
	}
	return 0
}
