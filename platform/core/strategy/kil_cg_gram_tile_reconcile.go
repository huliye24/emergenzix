package strategy

import (
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"math"
)

// Tile represents a single tile receipt.
// Plan identifies the computation plan; all tiles in a reconciliation must share the same plan.
// Row and Col are zero‑indexed matrix coordinates.
// Value is the reconstructed value for that tile.
// For symmetric reconstruction, Tile may be supplied for either (i,j) or (j,i).
// Duplicate tile receipts with identical value are idempotent; differing values are conflicts.
// Diagonals must equal 1.0 – this enforces a centered correlation structure.
// All tiles covering a full square matrix must be supplied.
// Zero values are allowed for off‑diagonal entries, but must be complete.
// The function CreateMatrix returns the fully assembled symmetric matrix and a digest.
// An error is returned for any consistency violation.
// The function is deterministic and stateless.

// Tile describes a requested tile.
type KILCG08Tile struct {
	Plan  int
	Row   int
	Col   int
	Value float64
}

// Matrix holds the reconstructed symmetric matrix.
// Size is the dimension (N for NxN). Data is a slice of row slices.
// Digest is a hex string of the SHA256 of the packed binary representation.
// The packed format is row‑major order of float64 values.
// Note: The digest is deterministic for a given tile set.
// This type is exported so tests can inspect contents.
//
// The matrix is immutable for consumers – slices are not modified after construction.

type KILCG08Matrix struct {
	Size   int
	Data   [][]float64
	Digest string
}

// Errors returned by Reconcile.
var (
	KILCG08ErrDifferentPlan     = errors.New("tiles have different plans")
	KILCG08ErrDuplicateConflict = errors.New("duplicate tile with conflicting value")
	KILCG08ErrMissingTile       = errors.New("missing tile in matrix")
	KILCG08ErrDiagonalInvalid   = errors.New("diagonal elements not equal to 1.0")
)

// ReconcileTiles assembles a full symmetric matrix from tile receipts.
// It validates that all tiles belong to the same plan, that the matrix is fully
// covered, that symmetric pairs agree, and that diagonal elements are exactly 1.0.
// Duplicate tile receipts with the same value are accepted (idempotent). A
// duplicate with a different value results in ErrDuplicateConflict.
// Missing tiles result in ErrMissingTile. The function returns a Matrix
// containing the assembled data and a deterministic digest.
func KILCG08ReconcileTiles(tiles []KILCG08Tile) (*KILCG08Matrix, error) {
	if len(tiles) == 0 {
		return nil, fmt.Errorf("no tiles provided")
	}

	// Determine size and validate plan consistency
	plan := tiles[0].Plan
	maxIdx := -1
	for _, t := range tiles {
		if t.Plan != plan {
			return nil, KILCG08ErrDifferentPlan
		}
		if t.Row < 0 || t.Col < 0 {
			return nil, fmt.Errorf("negative row or col: %d,%d", t.Row, t.Col)
		}
		if t.Row > maxIdx {
			maxIdx = t.Row
		}
		if t.Col > maxIdx {
			maxIdx = t.Col
		}
	}
	size := maxIdx + 1

	// Create empty matrix data slices
	data := make([][]float64, size)
	for i := range data {
		data[i] = make([]float64, size)
	}

	// Map for detecting duplicate tiles by canonical coordinates (min, max)
	dupMap := make(map[string]float64)

	// Presence map to ensure all tiles are supplied (exact orientation requirement)
	presence := make([][]bool, size)
	for i := range presence {
		presence[i] = make([]bool, size)
	}

	// Process tiles for duplicates, presence, and plan consistency
	for _, t := range tiles {
		// Canonical key for symmetric comparison
		r, c := t.Row, t.Col
		keyR, keyC := r, c
		if r > c {
			keyR, keyC = c, r
		}
		key := fmt.Sprintf("%d,%d", keyR, keyC)

		if existing, ok := dupMap[key]; ok {
			if existing != t.Value {
				return nil, KILCG08ErrDuplicateConflict
			}
			// duplicate idempotent; still record exact orientation presence
			presence[r][c] = true
			continue
		}
		dupMap[key] = t.Value

		// Mark presence for the provided orientation only
		presence[r][c] = true
	}

	// Ensure all tiles are supplied (no missing orientations)
	for i := 0; i < size; i++ {
		for j := 0; j < size; j++ {
			if !presence[i][j] {
				return nil, KILCG08ErrMissingTile
			}
		}
	}

	// Populate matrix
	for _, t := range tiles {
		r, c := t.Row, t.Col
		val := t.Value
		data[r][c] = val
		data[c][r] = val
	}

	// Check diagonal values
	for i := 0; i < size; i++ {
		if data[i][i] != 1.0 {
			return nil, KILCG08ErrDiagonalInvalid
		}
	}

	// Compute deterministic digest
	buf := make([]byte, 0, size*size*8)
	for i := 0; i < size; i++ {
		for j := 0; j < size; j++ {
			bits := math.Float64bits(data[i][j])
			b := make([]byte, 8)
			binary.BigEndian.PutUint64(b, bits)
			buf = append(buf, b...)
		}
	}
	hash := sha256.Sum256(buf)
	digest := fmt.Sprintf("%x", hash[:])

	return &KILCG08Matrix{Size: size, Data: data, Digest: digest}, nil
}
