package strategy

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
)

// Special token IDs used in the numeric observation representation.
const (
	KILRL11PAD  = -1
	KILRL11MASK = -2
)

// Observation encodes a fixed‑shape numeric representation suitable for toy
// reinforcement‑learning policy networks. It does not perform inference or
// learning; it only provides deterministic encoding of a token prefix and
// bounded context.
//
// The encoded shape is:
//   [prefixIds..., stack..., pool...] and a parallel mask for the prefix.
// The component lengths are fixed at construction time based on the provided
// maxima.
//
// The struct is immutable except for the mask which is only used for
// production (affecting tests via equality). All slices returned are
// copies; callers cannot mutate internal state.
//
// The design intentionally rejects any token not in the vocabulary, any
// length exceeding the configured limits, and treats null or empty values
// as explicit PAD.
//
// The SchemaHash method returns a deterministic SHA‑256 hex string capturing
// the vocabulary and token order. A change to the vocab or order changes
// the hash, enabling tests to detect schema drift.

type KILRL11Observation struct {
	prefixIDs []int
	stack     []int
	pool      []int
	mask      []int
	// cached hash of the schema for quick comparison
	schemaHash string
}

// NewObservation creates a validated Observation. Tokens must be present in
// vocab; lengths are capped to maxPrefix, maxStack and maxPool respectively.
// Any excess tokens are rejected. The prefix is padded with PAD and has a
// parallel mask of 1 for real tokens and 0 for padding.
func KILRL11NewObservation(tokens []string, stack, pool []int, vocab []string, maxPrefix, maxStack, maxPool int) (*KILRL11Observation, error) {
	if len(tokens) > maxPrefix {
		return nil, fmt.Errorf("prefix length %d exceeds maximum %d", len(tokens), maxPrefix)
	}
	if len(stack) > maxStack {
		return nil, fmt.Errorf("stack length %d exceeds maximum %d", len(stack), maxStack)
	}
	if len(pool) > maxPool {
		return nil, fmt.Errorf("pool length %d exceeds maximum %d", len(pool), maxPool)
	}
	// Build vocab map for fast lookup
	vMap := make(map[string]int, len(vocab))
	for i, t := range vocab {
		if _, exists := vMap[t]; exists {
			return nil, fmt.Errorf("duplicate vocabulary entry %q", t)
		}
		vMap[t] = i
	}
	// Encode tokens
	pref := make([]int, maxPrefix)
	mask := make([]int, maxPrefix)
	for i := range pref {
		pref[i] = KILRL11PAD
		mask[i] = 0
	}
	for i, tok := range tokens {
		id, ok := vMap[tok]
		if !ok {
			return nil, fmt.Errorf("token %q not in vocabulary", tok)
		}
		pref[i] = id
		mask[i] = 1
	}

	// Copy stack and pool with bounds
	st := make([]int, len(stack))
	copy(st, stack)
	pl := make([]int, len(pool))
	copy(pl, pool)

	// Compute schema hash based on vocab order and tokens
	h := KILRL11computeSchemaHash(vocab)

	return &KILRL11Observation{prefixIDs: pref, mask: mask, stack: st, pool: pl, schemaHash: h}, nil
}

// computeSchemaHash returns a SHA256 hash of the concatenated vocabulary order.
func KILRL11computeSchemaHash(vocab []string) string {
	h := sha256.New()
	// simple deterministic string: tokens joined by comma
	h.Write([]byte(strings.Join(vocab, ",")))
	return hex.EncodeToString(h.Sum(nil))
}

// PrefixIDs returns a copy of the prefix ID slice.
func (o *KILRL11Observation) PrefixIDs() []int {
	out := make([]int, len(o.prefixIDs))
	copy(out, o.prefixIDs)
	return out
}

// Mask returns a copy of the mask slice.
func (o *KILRL11Observation) Mask() []int {
	out := make([]int, len(o.mask))
	copy(out, o.mask)
	return out
}

// Stack returns a copy of the stack slice.
func (o *KILRL11Observation) Stack() []int {
	out := make([]int, len(o.stack))
	copy(out, o.stack)
	return out
}

// Pool returns a copy of the pool slice.
func (o *KILRL11Observation) Pool() []int {
	out := make([]int, len(o.pool))
	copy(out, o.pool)
	return out
}

// SchemaHash returns the precomputed SHA256 hash representing the vocab order.
func (o *KILRL11Observation) SchemaHash() string { return o.schemaHash }

// ContextKey produces a deterministic digest of the stack and pool context.
func (o *KILRL11Observation) ContextKey() string {
	h := sha256.New()
	// encode lengths and values to avoid collisions
	h.Write([]byte("STACK:"))
	for _, v := range o.stack {
		h.Write([]byte(fmt.Sprintf("%d,", v)))
	}
	h.Write([]byte("POOL:"))
	for _, v := range o.pool {
		h.Write([]byte(fmt.Sprintf("%d,", v)))
	}
	return hex.EncodeToString(h.Sum(nil))
}

// Validate verifies that the observation's internal state matches constraints.
func (o *KILRL11Observation) Validate() error {
	if len(o.prefixIDs) == 0 || len(o.mask) == 0 {
		return errors.New("prefix not initialized")
	}
	if len(o.prefixIDs) != len(o.mask) {
		return errors.New("prefix and mask length mismatch")
	}
	for i, v := range o.prefixIDs {
		if v != KILRL11PAD && v < 0 {
			// token IDs should be non-negative
			return fmt.Errorf("invalid token id %d at position %d", v, i)
		}
	}
	return nil
}

// Frozen snapshot of the observation used for replay tests.
func (o *KILRL11Observation) Freeze() KILRL11FrozenObservation {
	return KILRL11FrozenObservation{
		Prefix:  o.PrefixIDs(),
		Stack:   o.Stack(),
		Pool:    o.Pool(),
		Mask:    o.Mask(),
		Schema:  o.SchemaHash(),
		Context: o.ContextKey(),
	}
}

// FrozenObservation represents an immutable snapshot useful for replay.
// It contains copies of all slices and precomputed hashes.
type KILRL11FrozenObservation struct {
	Prefix  []int
	Stack   []int
	Pool    []int
	Mask    []int
	Schema  string
	Context string
}

// Equal compares two FrozenObservation instances.
func (f KILRL11FrozenObservation) Equal(other KILRL11FrozenObservation) bool {
	if f.Schema != other.Schema || f.Context != other.Context {
		return false
	}
	if !KILRL11intSlicesEqual(f.Prefix, other.Prefix) {
		return false
	}
	if !KILRL11intSlicesEqual(f.Stack, other.Stack) {
		return false
	}
	if !KILRL11intSlicesEqual(f.Pool, other.Pool) {
		return false
	}
	if !KILRL11intSlicesEqual(f.Mask, other.Mask) {
		return false
	}
	return true
}

func KILRL11intSlicesEqual(a, b []int) bool {
	if len(a) != len(b) {
		return false
	}
	for i, v := range a {
		if v != b[i] {
			return false
		}
	}
	return true
}
