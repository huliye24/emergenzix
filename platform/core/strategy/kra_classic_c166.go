package strategy

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
)

// KRAClassicC166DecisionFrame represents a frozen snapshot of the
// GameMasterContext for the C166 long‑tail crash test. It contains only
// immutable fields that can be safely used by deterministic test engines.
//
// Fields:
//   Symbol         – the traded symbol.
//   DivergenceScore – the distance metric used by the strategy.
//   Cutoff          – computed threshold used during the test.
//   Inventory       – a stable identifier copied from the context.
//   Hash            – deterministic SHA‑256 of the context JSON, used for
//                     identity comparisons and hash‑based deduplication.
//
// The struct intentionally holds only value types; no slices are
// exposed to keep the snapshot immutable.

type KRAC166KRAClassicC166DecisionFrame struct {
	Symbol          string
	DivergenceScore float64
	Cutoff          float64
	Inventory       string
	Hash            string
}

// NewKRAClassicC166DecisionFrame creates an immutable snapshot from the
// supplied GameMasterContext. All string/float data is copied; a SHA‑256
// hash of the original context is stored for stable identity.
func KRAC166NewKRAClassicC166DecisionFrame(ctx *GameMasterContext) *KRAC166KRAClassicC166DecisionFrame {
	if ctx == nil {
		return nil
	}
	// Compute hash of the original context.
	b, _ := json.Marshal(ctx)
	h := sha256.Sum256(b)
	hash := hex.EncodeToString(h[:])

	// Compute a logical cutoff based on the divergence score. The exact
	// formula is not critical for the test – it merely demonstrates that a
	// deterministic value can be derived.
	cutoff := -0.5 * ctx.DivergenceScore

	return &KRAC166KRAClassicC166DecisionFrame{
		Symbol:          ctx.Symbol,
		DivergenceScore: ctx.DivergenceScore,
		Cutoff:          cutoff,
		Inventory:       ctx.Inventory,
		Hash:            hash,
	}
}
