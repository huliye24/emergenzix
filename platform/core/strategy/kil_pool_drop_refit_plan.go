package strategy

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"math"
)

// KILPool represents a simple factor pool used for demonstration purposes.
// Gram is a square symmetric matrix of factor interactions.
// Target is a vector of desired outcomes per factor.
// Weights are the current factor weights.
// IDs are optional human‑readable identifiers for each factor, must be unique if present.
// Hash is a deterministic identifier derived from Gram, Target and Weights.
//
// The design intentionally follows the constraints outlined in T900.719: immutable
// reduced Gram, target and canonical refit plan.
// All operations return new objects without mutating the receiver.

type KILAP05KILPool struct {
	Gram    [][]float64
	Target  []float64
	Weights []float64
	IDs     []string
	Hash    string
}

// NewKILPool constructs a KILPool from provided data. It validates the
// dimensions and uniqueness of IDs, computing a deterministic hash. The
// function returns an error if validation fails.
func KILAP05NewKILPool(gram [][]float64, target []float64, weights []float64, ids []string) (*KILAP05KILPool, error) {
	n := len(gram)
	if n == 0 {
		return nil, errors.New("empty gram matrix")
	}
	for i, row := range gram {
		if len(row) != n {
			return nil, fmt.Errorf("non‑square gram matrix: row %d has length %d", i, len(row))
		}
	}
	if len(target) != n {
		return nil, fmt.Errorf("target length %d does not match gram dimension %d", len(target), n)
	}
	if len(weights) != n {
		return nil, fmt.Errorf("weights length %d does not match gram dimension %d", len(weights), n)
	}
	if len(ids) != 0 && len(ids) != n {
		return nil, fmt.Errorf("IDs length %d does not match gram dimension %d", len(ids), n)
	}

	if len(ids) > 0 { // check uniqueness
		seen := make(map[string]struct{}, len(ids))
		for _, id := range ids {
			if _, ok := seen[id]; ok {
				return nil, fmt.Errorf("duplicate ID %s", id)
			}
			seen[id] = struct{}{}
		}
	}

	h := KILAP05computePoolHash(gram, target, weights)
	return &KILAP05KILPool{Gram: gram, Target: target, Weights: weights, IDs: ids, Hash: h}, nil
}

// computePoolHash produces a deterministic hexadecimal hash of the Gram, Target
// and Weights slices. The implementation is simple and adequate for unit tests.
func KILAP05computePoolHash(gram [][]float64, target, weights []float64) string {
	data := ""
	for _, row := range gram {
		for _, v := range row {
			data += fmt.Sprintf("%f", v)
		}
	}
	for _, v := range target {
		data += fmt.Sprintf("%f", v)
	}
	for _, v := range weights {
		data += fmt.Sprintf("%f", v)
	}
	sum := sha256.Sum256([]byte(data))
	return hex.EncodeToString(sum[:])
}

// DropRefit removes the factor at the supplied index from the pool and
// recomputes the optimal weights for the remaining factors. The operation
// is pure: the original pool is not mutated.
func (p *KILAP05KILPool) DropRefit(index int) (*KILAP05KILPool, error) {
	n := len(p.Gram)
	if index < 0 || index >= n {
		return nil, fmt.Errorf("index %d out of range for pool of size %d", index, n)
	}
	if n <= 1 {
		return nil, errors.New("cannot drop the last factor from a pool of size one")
	}

	newGram := make([][]float64, n-1)
	newTarget := make([]float64, n-1)
	newWeights := make([]float64, n-1)
	newIDs := make([]string, 0, n-1)

	dst := 0
	for i := 0; i < n; i++ {
		if i == index {
			continue
		}
		row := make([]float64, n-1)
		r := 0
		for j := 0; j < n; j++ {
			if j == index {
				continue
			}
			row[r] = p.Gram[i][j]
			r++
		}
		newGram[dst] = row
		newTarget[dst] = p.Target[i]
		newWeights[dst] = p.Weights[i]
		if len(p.IDs) > 0 {
			newIDs = append(newIDs, p.IDs[i])
		}
		dst++
	}

	w, err := KILAP05solveLinearSystem(newGram, newTarget)
	if err != nil {
		return nil, fmt.Errorf("refit failed: %w", err)
	}

	h := KILAP05computePoolHash(newGram, newTarget, w)
	return &KILAP05KILPool{Gram: newGram, Target: newTarget, Weights: w, IDs: newIDs, Hash: h}, nil
}

// DropRefitByID locates the factor by ID, removes it, and refits the pool.
func (p *KILAP05KILPool) DropRefitByID(id string) (*KILAP05KILPool, error) {
	if len(p.IDs) == 0 {
		return nil, errors.New("pool has no IDs assigned")
	}
	idx := -1
	for i, v := range p.IDs {
		if v == id {
			idx = i
			break
		}
	}
	if idx == -1 {
		return nil, fmt.Errorf("id %s not found", id)
	}
	return p.DropRefit(idx)
}

// solveLinearSystem solves a linear system A*x = b using Gaussian elimination
// with partial pivoting. It returns the solution vector x.
func KILAP05solveLinearSystem(A [][]float64, b []float64) ([]float64, error) {
	n := len(A)
	a := make([][]float64, n)
	for i := 0; i < n; i++ {
		a[i] = make([]float64, n)
		copy(a[i], A[i])
	}
	x := make([]float64, n)
	for i := 0; i < n; i++ {
		x[i] = b[i]
	}

	for k := 0; k < n; k++ {
		max := math.Abs(a[k][k])
		imax := k
		for i := k + 1; i < n; i++ {
			if v := math.Abs(a[i][k]); v > max {
				max = v
				imax = i
			}
		}
		if max < 1e-12 {
			return nil, fmt.Errorf("matrix singular or nearly singular at pivot %d", k)
		}
		if imax != k {
			a[k], a[imax] = a[imax], a[k]
			x[k], x[imax] = x[imax], x[k]
		}
		pivot := a[k][k]
		for i := k + 1; i < n; i++ {
			factor := a[i][k] / pivot
			if factor == 0 {
				continue
			}
			for j := k; j < n; j++ {
				a[i][j] -= factor * a[k][j]
			}
			x[i] -= factor * x[k]
		}
	}

	for i := n - 1; i >= 0; i-- {
		sum := 0.0
		for j := i + 1; j < n; j++ {
			sum += a[i][j] * x[j]
		}
		if a[i][i] == 0 {
			return nil, fmt.Errorf("zero diagonal element during back substitution at row %d", i)
		}
		x[i] = (x[i] - sum) / a[i][i]
	}
	return x, nil
}

// RandomUUID generates a pseudo‑random hexadecimal identifier.
func KILAP05RandomUUID() string {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "random"
	}
	return hex.EncodeToString(b)
}

// FitRequest represents a runnable refit operation with an implicit fresh
// UUID identifier. It is not used in this simplified implementation but
// exists to reflect the structure required by the issue description.
// The struct is exported for test visibility.

type KILAP05FitRequest struct {
	ID   string
	Pool *KILAP05KILPool
}

// NewFitRequest creates a new FitRequest with a fresh UUID and the supplied
// pool.
func KILAP05NewFitRequest(pool *KILAP05KILPool) *KILAP05FitRequest {
	return &KILAP05FitRequest{ID: KILAP05RandomUUID(), Pool: pool}
}

// String returns a human‑readable representation of the FitRequest.
func (fr *KILAP05FitRequest) String() string {
	return fmt.Sprintf("FitRequest {id=%s, pool_hash=%s}", fr.ID, fr.Pool.Hash)
}
