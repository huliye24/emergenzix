package strategy

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"math"
)

// ResidualResult holds the computed residuals and summary statistics.
// RowIDs is the order of the original data rows.
// Residuals are y - ŷ values.
// MeanSquare is the average of squared residuals.
// Digest is a hex SHA256 digest over binary representation of the residuals.
// If an error occurs, the Result will be zero-valued.
//
// ComputeResiduals validates that the inputs are the same non-empty length, that
// RowIDs contain no duplicate entries, and that all values are finite.
// It then computes the residuals, mean square, and digest.
// No input slices are modified; a new slice is allocated for residuals.
func KILFE21ComputeResiduals(rowIDs []int, targets, predictions []float64) (KILFE21ResidualResult, error) {
	var res KILFE21ResidualResult

	n := len(targets)
	if n == 0 {
		return res, errors.New("zero-length input")
	}
	if len(predictions) != n || len(rowIDs) != n {
		return res, errors.New("mismatched input lengths")
	}
	// check duplicates in rowIDs
	seen := make(map[int]struct{}, n)
	for _, id := range rowIDs {
		if _, ok := seen[id]; ok {
			return res, errors.New("duplicate row ID detected")
		}
		seen[id] = struct{}{}
	}
	// compute residuals and validate finiteness
	residuals := make([]float64, n)
	var sumSquares float64
	for i := 0; i < n; i++ {
		residual := targets[i] - predictions[i]
		if math.IsNaN(residual) || math.IsInf(residual, 0) {
			return res, fmt.Errorf("non-finite residual at index %d", i)
		}
		residuals[i] = residual
		sumSquares += residual * residual
	}
	res = KILFE21ResidualResult{
		RowIDs:     append([]int(nil), rowIDs...),
		Residuals:  residuals,
		MeanSquare: sumSquares / float64(n),
	}
	// compute digest of residuals binary
	buf := make([]byte, 8*n)
	for i, v := range residuals {
		binary.BigEndian.PutUint64(buf[i*8:], math.Float64bits(v))
	}
	sum := sha256.Sum256(buf)
	res.Digest = hex.EncodeToString(sum[:])
	return res, nil
}

// ResidualResult defines the result of a residual computation.
type KILFE21ResidualResult struct {
	RowIDs     []int
	Residuals  []float64
	MeanSquare float64
	Digest     string
}
