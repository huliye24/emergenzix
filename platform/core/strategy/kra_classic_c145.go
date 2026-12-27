package strategy

import (
	"errors"
	"strings"
	"sync"
)

// Source represents a research hypothesis entry for a given method.
type KRAC145Source struct {
	ID          string
	Name        string
	Description string
}

// KraClassicC145 maintains an in‑memory registry of video source methods.
type KRAC145KraClassicC145 struct {
	mu      sync.RWMutex
	sources map[string]KRAC145Source
}

// NewKraClassicC145 creates an empty registry.
func KRAC145NewKraClassicC145() *KRAC145KraClassicC145 {
	return &KRAC145KraClassicC145{
		sources: make(map[string]KRAC145Source),
	}
}

// RegisterSource adds a new source if the ID is non‑empty and not already
// registered. It returns an error otherwise.
func (k *KRAC145KraClassicC145) RegisterSource(src KRAC145Source) error {
	src.ID = KRAC145normalize(src.ID)
	if src.ID == "" {
		return errors.New("source ID cannot be empty")
	}
	k.mu.Lock()
	defer k.mu.Unlock()
	if _, exists := k.sources[src.ID]; exists {
		return errors.New("source already registered")
	}
	k.sources[src.ID] = src
	return nil
}

// GetSource retrieves a registered source by its ID. The bool return indicates
// whether the source existed.
func (k *KRAC145KraClassicC145) GetSource(id string) (KRAC145Source, bool) {
	id = KRAC145normalize(id)
	k.mu.RLock()
	defer k.mu.RUnlock()
	src, ok := k.sources[id]
	return src, ok
}

// normalize trims whitespace of an ID.
func KRAC145normalize(id string) string {
	return strings.TrimSpace(id)
}
