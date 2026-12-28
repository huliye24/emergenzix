package strategy

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"math"
	"math/big"
	"strings"
)

const KILDIV03MaxDimension = 32

type KILDIV03Identity struct{ Scope, Dataset, Cohort, Source, SupportSHA, MatrixKind, MatrixSHA, SolverVersion, SolverSHA string }
type KILDIV03Plan struct {
	Identity                                                                     KILDIV03Identity
	Factors                                                                      []string
	SupportCount                                                                 int
	FrozenAt, Cutoff                                                             int64
	RoundoffPolicy                                                               string
	NegativeTolerance, TraceTolerance, ResidualTolerance, OrthogonalityTolerance float64
}
type KILDIV03Matrix struct {
	Identity         KILDIV03Identity
	Factors          []string
	SupportCount     int
	AvailableAt      int64
	Values           [][]float64
	CellSupportSHA   [][]string
	CellSupportCount [][]int
}
type KILDIV03EigenReceipt struct {
	Index                        int
	Eigenvalue, RelativeResidual float64
	ResidualKnown                bool
	ProofSHA                     string
	Vector                       []float64 // complete eigenvector, in frozen factor order
}
type KILDIV03Spectrum struct {
	Identity                       KILDIV03Identity
	MatrixAvailableAt, AvailableAt int64
	ProofSHA                       string
	OrthogonalityKnown             bool
	OrthogonalityMaxError          float64
	Eigenpairs                     []KILDIV03EigenReceipt
}
type KILDIV03Report struct {
	Status, RoundoffPolicy                                                                                                               string
	Identity                                                                                                                             KILDIV03Identity
	Expected, Observed, Positive, NegativeRoundoff, SupportCount                                                                         int
	DimensionKnown, ActualVerified                                                                                                       bool
	ParticipationRatio, EntropyEffectiveRank, MaxRelativeResidual, OrthogonalityMaxError, TraceRelativeError, RelativeNegativeCorrection float64
	RawEigenvalues                                                                                                                       []float64
	PSDPolicyCertificate                                                                                                                 bool
}

func KILDIV03id(s string) bool {
	return len(s) > 0 && len(s) <= 128 && strings.TrimSpace(s) == s && !strings.ContainsAny(s, "\x00\n\r\t")
}
func KILDIV03sha(s string) bool {
	if len(s) != 64 || s != strings.ToLower(s) || s == strings.Repeat("0", 64) {
		return false
	}
	_, e := hex.DecodeString(s)
	return e == nil
}
func KILDIV03finite(x float64) bool           { return !math.IsNaN(x) && !math.IsInf(x, 0) }
func KILDIV03rat(x float64) *big.Rat          { return new(big.Rat).SetFloat64(x) }
func KILDIV03view(x *big.Rat) (float64, bool) { v, _ := x.Float64(); return v, KILDIV03finite(v) }
func KILDIV03tolerance(x float64) bool        { return KILDIV03finite(x) && x >= 0 && x <= 1e-8 }

// Fingerprint actual supplied matrix content, ordered factors and common
// support identity/count. No solver or fitting. Signed zero is canonicalized.
func KILDIV03MatrixDigest(m KILDIV03Matrix) string {
	n := len(m.Factors)
	if n < 1 || n > KILDIV03MaxDimension || len(m.Values) != n || len(m.CellSupportSHA) != n || len(m.CellSupportCount) != n || m.SupportCount <= 0 {
		return ""
	}
	h := sha256.New()
	num := func(v uint64) { var b [8]byte; binary.BigEndian.PutUint64(b[:], v); h.Write(b[:]) }
	str := func(s string) { num(uint64(len(s))); h.Write([]byte(s)) }
	id := m.Identity
	for _, s := range []string{"KILDIV03-matrix-v1", id.Scope, id.Dataset, id.Cohort, id.Source, id.SupportSHA, id.MatrixKind} {
		str(s)
	}
	num(uint64(n))
	num(uint64(m.SupportCount))
	seen := map[string]bool{}
	for _, s := range m.Factors {
		if !KILDIV03sha(s) || seen[s] {
			return ""
		}
		seen[s] = true
		str(s)
	}
	for i := 0; i < n; i++ {
		if len(m.Values[i]) != n || len(m.CellSupportSHA[i]) != n || len(m.CellSupportCount[i]) != n {
			return ""
		}
		for j, x := range m.Values[i] {
			if !KILDIV03finite(x) || m.CellSupportSHA[i][j] != id.SupportSHA || m.CellSupportCount[i][j] != m.SupportCount {
				return ""
			}
			if x == 0 {
				x = 0
			}
			num(math.Float64bits(x))
		}
	}
	return hex.EncodeToString(h.Sum(nil))
}

// Exact bounded Schur-complement congruence PSD certificate for the input
// matrix plus the explicitly allowed diagonal shift. This is not an
// eigensolver. A zero pivot with nonzero remaining row violates PSD.
// A bit-growth budget returns UNKNOWN, never treats it as accepted.
const KILDIV03MaxCertificateBits = 65536

func KILDIV03certificateBits(v *big.Rat) bool {
	return v.Num().BitLen() <= KILDIV03MaxCertificateBits && v.Denom().BitLen() <= KILDIV03MaxCertificateBits
}
func KILDIV03PSDCertificate(matrix [][]*big.Rat, shift *big.Rat) int {
	n := len(matrix)
	a := make([][]*big.Rat, n)
	for i := range a {
		a[i] = make([]*big.Rat, n)
		for j := range a[i] {
			a[i][j] = new(big.Rat).Set(matrix[i][j])
		}
		a[i][i].Add(a[i][i], shift)
	}
	for i := 0; i < n; i++ {
		pivot := a[i][i]
		if !KILDIV03certificateBits(pivot) {
			return 0
		}
		if pivot.Sign() < 0 {
			return -1
		}
		if pivot.Sign() == 0 {
			for j := i + 1; j < n; j++ {
				if a[i][j].Sign() != 0 {
					return -1
				}
			}
			continue
		}
		for j := i + 1; j < n; j++ {
			for k := j; k < n; k++ {
				if !KILDIV03certificateBits(a[j][i]) || !KILDIV03certificateBits(a[i][k]) || !KILDIV03certificateBits(a[j][k]) {
					return 0
				}
				term := new(big.Rat).Quo(new(big.Rat).Mul(a[j][i], a[i][k]), pivot)
				a[j][k].Sub(a[j][k], term)
				if !KILDIV03certificateBits(a[j][k]) {
					return 0
				}
				if j != k {
					a[k][j].Set(a[j][k])
				}
			}
		}
	}
	return 1
}

// Audit only precomputed eigensolver evidence. Matrix payload and support
// census are checked directly, as are exact trace and squared Frobenius
// invariants; supplied eigenvectors are checked against the actual matrix using
// exact binary64 rational residuals and orthogonality. No source authentication. No new
// eigenvalue solver, PCA or profit-factor count. Tolerances are bounded
// dimensionless relative to max absolute matrix entry (orthogonality unitless).
func KILDIV03Audit(p KILDIV03Plan, m KILDIV03Matrix, s KILDIV03Spectrum) (KILDIV03Report, error) {
	bad := func() (KILDIV03Report, error) {
		return KILDIV03Report{Status: "INVALID"}, errors.New("invalid KILDIV03 spectral evidence")
	}
	id := p.Identity
	n := len(p.Factors)
	if id.Scope != "SYNTHETIC_OFFLINE" || !KILDIV03id(id.Dataset) || !KILDIV03id(id.Cohort) || !KILDIV03id(id.Source) || !KILDIV03sha(id.SupportSHA) || !KILDIV03sha(id.MatrixSHA) || !KILDIV03sha(id.SolverSHA) || !KILDIV03id(id.SolverVersion) || (id.MatrixKind != "GRAM" && id.MatrixKind != "CORRELATION") || n < 1 || n > KILDIV03MaxDimension || p.SupportCount < 2 || p.SupportCount > 1000000 || p.FrozenAt <= 0 || p.Cutoff <= p.FrozenAt || (p.RoundoffPolicy != "REJECT_NEGATIVE" && p.RoundoffPolicy != "CLAMP_DECLARED_NEGATIVE_ROUNDOFF") || !KILDIV03tolerance(p.NegativeTolerance) || !KILDIV03tolerance(p.TraceTolerance) || !KILDIV03tolerance(p.ResidualTolerance) || !KILDIV03tolerance(p.OrthogonalityTolerance) {
		return bad()
	}
	if m.Identity != id || m.AvailableAt < p.FrozenAt || m.AvailableAt > p.Cutoff || m.SupportCount != p.SupportCount || len(m.Factors) != n || KILDIV03MatrixDigest(m) != id.MatrixSHA {
		return bad()
	}
	for i, v := range m.Factors {
		if v != p.Factors[i] {
			return bad()
		}
	}
	if s.Identity != id || s.MatrixAvailableAt != m.AvailableAt || s.AvailableAt < m.AvailableAt || s.AvailableAt > p.Cutoff || !KILDIV03sha(s.ProofSHA) || s.ProofSHA == id.MatrixSHA || len(s.Eigenpairs) != n || !s.OrthogonalityKnown || !KILDIV03finite(s.OrthogonalityMaxError) || s.OrthogonalityMaxError < 0 || s.OrthogonalityMaxError > p.OrthogonalityTolerance {
		return bad()
	}
	scale := 0.
	trace, frob := new(big.Rat), new(big.Rat)
	for i := 0; i < n; i++ {
		if id.MatrixKind == "CORRELATION" && m.Values[i][i] != 1 {
			return bad()
		}
		trace.Add(trace, KILDIV03rat(m.Values[i][i]))
		for j, x := range m.Values[i] {
			if x != m.Values[j][i] || id.MatrixKind == "CORRELATION" && math.Abs(x) > 1 {
				return bad()
			}
			if math.Abs(x) > scale {
				scale = math.Abs(x)
			}
			v := KILDIV03rat(x)
			frob.Add(frob, new(big.Rat).Mul(v, v))
		}
	}
	r := KILDIV03Report{Identity: id, Status: "UNKNOWN_ZERO_TRACE", RoundoffPolicy: p.RoundoffPolicy, Expected: n, Observed: n, SupportCount: p.SupportCount, RawEigenvalues: make([]float64, n)}
	seen := map[int]bool{}
	proof := map[string]bool{s.ProofSHA: true}
	rawSum, rawSq, sum, sq, correction := new(big.Rat), new(big.Rat), new(big.Rat), new(big.Rat), new(big.Rat)
	maxabs := KILDIV03rat(scale)
	negativeLimit := new(big.Rat).Mul(maxabs, KILDIV03rat(p.NegativeTolerance))
	vectors := make([][]*big.Rat, n)
	matrix := make([][]*big.Rat, n)
	for i := range matrix {
		matrix[i] = make([]*big.Rat, n)
		for j, x := range m.Values[i] {
			matrix[i][j] = KILDIV03rat(x)
		}
	}
	// Residual/trace tolerances cannot waive the actual negative-spectrum
	// policy. REJECT certifies exact PSD. CLAMP permits only A+tol*scale*I PSD.
	shift := new(big.Rat)
	if p.RoundoffPolicy == "CLAMP_DECLARED_NEGATIVE_ROUNDOFF" {
		shift.Set(negativeLimit)
	}
	switch KILDIV03PSDCertificate(matrix, shift) {
	case -1:
		return bad()
	case 0:
		return KILDIV03Report{Identity: id, Status: "UNKNOWN_PSD_CERTIFICATE_BUDGET", RoundoffPolicy: p.RoundoffPolicy, Expected: n, SupportCount: p.SupportCount}, nil
	}
	r.PSDPolicyCertificate = true

	for _, e := range s.Eigenpairs {
		if e.Index < 0 || e.Index >= n || seen[e.Index] || !KILDIV03sha(e.ProofSHA) || proof[e.ProofSHA] || !e.ResidualKnown || !KILDIV03finite(e.RelativeResidual) || e.RelativeResidual < 0 || e.RelativeResidual > p.ResidualTolerance || !KILDIV03finite(e.Eigenvalue) || len(e.Vector) != n {
			return bad()
		}
		seen[e.Index] = true
		proof[e.ProofSHA] = true
		r.RawEigenvalues[e.Index] = e.Eigenvalue
		v := KILDIV03rat(e.Eigenvalue)
		// Exact residual infinity-norm / max absolute matrix entry. A zero
		// matrix requires exactly zero residual prior to any division.
		vec := make([]*big.Rat, n)
		for j, x := range e.Vector {
			if !KILDIV03finite(x) || math.Abs(x) > 1 {
				return bad()
			}
			vec[j] = KILDIV03rat(x)
		}
		vectors[e.Index] = vec
		maxResidual := new(big.Rat)
		for j := 0; j < n; j++ {
			z := new(big.Rat)
			for k := 0; k < n; k++ {
				z.Add(z, new(big.Rat).Mul(matrix[j][k], vec[k]))
			}
			z.Sub(z, new(big.Rat).Mul(v, vec[j]))
			z.Abs(z)
			if z.Cmp(maxResidual) > 0 {
				maxResidual.Set(z)
			}
		}
		if scale == 0 {
			if maxResidual.Sign() != 0 {
				return bad()
			}
		} else {
			maxResidual.Quo(maxResidual, maxabs)
		}
		if maxResidual.Cmp(KILDIV03rat(e.RelativeResidual)) > 0 {
			return bad()
		}
		actual, _ := KILDIV03view(maxResidual)
		if actual > r.MaxRelativeResidual {
			r.MaxRelativeResidual = actual
		}
		rawSum.Add(rawSum, v)
		rawSq.Add(rawSq, new(big.Rat).Mul(v, v))
		if v.Sign() < 0 {
			abs := new(big.Rat).Abs(v)
			if p.RoundoffPolicy != "CLAMP_DECLARED_NEGATIVE_ROUNDOFF" || abs.Cmp(negativeLimit) > 0 {
				return bad()
			}
			r.NegativeRoundoff++
			correction.Add(correction, abs)
			continue
		}
		if v.Sign() > 0 {
			r.Positive++
			sum.Add(sum, v)
			sq.Add(sq, new(big.Rat).Mul(v, v))
		}
	}
	// All n supplied columns must form a numerically orthonormal basis.
	// This closes trace/Frobenius-only counterfeit spectra without solving
	// eigenvalues. Exact products prevent cancellation false-green.
	maxOrtho := new(big.Rat)
	for a := 0; a < n; a++ {
		for b := a; b < n; b++ {
			dot := new(big.Rat)
			for j := 0; j < n; j++ {
				dot.Add(dot, new(big.Rat).Mul(vectors[a][j], vectors[b][j]))
			}
			if a == b {
				dot.Sub(dot, big.NewRat(1, 1))
			}
			dot.Abs(dot)
			if dot.Cmp(maxOrtho) > 0 {
				maxOrtho.Set(dot)
			}
		}
	}
	if maxOrtho.Cmp(KILDIV03rat(s.OrthogonalityMaxError)) > 0 {
		return bad()
	}
	r.OrthogonalityMaxError, _ = KILDIV03view(maxOrtho)
	if scale == 0 {
		if rawSq.Sign() != 0 {
			return bad()
		}
		return r, nil
	}
	if trace.Sign() <= 0 || sum.Sign() <= 0 || sq.Sign() <= 0 {
		return bad()
	}
	// Raw eigenvalue sum vs trace, before correction. Frobenius invariant is
	// additional evidence reconciliation for symmetric matrix (sum lambda^2).
	nScale := new(big.Rat).Mul(maxabs, big.NewRat(int64(n), 1))
	traceDiff := new(big.Rat).Abs(new(big.Rat).Sub(trace, rawSum))
	traceRel := new(big.Rat).Quo(traceDiff, nScale)
	if traceRel.Cmp(KILDIV03rat(p.TraceTolerance)) > 0 {
		return bad()
	}
	frobDiff := new(big.Rat).Abs(new(big.Rat).Sub(frob, rawSq))
	frobScale := new(big.Rat).Mul(nScale, nScale)
	if new(big.Rat).Quo(frobDiff, frobScale).Cmp(KILDIV03rat(p.TraceTolerance)) > 0 {
		return bad()
	}
	r.TraceRelativeError, _ = KILDIV03view(traceRel)
	r.RelativeNegativeCorrection, _ = KILDIV03view(new(big.Rat).Quo(correction, nScale))
	pr := new(big.Rat).Quo(new(big.Rat).Mul(sum, sum), sq)
	var ok bool
	r.ParticipationRatio, ok = KILDIV03view(pr)
	if !ok {
		return bad()
	}
	entropy := 0.
	for _, raw := range r.RawEigenvalues {
		if raw <= 0 {
			continue
		}
		v := KILDIV03rat(raw)
		q := new(big.Rat).Quo(v, sum)
		prob, _ := q.Float64()
		if prob <= 0 || prob > 1 || !KILDIV03finite(prob) {
			return bad()
		}
		entropy -= prob * math.Log(prob)
	}
	r.EntropyEffectiveRank = math.Exp(entropy)
	if !KILDIV03finite(r.EntropyEffectiveRank) {
		return bad()
	}
	r.Status = "STRUCTURAL_NUMERICAL_EVIDENCE_ONLY"
	r.DimensionKnown = true
	return r, nil
}
