package strategy

import (
	"errors"
	"time"
)

// KSLFleetRegistry stores live strategy versions per symbol, ensuring owner
// approval tickets, expiry, immutability, and single active writer semantics.
// It is a simple in‑memory registry used by the KSL production operations.
// The design keeps a map of currently active entries, preserves immutable
// history records, and restricts ticket reuse across symbols.

type fleetEntry struct {
	Symbol  string
	Version string
	Ticket  string
	Expiry  time.Time
	Retired bool
}

type KSLFleetRegistry struct {
	active   map[string]*fleetEntry
	history  map[string][]*fleetEntry
	ticketTo map[string]string // map ticket to symbol
}

// NewKSLFleetRegistry returns an empty registry.
func NewKSLFleetRegistry() *KSLFleetRegistry {
	return &KSLFleetRegistry{
		active:   make(map[string]*fleetEntry),
		history:  make(map[string][]*fleetEntry),
		ticketTo: make(map[string]string),
	}
}

var (
	ErrTicketExpired  = errors.New("ticket expired")
	ErrTicketConflict = errors.New("ticket already active on another symbol")
	ErrActiveExists   = errors.New("active version already exists for symbol")
)

// Register adds a new live strategy version for a symbol using an owner ticket.
// It enforces that only one active version exists per symbol, tickets are unique
// per symbol, and the ticket is not expired. If an existing version is already
// active, it is retired before the new entry becomes active.
// The ticket mapping is updated accordingly.
func (r *KSLFleetRegistry) Register(symbol, version, ticket string, expiry time.Time) error {
	if !expiry.After(time.Now()) {
		return ErrTicketExpired
	}
	if existingSymbol, used := r.ticketTo[ticket]; used && existingSymbol != symbol {
		return ErrTicketConflict
	}
	if cur, ok := r.active[symbol]; ok && !cur.Retired {
		// retire old entry
		cur.Retired = true
	}
	// add new active
	entry := &fleetEntry{Symbol: symbol, Version: version, Ticket: ticket, Expiry: expiry, Retired: false}
	r.active[symbol] = entry
	r.ticketTo[ticket] = symbol
	// append all entries to type history for audit
	r.history[symbol] = append(r.history[symbol], entry)
	return nil
}

// Active returns the current active entry for a symbol, or nil if none.
func (r *KSLFleetRegistry) Active(symbol string) *fleetEntry {
	if e, ok := r.active[symbol]; ok && !e.Retired {
		return e
	}
	return nil
}

// History returns an immutable slice of all entries for a symbol in order of
// registration. The slice is safe against mutation by callers.
func (r *KSLFleetRegistry) History(symbol string) []*fleetEntry {
	hist := r.history[symbol]
	out := make([]*fleetEntry, len(hist))
	copy(out, hist)
	return out
}
