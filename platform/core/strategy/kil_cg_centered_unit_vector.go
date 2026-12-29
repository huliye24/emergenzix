package strategy

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"math"
	"math/big"
	"strings"
	"unicode/utf8"
)

// The row cap bounds allocations and the exact integer work. Binary64
// coefficients have at most 2098 bits; n*x-sum adds at most 13 bits at this
// cap, and sum of squares remains below 4240 bits. No data-dependent unbounded
// precision or source access. Centered L2 is not population-variance scaling.
const KILCG01MaxRows = 4096
const KILCG01MaxID = 128
const KILCG01Tolerance = 1e-12
const KILCG01Precision = 256

var KILCG01ErrUnknown = errors.New("KILCG01 UNKNOWN: missing or degenerate cohort")
var KILCG01ErrInvalid = errors.New("KILCG01 INVALID: malformed or out-of-bound cohort")

type KILCG01Row struct {
	ID      string
	Present bool
	Value   float64
}
type KILCG01Request struct {
	CohortID, DatasetVersion, EvaluatorID, EvaluatorVersion string
	Rows                                                    []KILCG01Row
}
type KILCG01Result struct {
	CohortID, DatasetVersion, EvaluatorID, EvaluatorVersion string
	RowIDs                                                  []string
	Unit                                                    []float64
	ReceiptSHA256                                           string
}
type KILCG01ManifestRow struct {
	ID        string
	ValueBits uint64
}
type KILCG01Manifest struct {
	Schema, CohortID, DatasetVersion, EvaluatorID, EvaluatorVersion string
	Rows                                                            []KILCG01ManifestRow
}

func KILCG01Text(s string) bool {
	if len(s) == 0 || len(s) > KILCG01MaxID || strings.TrimSpace(s) != s || !utf8.ValidString(s) {
		return false
	}
	for _, r := range s {
		if r < 32 || r == 127 {
			return false
		}
	}
	return true
}
func KILCG01Finite(x float64) bool { return !math.IsNaN(x) && !math.IsInf(x, 0) }

// Coefficient is the exact integer multiple of 2^-1074 for finite x.
// That implicit positive common scale cancels in the final quotient.
func KILCG01Coefficient(x float64) *big.Int {
	bits := math.Float64bits(x)
	exponent := (bits >> 52) & 2047
	mantissa := bits & ((uint64(1) << 52) - 1)
	if exponent != 0 {
		mantissa |= uint64(1) << 52
	}
	z := new(big.Int).SetUint64(mantissa)
	if exponent != 0 {
		z.Lsh(z, uint(exponent-1))
	}
	if bits>>63 != 0 {
		z.Neg(z)
	}
	return z
}
func KILCG01CompensatedAdd(s, c, x float64) (float64, float64) {
	y := x - c
	next := s + y
	return next, (next - s) - y
}

// Correct the approximate quotient at subnormal midpoints by an exact
// integer inequality. For k lattice units of 2^-1074, the upper midpoint
// is (2*k+1)*2^-1075. Squaring compares c²*2^2150 with norm²*(2*k+1)².
// The 256-bit relative quotient error is far below one lattice spacing in
// this range, so the approximate round differs by at most one lattice unit.
// Ties select even k, including zero. Work is limited to at most two
// comparisons and bounded ~6400-bit integers per row.
func KILCG01RoundSubnormal(v float64, c, norm2 *big.Int) float64 {
	sign := uint64(0)
	if c.Sign() < 0 {
		sign = uint64(1) << 63
	}
	k := math.Float64bits(v) &^ (uint64(1) << 63)
	if k > (uint64(1)<<52)+1 {
		return v
	}
	if c.Sign() == 0 {
		return 0
	}
	scaled := new(big.Int).Mul(c, c)
	scaled.Lsh(scaled, 2150)
	midpoint := new(big.Int)
	threshold := new(big.Int)
	if k > 0 {
		midpoint.SetUint64(2*k - 1)
		threshold.Mul(midpoint, midpoint)
		threshold.Mul(threshold, norm2)
		cmp := scaled.Cmp(threshold)
		if cmp < 0 || (cmp == 0 && k&1 != 0) {
			return math.Float64frombits(sign | (k - 1))
		}
	}
	midpoint.SetUint64(2*k + 1)
	threshold.Mul(midpoint, midpoint)
	threshold.Mul(threshold, norm2)
	cmp := scaled.Cmp(threshold)
	if cmp > 0 || (cmp == 0 && k&1 != 0) {
		k++
	}
	return math.Float64frombits(sign | k)
}

// KILCG01CenteredUnitVector is the legacy mathematical-only entry point.
// It retains the old signature; it does not certify row/source identity.
// The manifest-bound interface below is required for research provenance.
func KILCG01CenteredUnitVector(x []float64) ([]float64, error) {
	n := len(x)
	if n < 2 {
		return nil, KILCG01ErrUnknown
	}
	if n > KILCG01MaxRows {
		return nil, KILCG01ErrInvalid
	}
	for _, v := range x {
		if !KILCG01Finite(v) {
			return nil, KILCG01ErrInvalid
		}
	}
	exact := make([]*big.Int, n)
	sum := new(big.Int)
	for i, v := range x {
		exact[i] = KILCG01Coefficient(v)
		sum.Add(sum, exact[i])
	}
	// Center without rounding the mean: c_i = n*x_i - sum(x).
	// The factor n cancels along with 2^-1074, including when raw sum/diff
	// exceeds MaxFloat64 or when a large common level conceals small differences.
	count := big.NewInt(int64(n))
	norm2 := new(big.Int)
	square := new(big.Int)
	for _, c := range exact {
		c.Mul(c, count)
		c.Sub(c, sum)
		square.Mul(c, c)
		norm2.Add(norm2, square)
	}
	if norm2.Sign() == 0 {
		return nil, KILCG01ErrUnknown
	}
	denominator := new(big.Float).SetPrec(KILCG01Precision).SetInt(norm2)
	denominator.Sqrt(denominator)
	numerator := new(big.Float).SetPrec(KILCG01Precision)
	quotient := new(big.Float).SetPrec(KILCG01Precision)
	u := make([]float64, n)
	var total, totalC, squares, squaresC float64
	for i, c := range exact {
		numerator.SetInt(c)
		quotient.Quo(numerator, denominator)
		v, _ := quotient.Float64()
		v = KILCG01RoundSubnormal(v, c, norm2)
		if !KILCG01Finite(v) || math.Abs(v) > 1 {
			return nil, KILCG01ErrInvalid
		}
		u[i] = v
		total, totalC = KILCG01CompensatedAdd(total, totalC, v)
		squares, squaresC = KILCG01CompensatedAdd(squares, squaresC, v*v)
	}
	if !KILCG01Finite(total) || !KILCG01Finite(squares) || math.Abs(total) > KILCG01Tolerance || math.Abs(math.Sqrt(squares)-1) > KILCG01Tolerance {
		return nil, KILCG01ErrInvalid
	}
	return u, nil
}

// Fixed cohort, unchanged row order: missing input never silently changes
// the denominator. Receipt binds input identity and exact binary64 value bits,
// including signed zero, rather than rounded decimals or fitted parameters.
func KILCG01NormalizeCohort(req KILCG01Request) (KILCG01Result, error) {
	if !KILCG01Text(req.CohortID) || !KILCG01Text(req.DatasetVersion) || !KILCG01Text(req.EvaluatorID) || !KILCG01Text(req.EvaluatorVersion) || len(req.Rows) > KILCG01MaxRows {
		return KILCG01Result{}, KILCG01ErrInvalid
	}
	if len(req.Rows) < 2 {
		return KILCG01Result{}, KILCG01ErrUnknown
	}
	seen := make(map[string]bool, len(req.Rows))
	missing := false
	for _, r := range req.Rows {
		if !KILCG01Text(r.ID) || seen[r.ID] || (r.Present && !KILCG01Finite(r.Value)) {
			return KILCG01Result{}, KILCG01ErrInvalid
		}
		seen[r.ID] = true
		if !r.Present {
			missing = true
		}
	}
	if missing {
		return KILCG01Result{}, KILCG01ErrUnknown
	}
	x := make([]float64, len(req.Rows))
	ids := make([]string, len(req.Rows))
	m := KILCG01Manifest{Schema: "KILCG01/v1", CohortID: req.CohortID, DatasetVersion: req.DatasetVersion, EvaluatorID: req.EvaluatorID, EvaluatorVersion: req.EvaluatorVersion, Rows: make([]KILCG01ManifestRow, len(req.Rows))}
	for i, r := range req.Rows {
		x[i] = r.Value
		ids[i] = r.ID
		m.Rows[i] = KILCG01ManifestRow{r.ID, math.Float64bits(r.Value)}
	}
	u, err := KILCG01CenteredUnitVector(x)
	if err != nil {
		return KILCG01Result{}, err
	}
	b, err := json.Marshal(m)
	if err != nil {
		return KILCG01Result{}, KILCG01ErrInvalid
	}
	h := sha256.Sum256(b)
	return KILCG01Result{CohortID: req.CohortID, DatasetVersion: req.DatasetVersion, EvaluatorID: req.EvaluatorID, EvaluatorVersion: req.EvaluatorVersion, RowIDs: ids, Unit: u, ReceiptSHA256: hex.EncodeToString(h[:])}, nil
}
