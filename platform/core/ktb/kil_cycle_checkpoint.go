package ktb

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
)

// SourceState tracks per-source state for a KIL cycle.
// The semantics are simplified for testability.
// Only the fields needed for the current tests are included.
// All fields are exported for easier access in tests.
// In production use, these would be more complex.
//
// Watermark is the last acknowledged position. 0 means none.
// Intents holds intents that have been submitted but not yet confirmed.
// Confirmed holds intents that have been acknowledged.
// NextEarliest is a placeholder (not used in tests).
//
// This type is safe for concurrent use.
//
// The struct is serializable for persistence.

// SourceState represents state for a single data source.
// It is intentionally minimal.

type SourceState struct {
	Watermark    uint64          `json:"watermark"`
	Intents      map[string]bool `json:"intents"`
	Confirmed    map[string]bool `json:"confirmed"`
	NextEarliest int64           `json:"next_earliest"`
}

// KILCycleCheckpoint manages state across multiple sources.
// It keeps an in-memory map of src -> state and supports
// serialization for persistence.
//
// Methods return errors when attempting invalid operations.

// KILCycleCheckpoint holds the checkpoint data.
// It should be initialized with NewCheckpoint.

type KILCycleCheckpoint struct {
	mu    sync.Mutex
	state map[string]*SourceState
}

// NewCheckpoint creates an empty checkpoint.
func NewCheckpoint() *KILCycleCheckpoint {
	return &KILCycleCheckpoint{state: make(map[string]*SourceState)}
}

// getSource ensures a SourceState exists for src.
func (c *KILCycleCheckpoint) getSource(src string) *SourceState {
	c.mu.Lock()
	defer c.mu.Unlock()
	if s, ok := c.state[src]; ok {
		return s
	}
	s := &SourceState{Intents: make(map[string]bool), Confirmed: make(map[string]bool)}
	c.state[src] = s
	return s
}

// AddDiscovery records a watermark observation for a source.
func (c *KILCycleCheckpoint) AddDiscovery(src string, w uint64) {
	s := c.getSource(src)
	c.mu.Lock()
	defer c.mu.Unlock()
	if w > s.Watermark {
		s.Watermark = w
	}
}

// AddIntent records that an intent has been submitted for src.
func (c *KILCycleCheckpoint) AddIntent(src, intent string) error {
	if intent == "" {
		return fmt.Errorf("intent empty")
	}
	s := c.getSource(src)
	c.mu.Lock()
	defer c.mu.Unlock()
	if s.Intents[intent] {
		return fmt.Errorf("intent %s already pending for %s", intent, src)
	}
	s.Intents[intent] = true
	return nil
}

// ConfirmIntent records that an intent has been confirmed for src.
func (c *KILCycleCheckpoint) ConfirmIntent(src, intent string) error {
	s := c.getSource(src)
	c.mu.Lock()
	defer c.mu.Unlock()
	if !s.Intents[intent] {
		return fmt.Errorf("intent %s not pending for %s", intent, src)
	}
	// Move to confirmed
	delete(s.Intents, intent)
	s.Confirmed[intent] = true
	// For this simplified model, increment watermark
	s.Watermark++
	return nil
}

// GetState returns a deep copy of the SourceState for src.
func (c *KILCycleCheckpoint) GetState(src string) (*SourceState, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if s, ok := c.state[src]; ok {
		copy := &SourceState{Watermark: s.Watermark, NextEarliest: s.NextEarliest}
		copy.Intents = make(map[string]bool)
		for k, v := range s.Intents {
			copy.Intents[k] = v
		}
		copy.Confirmed = make(map[string]bool)
		for k, v := range s.Confirmed {
			copy.Confirmed[k] = v
		}
		return copy, true
	}
	return nil, false
}

// Save persists the checkpoint state to the directory dir as JSON.
func (c *KILCycleCheckpoint) Save(dir string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	path := filepath.Join(dir, "checkpoint.json")
	data, err := json.MarshalIndent(c.state, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0644)
}

// Load loads checkpoint state from dir.
func (c *KILCycleCheckpoint) Load(dir string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	path := filepath.Join(dir, "checkpoint.json")
	b, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	var state map[string]*SourceState
	if err = json.Unmarshal(b, &state); err != nil {
		return err
	}
	// Ensure maps inside are non-nil
	for _, s := range state {
		if s.Intents == nil {
			s.Intents = make(map[string]bool)
		}
		if s.Confirmed == nil {
			s.Confirmed = make(map[string]bool)
		}
	}
	c.state = state
	return nil
}

// IsIdle returns true if all sources have no pending intents.
func (c *KILCycleCheckpoint) IsIdle() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, s := range c.state {
		if len(s.Intents) > 0 {
			return false
		}
	}
	return true
}

// Main public API is provided via the functions above.
