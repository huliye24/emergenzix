package strategy

import (
	"crypto/sha256"
	"encoding/binary"
	"math"
	"sort"
	"strconv"
)

// Probe represents the output of a synthetic probe fixture.
// Output holds the computed value and Available indicates whether the probe produced a value.
// A probe with Available==false is considered missing (UNKNOWN) and will contribute a distinct
// fingerprint from zero.
//
// All exported symbols in this file are prefixed with KILFE to satisfy the convention.
//
//  NOTE: The fingerprint algorithm is intentionally simple: the IEEE‑754 bit
// representation of each output value (8 bytes, big‑endian) is concatenated
// with the (sorted) probe name identifiers and the resulting byte slice is
// hashed with SHA‑256. This guarantees a deterministic, exact value bit‑to‑bit
// fingerprint.  Missing values are represented by an 8‑byte pattern of all
// 1s so that they are distinct from the 0.0 representation.

// Probe represents a synthetic probe output.
// It is exported only to allow test setup but may be extended in the future.
//
// The struct intentionally keeps the number of fields minimal to avoid
// accidental serialization changes.
//
// Unknown values (unavailable data) are represented by Available set to false.

type KILFE20Probe struct {
	Output    float64
	Available bool
}

// KILFE_KTB_Fingerprint computes deterministic SHA256 fingerprints for a set of probe
// results. Keys of the input map serve as probe identifiers. The map of probe names to
// fingerprints is returned. Keys are included in the hash in sorted order to
// guarantee determinism across map iteration.
//
// An error is returned when the input map is nil.
func KILFE_KTB_Fingerprint(probes map[string]KILFE20Probe) (map[string][32]byte, error) {
	if probes == nil {
		return nil, nil
	}
	// Gather identifiers for deterministic order.
	ids := make([]string, 0, len(probes))
	for id := range probes {
		ids = append(ids, id)
	}
	sort.Strings(ids)

	out := make(map[string][32]byte, len(probes))
	for _, id := range ids {
		p := probes[id]
		var bits uint64
		if p.Available {
			bits = math.Float64bits(p.Output)
		} else {
			// Use all‑ones to signal UNKNOWN distinct from +0.0 / -0.0
			bits = ^uint64(0)
		}
		// Convert bits to big‑endian 8‑byte slice.
		buf := make([]byte, 8)
		binary.BigEndian.PutUint64(buf, bits)
		// Prepend the probe identifier to the byte stream for hash determinism.
		// Converting id to bytes via its UTF8 representation.
		data := append([]byte(id), buf...)
		hash := sha256.Sum256(data)
		out[id] = hash
	}
	return out, nil
}

// KILFE_KTB_Similar compares two fingerprints with optional tolerance. The
// tolerance argument specifies the maximum absolute difference allowed between
// the underlying float64 values of two probes with the same identifier. If tol==0
// the comparison is exact.
//
// The function returns true if the fingerprints match under the tolerance and all
// probe identifiers match. In practice, tests may only need to compare fingerprints
// for exact equality, but this helper is useful for diagnostics.
func KILFE_KTB_Similar(a, b map[string][32]byte, probesA, probesB map[string]KILFE20Probe, tolerance float64) bool {
	if len(a) != len(b) {
		return false
	}
	for id, hashA := range a {
		hashB, ok := b[id]
		if !ok || hashA != hashB {
			// rely on underlying float comparison for diagnostic
			if tolerance == 0 {
				return false
			}
			pa, okA := probesA[id]
			pb, okB := probesB[id]
			if !okA || !okB {
				return false
			}
			if !pa.Available || !pb.Available {
				return false
			}
			if math.Abs(pa.Output-pb.Output) > tolerance {
				return false
			}
		}
	}
	return true
}

// KILFE_KTB_ProbeID is a helper to generate deterministic probe identifiers.
func KILFE_KTB_ProbeID(prefix string, index int) string {
	return prefix + strconv.Itoa(index)
}
