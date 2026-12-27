package strategy

import (
	"errors"
)

// GramMatrix represents a symmetric correlation or Gram matrix combined
// with auxiliary statistics used by the KIL pool optimizer.
// The matrix C is square and symmetric.  r holds a per‑factor statistic
// (e.g. variance or feature weight), and q is a global statistic that
// can be interpreted as the total sum of squares or other aggregate.
//
// The struct is intentionally immutable – methods that modify a matrix
// return a new instance without changing the original.
//
// All lengths are validated at construction and when extending.

type KILAP02GramMatrix struct {
	C [][]float64
	R []float64
	Q float64
}

// NewGramMatrix creates a new GramMatrix.  It copies the input slices
// so that subsequent modifications to the caller’s slices do not affect
// the internal state.
func KILAP02NewGramMatrix(c [][]float64, r []float64, q float64) (KILAP02GramMatrix, error) {
	if len(c) == 0 {
		return KILAP02GramMatrix{}, errors.New("matrix C cannot be empty")
	}
	size := len(c)
	for i, row := range c {
		if len(row) != size {
			return KILAP02GramMatrix{}, errors.New("matrix C rows must be the same length")
		}
		for j, v := range row {
			if v != c[j][i] {
				return KILAP02GramMatrix{}, errors.New("matrix C must be symmetric")
			}
		}
		if i > 0 {
			if len(c[i-1]) != size {
				// already checked
			}
		}
	}
	if len(r) != size {
		return KILAP02GramMatrix{}, errors.New("length of R must match matrix size")
	}
	cp := make([][]float64, size)
	for i := range c {
		cp[i] = make([]float64, size)
		copy(cp[i], c[i])
	}
	rp := make([]float64, size)
	copy(rp, r)
	return KILAP02GramMatrix{C: cp, R: rp, Q: q}, nil
}

// AppendFactor returns a new GramMatrix with the supplied factor appended.
// col must contain a statistic for each existing factor.  The matrix is
// enlarged by one and the new diagonal entry and R value are set to
// diag and newR, respectively.  The global Q is replaced with newQ.
//
// The function performs strict sanity checks: col length must equal the
// current number of factors; the matrix must remain symmetric.
func (g KILAP02GramMatrix) AppendFactor(col []float64, diag, newR, newQ float64) (KILAP02GramMatrix, error) {
	n := len(g.C)
	if len(col) != n {
		return KILAP02GramMatrix{}, errors.New("col length must match number of existing factors")
	}
	// build new C
	newC := make([][]float64, n+1)
	for i := range g.C {
		row := make([]float64, n+1)
		copy(row, g.C[i])
		row[n] = col[i]
		newC[i] = row
	}
	// last row with diagonal
	lastRow := make([]float64, n+1)
	for i := range col {
		lastRow[i] = col[i]
	}
	lastRow[n] = diag
	newC[n] = lastRow

	// copy R and append newR
	newRVec := make([]float64, n+1)
	copy(newRVec, g.R)
	newRVec[n] = newR

	return KILAP02GramMatrix{C: newC, R: newRVec, Q: newQ}, nil
}

// Clone produces a deep copy of the GramMatrix.
// The returned matrix can be modified without affecting the receiver.
func (g KILAP02GramMatrix) Clone() KILAP02GramMatrix {
	cCopy := make([][]float64, len(g.C))
	for i := range g.C {
		cCopy[i] = make([]float64, len(g.C[i]))
		copy(cCopy[i], g.C[i])
	}
	rCopy := make([]float64, len(g.R))
	copy(rCopy, g.R)
	return KILAP02GramMatrix{C: cCopy, R: rCopy, Q: g.Q}
}
