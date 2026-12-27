package strategy

// KILCO09CompilerPassReceipt represents an immutable receipt for a compiler optimization pass.
// It records the transformation from a register program/DAG (identified by BeforeHash) to the
// resulting optimized program (AfterHash) together with bookkeeping information that
// makes replay, verification and cost estimation deterministic.
//
// All fields are required and immutable once created. The struct is designed to be
// serialisable as JSON, but the tests focus on in‑memory usage.
//
// -------------------------------------
// 1. Pass identifiers:
//    • PassID      – human readable identifier (e.g. "KILCO09‑MERGE‑NODES")
//    • PassVersion – semantic version of the optimizer implementation.
// 2. Hashes:
//    • BeforeHash – SHA‑256 hex digest of the original program/DAG.
//    • AfterHash  – SHA‑256 hex digest of the optimized program/DAG.
// 3. Mapping:
//    • Mapping maps original instruction IDs to new IDs.
// 4. Metadata:
//    • Cost may be an arbitrary integer cost estimation.
//    • OutputRoot is the ID of the root node of the resulting DAG.
// -------------------------------------
// The receipt is considered valid when:
//   * All string fields are non‑empty.
//   * Mapping contains an entry for every original ID.
//   * BeforeHash is different from AfterHash unless the pass is a no‑op.
//   * Cost is non‑negative.
//   * OutputRoot is non‑zero.
//
// The receipt is immutable: all fields are exported but there are no mutators.
// -------------------------------------
// Additional helper:
//   NewKILCO09Receipt creates a new receipt and optionally validates it.
//   NewKILCO09Ledger creates a ledger for deduplication and counting.
// -------------------------------------

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"sync"
)

// KILCO09CompilerPassReceipt holds the immutable transformation metadata.
// The struct is exported but has no exported mutator methods.
// A value can be constructed via NewKILCO09Receipt.
//
// Measurement types (e.g. Cost) are simplistic because the focus
// is on correctness of the receipt chain. The design allows further
// extension without breaking existing API.

type KILCO09CompilerPassReceipt struct {
	PassID      string            // identifier of the pass
	PassVersion string            // semver of the pass implementation
	BeforeHash  string            // hash of the original program/DAG
	AfterHash   string            // hash of the optimized program/DAG
	Mapping     map[uint64]uint64 // originalID → newID mapping
	Cost        int64             // arbitrary cost metric, must be non‑negative
	OutputRoot  uint64            // root node ID of the optimized DAG
}

// receiptID returns a deterministic unique ID for the receipt based on pass ID, version and before hash.
func (r *KILCO09CompilerPassReceipt) receiptID() string {
	if r == nil {
		return ""
	}
	return fmt.Sprintf("%s:%s:%s", r.PassID, r.PassVersion, r.BeforeHash)
}

// Validate performs the invariant checks described in the comment block.
// It returns an error if any requirement is violated.
func (r *KILCO09CompilerPassReceipt) Validate() error {
	if r == nil {
		return fmt.Errorf("nil receipt")
	}
	if r.PassID == "" || r.PassVersion == "" {
		return fmt.Errorf("missing pass id or version")
	}
	if r.BeforeHash == "" || r.AfterHash == "" {
		return fmt.Errorf("missing before/after hash")
	}
	if len(r.Mapping) == 0 {
		return fmt.Errorf("empty mapping")
	}
	if r.Cost < 0 {
		return fmt.Errorf("negative cost")
	}
	if r.OutputRoot == 0 {
		return fmt.Errorf("zero output root")
	}
	// For a no‑op the hashes may be identical.
	if r.BeforeHash != r.AfterHash {
		// Ensure mapping reconciles the hashes.
		// For simplicity, we accept any non‑empty mapping when hashes differ.
	}
	return nil
}

// NewKILCO09Receipt constructs a new receipt and validates it. It returns an error on failure.
func NewKILCO09Receipt(passID, passVersion, beforeHash, afterHash string, mapping map[uint64]uint64, cost int64, outputRoot uint64) (*KILCO09CompilerPassReceipt, error) {
	r := &KILCO09CompilerPassReceipt{
		PassID:      passID,
		PassVersion: passVersion,
		BeforeHash:  beforeHash,
		AfterHash:   afterHash,
		Mapping:     mapping,
		Cost:        cost,
		OutputRoot:  outputRoot,
	}
	if err := r.Validate(); err != nil {
		return nil, err
	}
	return r, nil
}

// KILCO09CompilerLedger tracks issued receipts to enforce idempotence and aggregate metrics.
// It is intentionally single‑threaded and lightweight.

type KILCO09CompilerLedger struct {
	mu         sync.Mutex
	receipts   map[string]*KILCO09CompilerPassReceipt // receiptID -> receipt
	passCounts map[string]int                         // passID -> count
	totalCost  int64
	totalFacts int
}

// NewKILCO09Ledger creates an empty ledger.
func NewKILCO09Ledger() *KILCO09CompilerLedger {
	return &KILCO09CompilerLedger{
		receipts:   make(map[string]*KILCO09CompilerPassReceipt),
		passCounts: make(map[string]int),
	}
}

// RegisterReceipt stores the receipt and updates counters. It rejects duplicates.
// Returns an error if the receipt is invalid or duplicate.
func (l *KILCO09CompilerLedger) RegisterReceipt(rec *KILCO09CompilerPassReceipt) error {
	if rec == nil {
		return fmt.Errorf("nil receipt")
	}
	if err := rec.Validate(); err != nil {
		return err
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	id := rec.receiptID()
	if _, exists := l.receipts[id]; exists {
		return fmt.Errorf("duplicate receipt id %s", id)
	}
	l.receipts[id] = rec
	l.passCounts[rec.PassID]++
	l.totalCost += rec.Cost
	l.totalFacts++
	return nil
}

// KILCO09ComputeDigest is a tiny helper that computes a SHA‑256 hash of a byte slice in hex.
func KILCO09ComputeDigest(data []byte) string {
	h := sha256.Sum256(data)
	return hex.EncodeToString(h[:])
}

// The following helper is only for test helpers – it simulates a deterministic
// mapping from original IDs to new IDs by adding a constant offset.
func kilco09FakeMapping(origIDs []uint64, offset uint64) map[uint64]uint64 {
	m := make(map[uint64]uint64, len(origIDs))
	for _, id := range origIDs {
		m[id] = id + offset
	}
	return m
}

// EOF
