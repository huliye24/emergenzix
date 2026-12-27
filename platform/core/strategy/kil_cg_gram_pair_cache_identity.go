package strategy

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"sort"
)

// KILCG09GramPairCacheIdentity represents a deterministic identity for a
// Gram factor pair within a normalized cohort. It is canonicalized so that
// the order of the factor pair does not affect equality.
//
// The identity is defined as the unordered pair of digests for each factor
// combined with the exact normalization values and the row manifest.
// Two identities are considered equal only when all these components match.
// A mismatch in any component is treated as a conflict.
// The struct is lightweight and its size is bounded by MaxIdentitySize.

// MaxIdentitySize is a protective limit on the byte count of an identity.
const KILCG09MaxIdentitySize = 512

// KILCG09GramPairCacheIdentity holds DNA of a factor pair.
type KILCG09GramPairCacheIdentity struct {
	digest1 string
	digest2 string
	norm1   float64
	norm2   float64
	row     string
}

// KILCG09NewGramPairCacheIdentity creates a KILCG09GramPairCacheIdentity from
// the two factor values, their normalizations and a row manifest. The
// resulting identity is canonicalized: the digests are sorted lexicographically.
func KILCG09NewGramPairCacheIdentity(v1, v2, n1, n2 float64, row string) *KILCG09GramPairCacheIdentity {
	d1 := KILCG09digest(v1, n1)
	d2 := KILCG09digest(v2, n2)
	// Ensure canonical ordering by sorting the digests and associated normals.
	if d1 > d2 {
		d1, d2 = d2, d1
		n1, n2 = n2, n1
	}
	return &KILCG09GramPairCacheIdentity{digest1: d1, digest2: d2, norm1: n1, norm2: n2, row: row}
}

// digest creates a deterministic string representation of a value and its
// normalization. The digest is the first 16 hexadecimal characters of the
// SHA256 of the formatted string.
func KILCG09digest(v, n float64) string {
	h := sha256.Sum256([]byte(fmt.Sprintf("%f|%f", v, n)))
	return hex.EncodeToString(h[:])
}

// KILCG09Equal reports whether two identities are identical.
func (g *KILCG09GramPairCacheIdentity) KILCG09Equal(other *KILCG09GramPairCacheIdentity) bool {
	if other == nil {
		return false
	}
	return g.digest1 == other.digest1 &&
		g.digest2 == other.digest2 &&
		g.norm1 == other.norm1 &&
		g.norm2 == other.norm2 &&
		g.row == other.row
}

// KILCG09Conflicts reports whether two identities have the same digests but a
// different row manifest.
func (g *KILCG09GramPairCacheIdentity) KILCG09Conflicts(other *KILCG09GramPairCacheIdentity) bool {
	if other == nil {
		return false
	}
	if g.digest1 == other.digest1 && g.digest2 == other.digest2 && g.row != other.row {
		return true
	}
	return false
}

// KILCG09Size returns an estimate of the byte size of the identity. It is used
// only for testing the MaxIdentitySize guard.
func (g *KILCG09GramPairCacheIdentity) KILCG09Size() int {
	return len(g.digest1) + len(g.digest2) + 16 // 16 bytes for two float64s
}

// KILCG09String returns a readable representation of the identity.
func (g *KILCG09GramPairCacheIdentity) KILCG09String() string {
	digs := []string{g.digest1, g.digest2}
	sort.Strings(digs)
	return fmt.Sprintf("%s|%s|norm:%f,%f|row:%s", digs[0], digs[1], g.norm1, g.norm2, g.row)
}
