package strategy

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"math/bits"
	"sort"
)

// SeedRange represents a contiguous inclusive range of seeds.
// For example: Start=1, End=100 means seeds 1..100.
type SeedRange struct {
	Start uint64
	End   uint64
}

// ValidateSeedRanges verifies that a list of SeedRange values form a
// contiguous, non‑overlapping sequence covering the full range 1..max.
// It returns an error if any of the following conditions are met:
//   - An individual range has Start > End.
//   - Ranges are not sorted by Start.
//   - Consecutive ranges have gaps or overlaps.
//   - Duplicate ranges exist.
//   - The union of ranges does not start at 1.
//   - max (the largest End) is 0.
//
// The caller may supply max explicitly; if max is 0, the largest End
// value in the slice is considered.
func ValidateSeedRanges(ranges []SeedRange, max uint64) error {
	if len(ranges) == 0 {
		return fmt.Errorf("no seed ranges provided")
	}
	// Copy and sort to avoid modifying caller slice.
	sorted := make([]SeedRange, len(ranges))
	copy(sorted, ranges)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].Start < sorted[j].Start })

	// Validate individual ranges.
	for i, r := range sorted {
		if r.Start == 0 || r.End == 0 {
			return fmt.Errorf("range %d has zero value: %+v", i, r)
		}
		if r.Start > r.End {
			return fmt.Errorf("range %d start > end: %+v", i, r)
		}
	}

	// Validate contiguity and no overlaps.
	expected := uint64(1)
	for i, r := range sorted {
		if r.Start != expected {
			return fmt.Errorf("gap or duplicate at range %d: expected start %d, got %d", i, expected, r.Start)
		}
		expected = r.End + 1
	}

	// Determine max.
	if max == 0 {
		max = sorted[len(sorted)-1].End
	}
	if max != sorted[len(sorted)-1].End {
		return fmt.Errorf("provided max %d does not match last range end %d", max, sorted[len(sorted)-1].End)
	}

	return nil
}

// SeedShardHashManifest returns a mapping from shard index (starting at 1)
// to a SHA256 hash of the string representation of the corresponding
// SeedRange. The input slice must be sorted and validated beforehand.
func SeedShardHashManifest(ranges []SeedRange) (map[int]string, error) {
	if err := ValidateSeedRanges(ranges, 0); err != nil {
		return nil, err
	}
	manifest := make(map[int]string, len(ranges))
	for i, r := range ranges {
		h := sha256.Sum256([]byte(fmt.Sprintf("%d-%d", r.Start, r.End)))
		manifest[i+1] = hex.EncodeToString(h[:])
	}
	return manifest, nil
}

// BuildSeedShardsFromStartCount constructs a contiguous list of seed ranges
// split into "count" shards starting at seed "start" up to "end" inclusive.
// Validation ensures that the count is non‑zero, start >=1, end >= start, and
// that count is not greater than the number of seeds from start to end.
// The last shard may be smaller if the range does not divide evenly.
func BuildSeedShardsFromStartCount(start, end uint64, count uint64) ([]SeedRange, error) {
	if count == 0 {
		return nil, fmt.Errorf("count must be > 0")
	}
	if start < 1 {
		return nil, fmt.Errorf("start seed must be >= 1")
	}
	if end < start {
		return nil, fmt.Errorf("end seed must be >= start")
	}

	// total seeds in the range
	total := end - start + 1
	if count > total {
		return nil, fmt.Errorf("count (%d) exceeds total seeds (%d)", count, total)
	}

	base := total / count
	remainder := total % count

	ranges := []SeedRange{}
	current := start
	for i := uint64(0); i < count; i++ {
		sz := base
		if i < remainder {
			sz++
		}
		// Compute end of this shard safely
		endVal, carry := bits.Add64(current, sz-1, 0)
		if carry != 0 {
			return nil, fmt.Errorf("overflow when calculating shard %d end", i+1)
		}
		r := SeedRange{Start: current, End: endVal}
		ranges = append(ranges, r)
		// Advance current safely
		next, carry := bits.Add64(endVal, 1, 0)
		if carry != 0 {
			// If we are at the last shard this overflow is acceptable only if endVal==end
			if i+1 != count {
				return nil, fmt.Errorf("overflow when advancing to next shard after shard %d", i+1)
			}
		}
		current = next
	}
	return ranges, nil
}
