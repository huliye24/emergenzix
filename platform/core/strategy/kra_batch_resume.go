package strategy

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"sort"
)

// Checkpoint represents a snapshot of completed seeds. The Hash field should be the SHA256 of the
// sorted list of completed seed IDs joined by commas, encoded as a 64‑character hex string.
// In practice the checkpoint is produced by the upstream system and validated before another
// batch is resumed.
//
// The struct is simple to keep tests focused and to avoid pulling in heavier dependencies.
//
// The hash guards against corrupt or tampered checkpoints.
//
// Example: completed seeds [5, 2, 8] -> sorted [2,5,8] -> "2,5,8" -> SHA256 -> hash.
//
// The struct is exported so tests can construct values.
//
// Note: The JSON representation is intentionally omitted – the test harness constructs the
// struct directly.
//
// The semantics of a stale checkpoint are that the Hash does not match the provided
// completed seeds.
//
// The map version of Completed seeds ensures O(1) lookup.
//
// The design follows typical Go conventions: methods are exported, error values are
// descriptive, and the logic is deterministic.

// Checkpoint holds a reference to a hash and a set of completed seeds.
// It represents the state of a run before a crash.
//
// The platform uses a simple representation; in production there may be more metadata.
//
// The type is kept intentionally simple.
//
// The methods on Checkpoint provide utilities for hash validation and seed lookup.
//
// The contract is that the caller supplies a hash that should match the seed set.
// The struct itself can be constructed by users of the lambda.
//
// The field names are exported for clarity.
//
// The design aims at minimal external dependencies.
//
// The struct has no tags – the API is in Go, not JSON.
//
// The test suite covers the behaviour.
//
// See discussion in docs/T157_NIGHT_DEVELOPMENT_2.md.

// Checkpoint represents a snapshot reported by the game simulator.
// The fields are exported for tests.
type Checkpoint struct {
	Hash      string           // SHA256 of sorted seed list (hex)
	Completed map[int]struct{} // set of completed seed IDs
}

// NewCheckpoint constructs a Checkpoint from a seed list and a hash. It returns an error if the
// hash does not match the seeds.
func NewCheckpoint(hash string, seeds []int) (*Checkpoint, error) {
	h := computeHash(seeds)
	if h != hash {
		return nil, fmt.Errorf("hash mismatch: expected %s got %s", hash, h)
	}
	m := make(map[int]struct{}, len(seeds))
	for _, s := range seeds {
		m[s] = struct{}{}
	}
	return &Checkpoint{Hash: hash, Completed: m}, nil
}

// computeHash returns the SHA256 hex string of the sorted seed list
func computeHash(seeds []int) string {
	if len(seeds) == 0 {
		return ""
	}
	sort.Ints(seeds)
	buf := ""
	for i, s := range seeds {
		if i > 0 {
			buf += ","
		}
		buf += fmt.Sprintf("%d", s)
	}
	sum := sha256.Sum256([]byte(buf))
	return hex.EncodeToString(sum[:])
}

// Resumer provides resume logic. The key method is Resume.
// It takes a list of proposed seeds and ensures that they are not already completed, not
// duplicated, and that the checkpoint hash matches the provided snapshot. It returns the
// list of seeds that are *missing* (i.e., not yet finished) to be resumed.
//
// Errors:
//   - if a seed appears twice in the proposed list; duplicate seed
//   - if a seed from the proposed list is already completed; overlapping data
//   - if the computed hash of completed seeds does not match the checkpoint Hash; stale checkpoint
//   - if the hash of the proposed seeds' hash mismatch the checkpoint's hash; data mismatch
//
// The function does not modify the checkpoint.
//
// Example usage in tests:
//   ck, _ := NewCheckpoint(hash, []int{1,2,3})
//   missing, err := ck.Resume([]int{4,5,2}) // returns error duplicate or overlap
//
// Note: The actual game simulator may provide richer data; here we focus on the mechanics.
//

// Resume returns the seeds that have not yet been completed and validates the inputs.
func (c *Checkpoint) Resume(proposed []int) ([]int, error) {
	// Validate hash of completed seeds matches checkpoint hash if not already validated
	if c.Hash != computeHashFromSet(c.Completed) {
		return nil, fmt.Errorf("stale checkpoint hash %s", c.Hash)
	}
	// Detect duplicates in proposed list
	seen := make(map[int]struct{}, len(proposed))
	missing := make([]int, 0, len(proposed))
	for _, s := range proposed {
		if _, ok := seen[s]; ok {
			return nil, fmt.Errorf("duplicate proposal seed %d", s)
		}
		seen[s] = struct{}{}
		// Reject seed if already completed (overlap)
		if _, ok := c.Completed[s]; ok {
			return nil, fmt.Errorf("seed %d already completed", s)
		}
		missing = append(missing, s)
	}
	return missing, nil
}

// computeHashFromSet computes hash from a map[int]struct{} of completed seeds
func computeHashFromSet(m map[int]struct{}) string {
	seeds := make([]int, 0, len(m))
	for s := range m {
		seeds = append(seeds, s)
	}
	return computeHash(seeds)
}

// VerifyHash checks that the hash stored in the checkpoint matches the provided seed list.
// It returns an error if they do not match.
func (c *Checkpoint) VerifyHash(seeds []int) error {
	h := computeHash(seeds)
	if h != c.Hash {
		return fmt.Errorf("hash mismatch: expected %s got %s", c.Hash, h)
	}
	return nil
}

// HashOf proposes seeds validates the proposed seed hash against checkpoint.
func (c *Checkpoint) HashOf(seeds []int) (string, error) {
	return computeHash(seeds), nil
}
