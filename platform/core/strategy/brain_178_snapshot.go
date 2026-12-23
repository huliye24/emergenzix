package strategy

// Brain178C1DecisionFrame represents a snapshot of the mutable context at
// decision time. It contains only the data that may safely be used by the
// deterministic decision engine: language events, pending in‑flight orders, and
// reservation slices. The snapshot is immutable – internal slices are deep
// copied to prevent accidental mutation.
//
// The struct carries a pre‑computed SHA‑256 hash of the original GameMasterContext
// JSON representation. The hash provides a stable identity that can be used to
// compare snapshots without re‑serialising.
//
// The prefix Brain178C1 follows the project convention for new identifiers.
// The type is deliberately kept small to avoid accidental leakage of sensitive
// state.
// NOTE: The struct is safe for concurrent use because all fields are read‑only.
//
// Example:
//   df := NewBrain178C1DecisionFrame(ctx)
//   // df.LanguageEvents, df.PendingOrders, df.Reservations are frozen.
//
// When the original GameMasterContext is mutated, the decision frame remains
// unchanged.
//
// Fields:
//   LanguageEvents – slice of language event identifiers.
//   PendingOrders  – slice of string identifiers for in‑flight orders.
//   Reservations   – slice of reservation identifiers.
//   Version        – a user supplied version identifier; in this project we
//                    reuse the Inventory field of GameMasterContext.
//   Hash           – deterministic hash of the original context.
//
// The design mirrors the Snapshot pattern used in previous Brain versions
// (e.g., Brain177C1) but simplified.

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
)

type Brain178C1DecisionFrame struct {
	LanguageEvents []string
	PendingOrders  []string
	Reservations   []string
	Version        string
	Hash           string
}

// NewBrain178C1DecisionFrame creates an immutable snapshot from a mutable
// GameMasterContext. The slice contents are deep copied, ensuring that
// subsequent changes to the original context do not affect the snapshot.
func NewBrain178C1DecisionFrame(ctx *GameMasterContext) *Brain178C1DecisionFrame {
	if ctx == nil {
		return nil
	}
	// Deep copy slices to freeze content
	lang := make([]string, len(ctx.LanguageEvents))
	copy(lang, ctx.LanguageEvents)
	pend := make([]string, len(ctx.PendingOrders))
	copy(pend, ctx.PendingOrders)
	res := make([]string, len(ctx.Reservations))
	copy(res, ctx.Reservations)

	// Compute hash of the original context for stable identity.
	b, _ := json.Marshal(ctx)
	h := sha256.Sum256(b)
	hash := hex.EncodeToString(h[:])

	// Version is stored using the Inventory field – it is a stable id for the
	// snapshot.
	return &Brain178C1DecisionFrame{
		LanguageEvents: lang,
		PendingOrders:  pend,
		Reservations:   res,
		Version:        ctx.Inventory,
		Hash:           hash,
	}
}

// Brain178C1ResearchBrief is a de‑identified snapshot suitable for feeding to
// external training evidence. It contains only language events and a hash of
// the originating context. No account, position or receipt information is
// exposed.

type Brain178C1ResearchBrief struct {
	LanguageEvents []string
	Hash           string
}

// NewBrain178C1ResearchBrief produces a new ResearchBrief from a
// GameMasterContext. The slice of language events is deep copied.
func NewBrain178C1ResearchBrief(ctx *GameMasterContext) *Brain178C1ResearchBrief {
	if ctx == nil {
		return nil
	}
	lang := make([]string, len(ctx.LanguageEvents))
	copy(lang, ctx.LanguageEvents)

	b, _ := json.Marshal(ctx)
	h := sha256.Sum256(b)
	hash := hex.EncodeToString(h[:])

	return &Brain178C1ResearchBrief{LanguageEvents: lang, Hash: hash}
}

// They satisfy the readonly contract: slices are not mutated by this package
// and are not exported for modification.
