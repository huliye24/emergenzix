package strategy

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
)

// Loss210C5Persist isolates state for exit watermark per account‑instrument pair
// across restarts. It steps on top of the existing ExitWatermark logic but
// provides persistence to a JSON file located in a user‑supplied directory.
//
// The struct intentionally mirrors the concurrent safety of ExitWatermark.
//
// All methods are safe for concurrent use.

// key composes an account‑instrument identifier.
func loss210PersistKey(account, instrument string) string { return account + "|" + instrument }

// Loss210C5Persist keeps the timestamp watermark for each account‑instrument pair
// and serialises the key map to a JSON file.
// The file is created in the provided dir with a fixed name.

type Loss210C5Persist struct {
	mu        sync.RWMutex
	wm        map[string]int64
	stateFile string
}

// NewLoss210C5Persist creates a persistent watermark instance. If the state file
// exists, it is loaded. The directory is created if necessary.
func NewLoss210C5Persist(dir string) (*Loss210C5Persist, error) {
	if dir == "" {
		return nil, fmt.Errorf("state directory must be specified")
	}
	// Ensure the directory exists.
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	p := &Loss210C5Persist{wm: make(map[string]int64), stateFile: filepath.Join(dir, "loss210state.json")}
	// Load existing state if file exists.
	if data, err := os.ReadFile(p.stateFile); err == nil {
		if err := json.Unmarshal(data, &p.wm); err != nil {
			return nil, fmt.Errorf("could not unmarshal state: %w", err)
		}
	} else if !os.IsNotExist(err) {
		return nil, err
	}
	return p, nil
}

// update sets the watermark for key to the maximum of current and ts.
func (p *Loss210C5Persist) update(account, instrument string, ts int64) {
	p.mu.Lock()
	defer p.mu.Unlock()
	k := loss210PersistKey(account, instrument)
	if cur, ok := p.wm[k]; !ok || ts > cur {
		p.wm[k] = ts
	}
}

// UpdateExit records the timestamp of a manual exit. Subsequent signals with a
// timestamp less than or equal to this will be considered stale.
func (p *Loss210C5Persist) UpdateExit(account, instrument string, ts int64) {
	p.update(account, instrument, ts)
}

// UpdateRecovery records the timestamp of a reconciliation / recovery event.
func (p *Loss210C5Persist) UpdateRecovery(account, instrument string, ts int64) {
	p.update(account, instrument, ts)
}

// UpdateClose records the timestamp of a processed bar close.
func (p *Loss210C5Persist) UpdateClose(account, instrument string, ts int64) {
	p.update(account, instrument, ts)
}

// Allowed reports whether ts is newer than the stored watermark for the key.
func (p *Loss210C5Persist) Allowed(account, instrument string, ts int64) bool {
	p.mu.RLock()
	defer p.mu.RUnlock()
	k := loss210PersistKey(account, instrument)
	if cur, ok := p.wm[k]; ok {
		return ts > cur
	}
	return true
}

// Watermark returns the current watermark for a key. Mainly for testing.
func (p *Loss210C5Persist) Watermark(account, instrument string) int64 {
	p.mu.RLock()
	defer p.mu.RUnlock()
	k := loss210PersistKey(account, instrument)
	if cur, ok := p.wm[k]; ok {
		return cur
	}
	return 0
}

// Save serialises the current watermark state to disk. Existing file is truncated.
func (p *Loss210C5Persist) Save() error {
	p.mu.RLock()
	defer p.mu.RUnlock()
	data, err := json.MarshalIndent(p.wm, "", "  ")
	if err != nil {
		return fmt.Errorf("could not marshal state: %w", err)
	}
	if err := os.WriteFile(p.stateFile, data, 0o644); err != nil {
		return fmt.Errorf("could not write state file: %w", err)
	}
	return nil
}

// Load reads persisted state from disk, replacing any existing state.
func (p *Loss210C5Persist) Load() error {
	p.mu.Lock()
	defer p.mu.Unlock()
	data, err := os.ReadFile(p.stateFile)
	if err != nil {
		if os.IsNotExist(err) {
			// nothing to load, leave state empty
			return nil
		}
		return fmt.Errorf("could not read state file: %w", err)
	}
	if err := json.Unmarshal(data, &p.wm); err != nil {
		return fmt.Errorf("could not unmarshal state: %w", err)
	}
	return nil
}
