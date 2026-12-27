package strategy

import (
	"math"
)

const (
	KILLC06rangerTolerance    = 1e-12
	KILLC06conditionThreshold = 1e8
	KILLC06symmetryTolerance  = 1e-9
)

type KILLC06MatrixDiagnostic struct {
	Symmetric        bool
	Finite           bool
	PositiveDefinite bool
	ConditionNumber  float64
	Rank             int
	NearSingular     bool
	Invalid          bool
}

func KILLC06DiagnoseMatrix(A [][]float64, ridge float64) KILLC06MatrixDiagnostic {
	diag := len(A)
	for i := range A {
		if len(A[i]) != diag {
			return KILLC06MatrixDiagnostic{Invalid: true}
		}
	}

	maxDiag, minDiag := math.Inf(-1), math.Inf(1)
	mSymmetric := true
	mFinite := true
	for i := 0; i < diag; i++ {
		for j := 0; j < diag; j++ {
			if math.IsNaN(A[i][j]) || math.IsInf(A[i][j], 0) {
				mFinite = false
			}
			if math.Abs(A[i][j]-A[j][i]) > KILLC06symmetryTolerance {
				mSymmetric = false
			}
		}
		val := A[i][i] + ridge
		if val > maxDiag {
			maxDiag = val
		}
		if val < minDiag {
			minDiag = val
		}
	}

	pd := minDiag > 0
	cond := math.NaN()
	if minDiag > 0 && maxDiag > 0 {
		cond = maxDiag / minDiag
	}

	rank := KILLC06computeRank(A, ridge)
	nearSingular := rank < diag || (cond != math.NaN() && cond > KILLC06conditionThreshold)
	return KILLC06MatrixDiagnostic{
		Symmetric:        mSymmetric,
		Finite:           mFinite,
		PositiveDefinite: pd,
		ConditionNumber:  cond,
		Rank:             rank,
		NearSingular:     nearSingular,
		Invalid:          false,
	}
}

func KILLC06computeRank(A [][]float64, ridge float64) int {
	n := len(A)
	mat := make([][]float64, n)
	for i := 0; i < n; i++ {
		mat[i] = make([]float64, n)
		for j := 0; j < n; j++ {
			mat[i][j] = A[i][j]
		}
		mat[i][i] += ridge
	}
	rank := 0
	for c := 0; c < n; c++ {
		pivotRow := -1
		for r := rank; r < n; r++ {
			if math.Abs(mat[r][c]) > KILLC06rangerTolerance {
				pivotRow = r
				break
			}
		}
		if pivotRow == -1 {
			continue
		}
		mat[rank], mat[pivotRow] = mat[pivotRow], mat[rank]
		pv := mat[rank][c]
		for j := c; j < n; j++ {
			mat[rank][j] /= pv
		}
		for r := 0; r < n; r++ {
			if r == rank {
				continue
			}
			factor := mat[r][c]
			for j := c; j < n; j++ {
				mat[r][j] -= factor * mat[rank][j]
			}
		}
		rank++
	}
	return rank
}

type KILLC06SolveDiagnostic struct {
	ResidualNorm     float64
	RelativeResidual float64
	Overflow         bool
	Invalid          bool
}

func KILLC06DiagnoseSolve(A [][]float64, w []float64, r []float64, ridge float64) KILLC06SolveDiagnostic {
	n := len(A)
	if len(w) != n || len(r) != n {
		return KILLC06SolveDiagnostic{Invalid: true}
	}
	residual := make([]float64, n)
	for i := 0; i < n; i++ {
		sum := 0.0
		for j := 0; j < n; j++ {
			val := A[i][j]
			if i == j {
				val += ridge
			}
			sum += val * w[j]
		}
		residual[i] = r[i] - sum
	}
	sumSq := 0.0
	overflow := false
	for _, v := range residual {
		if math.IsInf(v, 0) || math.IsNaN(v) {
			overflow = true
		}
		sumSq += v * v
	}
	resNorm := math.Sqrt(sumSq)
	aNorm := 0.0
	wNorm := 0.0
	rNorm := 0.0
	for i := 0; i < n; i++ {
		for j := 0; j < n; j++ {
			aNorm += A[i][j] * A[i][j]
		}
		wNorm += w[i] * w[i]
		rNorm += r[i] * r[i]
	}
	aNorm = math.Sqrt(aNorm)
	wNorm = math.Sqrt(wNorm)
	rNorm = math.Sqrt(rNorm)
	denom := aNorm*wNorm + rNorm
	rel := 0.0
	if denom > 0 {
		rel = resNorm / denom
	}
	return KILLC06SolveDiagnostic{
		ResidualNorm:     resNorm,
		RelativeResidual: rel,
		Overflow:         overflow,
		Invalid:          false,
	}
}
