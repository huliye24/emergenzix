// KILCG05 provides bounded, immutable packed triangular storage and safe index
// mapping for symmetric correlation Gram matrices. It is an offline KIL
// numerical research primitive: it performs no filesystem, network, clock,
// market, account or model access and keeps no package-level cache or mutable
// global state.
//
// Packed convention: the upper triangle including the diagonal is stored in
// row-major order. For a matrix of size n, a slot (row, col) with row <= col
// lives at
//
//	row*n - row*(row-1)/2 + (col-row)
//
// Accessors accept either (row, col) or (col, row), because the stored matrix
// is symmetric. KILCG05PackedIndex documents the same mapping explicitly.
//
// Normalization identity: a matrix is only meaningful relative to the declared
// normalization convention and cohort. KILCG05NormalizationCenteredUnitL2 means
// each column was centered to mean zero and scaled to unit L2 norm (so the
// Gram matrix is a correlation matrix). KILCG05NormalizationStandardizedPopulation
// means each column was centered and divided by the population standard
// deviation (unit population variance). The two conventions are never silently
// mixed: every matrix stores exactly one convention and the stable digest binds
// it.
package strategy

import (
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"hash"
	"math"
	"strings"
)

const (
	// KILCG05MaxFactors bounds the dimension of a packed Gram matrix before any
	// allocation. At the cap the packed triangle holds 2048*2049/2 = 2,098,176
	// float64 values (about 16 MiB on a 64-bit platform).
	KILCG05MaxFactors = 2048

	// KILCG05DiagonalTolerance is the absolute tolerance used to require a
	// correlation Gram diagonal entry to be 1.0.
	KILCG05DiagonalTolerance = 1e-9

	// KILCG05SymmetryTolerance is the relative tolerance used to compare
	// A[i][j] with A[j][i].
	KILCG05SymmetryTolerance = 1e-9

	// KILCG05CorrelationTolerance is the absolute tolerance used to require
	// correlation entries to lie in [-1, 1]. It is deliberately looser than
	// the diagonal tolerance so a slightly-off diagonal is diagnosed as a
	// diagonal violation rather than only as a range violation.
	KILCG05CorrelationTolerance = 1e-8
)

var (
	KILCG05ErrInvalidSize  = errors.New("KILCG05: invalid matrix size")
	KILCG05ErrSizeOverflow = errors.New("KILCG05: packed size overflow")
	KILCG05ErrSizeCap      = errors.New("KILCG05: matrix size exceeds cap")
	KILCG05ErrIndex        = errors.New("KILCG05: index out of range")
	KILCG05ErrMetadata     = errors.New("KILCG05: invalid cohort/factor/normalization metadata")
	KILCG05ErrRagged       = errors.New("KILCG05: ragged matrix")
	KILCG05ErrNonFinite    = errors.New("KILCG05: non-finite matrix value")
	KILCG05ErrAsymmetric   = errors.New("KILCG05: matrix is not symmetric")
	KILCG05ErrDiagonal     = errors.New("KILCG05: diagonal entry is not within tolerance of 1")
	KILCG05ErrCorrelation  = errors.New("KILCG05: entry is outside correlation range")
	KILCG05ErrNilReceiver  = errors.New("KILCG05: nil packed Gram receiver")
)

// KILCG05Normalization identifies the documented normalization convention of
// a packed correlation Gram matrix. Mixing conventions is never implicit.
type KILCG05Normalization uint8

const (
	// KILCG05NormalizationUnspecified is the zero value and is always rejected.
	KILCG05NormalizationUnspecified KILCG05Normalization = iota
	// KILCG05NormalizationCenteredUnitL2 means columns were centered to zero
	// mean and scaled to unit L2 norm.
	KILCG05NormalizationCenteredUnitL2
	// KILCG05NormalizationStandardizedPopulation means columns were centered
	// and divided by the population standard deviation.
	KILCG05NormalizationStandardizedPopulation
)

// KILCG05NormalizationValid reports whether n is a supported convention.
func KILCG05NormalizationValid(n KILCG05Normalization) bool {
	return n == KILCG05NormalizationCenteredUnitL2 || n == KILCG05NormalizationStandardizedPopulation
}

// KILCG05NormalizationLabel returns a stable label for the convention.
func KILCG05NormalizationLabel(n KILCG05Normalization) string {
	switch n {
	case KILCG05NormalizationCenteredUnitL2:
		return "centered-unit-l2"
	case KILCG05NormalizationStandardizedPopulation:
		return "standardized-population"
	default:
		return "unspecified"
	}
}

// KILCG05PackedSize validates n and returns n*(n+1)/2 before any allocation.
// It checks the multiplication for overflow before comparing against the
// dimensional cap, so oversized or overflow-inducing dimensions are rejected
// without arithmetic wrap-around.
func KILCG05PackedSize(n int) (int, error) {
	if n < 0 {
		return 0, KILCG05ErrInvalidSize
	}
	const maxInt = int(^uint(0) >> 1)
	// Guard n+1 before using it as a divisor; n == maxInt would otherwise wrap.
	if n == maxInt || (n > 0 && n > maxInt/(n+1)) {
		return 0, KILCG05ErrSizeOverflow
	}
	if n > KILCG05MaxFactors {
		return 0, KILCG05ErrSizeCap
	}
	return n * (n + 1) / 2, nil
}

// KILCG05PackedIndex maps a symmetric matrix coordinate to the row-major upper
// triangular packed slot. row and col must both be in [0, n); row > col is
// accepted and swapped because the stored matrix is symmetric. The function
// uses the same overflow-safe dimension checks as the constructor.
func KILCG05PackedIndex(n, row, col int) (int, error) {
	if n < 0 {
		return 0, KILCG05ErrInvalidSize
	}
	if n > KILCG05MaxFactors {
		return 0, KILCG05ErrSizeCap
	}
	if row < 0 || row >= n || col < 0 || col >= n {
		return 0, KILCG05ErrIndex
	}
	if row > col {
		row, col = col, row
	}
	// The dimension is bounded by KILCG05MaxFactors here, so the index
	// arithmetic cannot overflow int on supported 32/64-bit platforms.
	return row*n - row*(row-1)/2 + (col - row), nil
}

// KILCG05PackedGram is an immutable packed symmetric correlation Gram matrix.
// Its fields are unexported; every accessor returns a copy of caller-visible
// slices, so callers cannot mutate the stored values or metadata through an
// alias. The zero value is not usable; construct with KILCG05NewPackedGram.
type KILCG05PackedGram struct {
	factorIDs     []string
	cohortID      string
	normalization KILCG05Normalization
	n             int
	packed        []float64
	digest        [32]byte
}

// KILCG05WriteString writes a length-prefixed string into h using a canonical
// little-endian encoding. It is shared only by the KILCG05 digest helpers.
func KILCG05WriteString(h hash.Hash, s string) {
	var buf [8]byte
	binary.LittleEndian.PutUint64(buf[:], uint64(len(s)))
	_, _ = h.Write(buf[:])
	_, _ = h.Write([]byte(s))
}

// KILCG05WriteFloat writes the IEEE-754 bits of v in little-endian order.
func KILCG05WriteFloat(h hash.Hash, v float64) {
	var buf [8]byte
	binary.LittleEndian.PutUint64(buf[:], math.Float64bits(v))
	_, _ = h.Write(buf[:])
}

// KILCG05ComputeDigest computes the stable digest of a packed Gram matrix.
// The canonical preimage is
//
//	"KILCG05\x00v1\x00" || uint64le(n) || byte(normalization) ||
//	lenPrefixed(cohortID) || lenPrefixed(factorIDs...) ||
//	ieee754le(packed...)
//
// The digest binds factor order, cohort identity, normalization convention and
// every packed value. It is deterministic and independent of maps or iteration
// order.
func KILCG05ComputeDigest(factorIDs []string, cohortID string, normalization KILCG05Normalization, n int, packed []float64) [32]byte {
	h := sha256.New()
	_, _ = h.Write([]byte("KILCG05\x00v1\x00"))
	var buf [8]byte
	binary.LittleEndian.PutUint64(buf[:], uint64(n))
	_, _ = h.Write(buf[:])
	_, _ = h.Write([]byte{byte(normalization)})
	KILCG05WriteString(h, cohortID)
	for _, id := range factorIDs {
		KILCG05WriteString(h, id)
	}
	for _, v := range packed {
		KILCG05WriteFloat(h, v)
	}
	var out [32]byte
	copy(out[:], h.Sum(nil))
	return out
}

// KILCG05NewPackedGram validates a full symmetric correlation Gram matrix and
// packs its upper triangle. The factor order supplied by the caller is the
// canonical order; it is never sorted or silently rewritten. factorIDs must be
// non-empty strings with no duplicates, cohortID must be non-blank, and the
// normalization convention must be explicit. full must be an n x n finite
// symmetric matrix with diagonal entries within KILCG05DiagonalTolerance of 1
// and off-diagonal entries in [-1, 1] within KILCG05CorrelationTolerance.
// Inputs are copied; the caller may mutate them after return without changing
// the stored matrix.
func KILCG05NewPackedGram(factorIDs []string, cohortID string, normalization KILCG05Normalization, full [][]float64) (*KILCG05PackedGram, error) {
	if !KILCG05NormalizationValid(normalization) {
		return nil, fmt.Errorf("%w: normalization=%s", KILCG05ErrMetadata, KILCG05NormalizationLabel(normalization))
	}
	if strings.TrimSpace(cohortID) == "" {
		return nil, fmt.Errorf("%w: empty cohort identity", KILCG05ErrMetadata)
	}
	n := len(factorIDs)
	count, err := KILCG05PackedSize(n)
	if err != nil {
		return nil, err
	}
	if len(full) != n {
		return nil, fmt.Errorf("%w: rows=%d factors=%d", KILCG05ErrRagged, len(full), n)
	}

	ids := make([]string, n)
	seen := make(map[string]struct{}, n)
	for i, id := range factorIDs {
		if strings.TrimSpace(id) == "" {
			return nil, fmt.Errorf("%w: empty factor id at %d", KILCG05ErrMetadata, i)
		}
		if _, dup := seen[id]; dup {
			return nil, fmt.Errorf("%w: duplicate factor id %q", KILCG05ErrMetadata, id)
		}
		seen[id] = struct{}{}
		ids[i] = id
	}

	for i := 0; i < n; i++ {
		if len(full[i]) != n {
			return nil, fmt.Errorf("%w: row=%d cols=%d want=%d", KILCG05ErrRagged, i, len(full[i]), n)
		}
		for j := 0; j < n; j++ {
			v := full[i][j]
			if math.IsNaN(v) || math.IsInf(v, 0) {
				return nil, fmt.Errorf("%w: entry[%d][%d]", KILCG05ErrNonFinite, i, j)
			}
			if math.Abs(v) > 1+KILCG05CorrelationTolerance {
				return nil, fmt.Errorf("%w: entry[%d][%d]=%g", KILCG05ErrCorrelation, i, j, v)
			}
		}
		if math.Abs(full[i][i]-1) > KILCG05DiagonalTolerance {
			return nil, fmt.Errorf("%w: diagonal[%d]=%g", KILCG05ErrDiagonal, i, full[i][i])
		}
	}

	for i := 0; i < n; i++ {
		for j := i + 1; j < n; j++ {
			diff := math.Abs(full[i][j] - full[j][i])
			scale := 1 + math.Max(math.Abs(full[i][j]), math.Abs(full[j][i]))
			if diff > KILCG05SymmetryTolerance*scale {
				return nil, fmt.Errorf("%w: entry[%d][%d]=%g entry[%d][%d]=%g",
					KILCG05ErrAsymmetric, i, j, full[i][j], j, i, full[j][i])
			}
		}
	}

	packed := make([]float64, count)
	for i := 0; i < n; i++ {
		for j := i; j < n; j++ {
			idx, err := KILCG05PackedIndex(n, i, j)
			if err != nil {
				return nil, err
			}
			packed[idx] = full[i][j]
		}
	}

	out := &KILCG05PackedGram{
		factorIDs:     ids,
		cohortID:      cohortID,
		normalization: normalization,
		n:             n,
		packed:        packed,
	}
	out.digest = KILCG05ComputeDigest(out.factorIDs, out.cohortID, out.normalization, out.n, out.packed)
	return out, nil
}

// KILCG05FactorIDs returns a copy of the canonical factor order.
func (g *KILCG05PackedGram) KILCG05FactorIDs() []string {
	if g == nil {
		return nil
	}
	return append([]string(nil), g.factorIDs...)
}

// KILCG05CohortID returns the cohort identity bound into the matrix.
func (g *KILCG05PackedGram) KILCG05CohortID() string {
	if g == nil {
		return ""
	}
	return g.cohortID
}

// KILCG05Normalization returns the declared normalization convention.
func (g *KILCG05PackedGram) KILCG05Normalization() KILCG05Normalization {
	if g == nil {
		return KILCG05NormalizationUnspecified
	}
	return g.normalization
}

// KILCG05Len returns the matrix dimension n.
func (g *KILCG05PackedGram) KILCG05Len() int {
	if g == nil {
		return 0
	}
	return g.n
}

// KILCG05Packed returns a copy of the packed upper-triangular values.
func (g *KILCG05PackedGram) KILCG05Packed() []float64 {
	if g == nil {
		return nil
	}
	return append([]float64(nil), g.packed...)
}

// KILCG05Digest returns the stable digest of metadata and packed values.
func (g *KILCG05PackedGram) KILCG05Digest() [32]byte {
	if g == nil {
		return [32]byte{}
	}
	return g.digest
}

// KILCG05At returns the symmetric matrix entry at (row, col). Both (row, col)
// and (col, row) map to the same packed slot. Out-of-range indices are errors.
func (g *KILCG05PackedGram) KILCG05At(row, col int) (float64, error) {
	if g == nil {
		return 0, KILCG05ErrNilReceiver
	}
	idx, err := KILCG05PackedIndex(g.n, row, col)
	if err != nil {
		return 0, err
	}
	return g.packed[idx], nil
}

// KILCG05Full reconstructs a fresh full symmetric n x n matrix from the packed
// storage. The returned rows are independent copies.
func (g *KILCG05PackedGram) KILCG05Full() ([][]float64, error) {
	if g == nil {
		return nil, KILCG05ErrNilReceiver
	}
	full := make([][]float64, g.n)
	for i := range full {
		full[i] = make([]float64, g.n)
	}
	for i := 0; i < g.n; i++ {
		for j := 0; j < g.n; j++ {
			idx, err := KILCG05PackedIndex(g.n, i, j)
			if err != nil {
				return nil, err
			}
			full[i][j] = g.packed[idx]
		}
	}
	return full, nil
}
