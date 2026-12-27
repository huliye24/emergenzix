package strategy

// KIL-NE v0 NE18: bounded, deterministic ridge-regression baseline with
// incremental Gram / cross-product feature extension.
//
// Scope and safety boundaries:
//   - Only caller-supplied, frozen, in-memory training rows are used. There is
//     no filesystem, network, clock or market access and no out-of-sample refit.
//   - Inputs are never mutated; every derived matrix, Gram matrix and solution
//     is a fresh allocation.
//   - The regularized normal equations (X^T X + lambda*I) * beta = X^T y are
//     solved with a checked Cholesky factorization. There is no unchecked
//     matrix inverse and no arbitrary formula evaluation.
//   - All identifiers in this file are prefixed with KILNE18 to avoid
//     collisions with existing package strategy primitives.

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"math"
	"strconv"
	"time"
)

// KILNE18Status is the typed outcome of a KILNE18 primitive call.
type KILNE18Status string

// KILNE18 status values. A call that is not KILNE18StatusOK never returns a
// partial solution; callers must fail closed.
const (
	KILNE18StatusOK             KILNE18Status = "OK"
	KILNE18StatusInvalid        KILNE18Status = "INVALID"
	KILNE18StatusLimitExceeded  KILNE18Status = "LIMIT_EXCEEDED"
	KILNE18StatusOverflow       KILNE18Status = "OVERFLOW"
	KILNE18StatusRankDeficient  KILNE18Status = "RANK_DEFICIENT"
	KILNE18StatusIllConditioned KILNE18Status = "ILL_CONDITIONED"
)

// KILNE18 documented defaults and comparison tolerance.
const (
	// KILNE18DefaultMaxRows bounds the number of supplied training rows.
	KILNE18DefaultMaxRows = 4096
	// KILNE18DefaultMaxFeatures bounds the number of features.
	KILNE18DefaultMaxFeatures = 64
	// KILNE18DefaultMaxWork bounds N*d (and d*d for the solve) work units.
	KILNE18DefaultMaxWork = int64(262144)
	// KILNE18DefaultMaxCondition bounds the squared Cholesky pivot ratio used
	// as a conservative condition estimate.
	KILNE18DefaultMaxCondition = 1e12
	// KILNE18CompareTolerance is the documented tolerance used to compare an
	// incremental solve against the from-scratch reference solve. A component
	// passes when |a-b| <= tolerance * max(1, |a|, |b|).
	KILNE18CompareTolerance = 1e-9
)

// KILNE18Limits carries explicit caller-supplied caps. Every field must be
// finite and strictly positive; zero values are rejected rather than defaulted.
type KILNE18Limits struct {
	MaxRows      int
	MaxFeatures  int
	MaxWork      int64
	MaxCondition float64
}

// KILNE18DefaultLimits returns explicit, documented default caps.
func KILNE18DefaultLimits() KILNE18Limits {
	return KILNE18Limits{
		MaxRows:      KILNE18DefaultMaxRows,
		MaxFeatures:  KILNE18DefaultMaxFeatures,
		MaxWork:      KILNE18DefaultMaxWork,
		MaxCondition: KILNE18DefaultMaxCondition,
	}
}

// kilne18LimitsOK reports whether every cap is explicit, finite and positive.
func KILNE18kilne18LimitsOK(limits KILNE18Limits) bool {
	if limits.MaxRows <= 0 || limits.MaxFeatures <= 0 || limits.MaxWork <= 0 {
		return false
	}
	if math.IsNaN(limits.MaxCondition) || math.IsInf(limits.MaxCondition, 0) || limits.MaxCondition <= 0 {
		return false
	}
	return true
}

// kilne18UTC reports whether a timestamp is non-zero and explicitly UTC.
// No system clock is consulted anywhere in this file.
func KILNE18kilne18UTC(ts time.Time) bool {
	return !ts.IsZero() && ts.Location() == time.UTC
}

// KILNE18Matrix is a frozen, caller-supplied training matrix with provenance
// and explicit UTC availability metadata. Rows, Targets, RowIDs and Features
// are parallel: Rows[r] has len(Features) entries and Target[r] pairs with
// RowIDs[r].
type KILNE18Matrix struct {
	RowIDs         []string
	Features       []string
	Rows           [][]float64
	Targets        []float64
	Source         string
	AvailableAtUTC time.Time
}

// KILNE18Gram holds validated, unregularized sufficient statistics:
// Gram = X^T X (d*d row-major) and Cross = X^T y (d). The matrix digest binds
// the exact rows, row order, row IDs, targets, feature list/order and scale so
// that incremental updates can prove they reuse the same-row statistics.
type KILNE18Gram struct {
	Rows         int
	Features     []string
	MatrixDigest [32]byte
	Gram         []float64
	Cross        []float64
}

// KILNE18Solution is a ridge solution with its typed provenance.
type KILNE18Solution struct {
	Rows              int
	Features          []string
	Beta              []float64
	Lambda            float64
	ConditionEstimate float64
	GramDigest        string
}

// kilne18AppendString writes a length-prefixed UTF-8 string into a hash.
func KILNE18kilne18HashString(h interface{ Write([]byte) (int, error) }, s string) {
	var lenBuf [8]byte
	binary.BigEndian.PutUint64(lenBuf[:], uint64(len(s)))
	_, _ = h.Write(lenBuf[:])
	_, _ = h.Write([]byte(s))
}

// kilne18HashU64 writes a big-endian uint64 into a hash.
func KILNE18kilne18HashU64(h interface{ Write([]byte) (int, error) }, v uint64) {
	var buf [8]byte
	binary.BigEndian.PutUint64(buf[:], v)
	_, _ = h.Write(buf[:])
}

// kilne18DigestMatrix hashes the first d feature columns of a matrix together
// with all row identities, targets and provenance metadata. Calling it with
// d == len(m.Features) yields the full-matrix digest; calling it with the
// feature count of a base Gram yields the digest of the base projection of an
// extended (augmented) matrix. Any row reordering, row ID change, scale change
// or feature order change alters the digest.
func KILNE18kilne18DigestMatrix(m KILNE18Matrix, d int) [32]byte {
	h := sha256.New()
	_, _ = h.Write([]byte("KILNE18MATRIX1"))
	KILNE18kilne18HashU64(h, uint64(len(m.Rows)))
	KILNE18kilne18HashU64(h, uint64(d))
	KILNE18kilne18HashString(h, m.Source)
	KILNE18kilne18HashString(h, m.AvailableAtUTC.UTC().Format(time.RFC3339Nano))
	for i := 0; i < d; i++ {
		KILNE18kilne18HashString(h, m.Features[i])
	}
	for r := 0; r < len(m.Rows); r++ {
		KILNE18kilne18HashString(h, m.RowIDs[r])
		for i := 0; i < d; i++ {
			KILNE18kilne18HashU64(h, math.Float64bits(m.Rows[r][i]))
		}
		KILNE18kilne18HashU64(h, math.Float64bits(m.Targets[r]))
	}
	var out [32]byte
	copy(out[:], h.Sum(nil))
	return out
}

// kilne18ValidateMatrix checks cardinality, work caps, uniqueness, finiteness,
// feature widths and explicit UTC provenance. It never mutates the input.
func KILNE18kilne18ValidateMatrix(m KILNE18Matrix, limits KILNE18Limits) (KILNE18Status, string) {
	if !KILNE18kilne18LimitsOK(limits) {
		return KILNE18StatusInvalid, "limits must be explicit, finite and positive"
	}
	if m.Source == "" {
		return KILNE18StatusInvalid, "matrix source is required"
	}
	if !KILNE18kilne18UTC(m.AvailableAtUTC) {
		return KILNE18StatusInvalid, "matrix AvailableAtUTC must be non-zero UTC"
	}
	n := len(m.Rows)
	d := len(m.Features)
	if n < 1 || d < 1 {
		return KILNE18StatusInvalid, "matrix requires at least one row and one feature"
	}
	if n > limits.MaxRows {
		return KILNE18StatusLimitExceeded, "row cap exceeded"
	}
	if d > limits.MaxFeatures {
		return KILNE18StatusLimitExceeded, "feature cap exceeded"
	}
	// Guard N*d against int64 overflow by dividing the cap first (d >= 1).
	if int64(n) > limits.MaxWork/int64(d) {
		return KILNE18StatusLimitExceeded, "work cap exceeded for N*d"
	}
	if len(m.RowIDs) != n {
		return KILNE18StatusInvalid, "row ID count does not match row count"
	}
	if len(m.Targets) != n {
		return KILNE18StatusInvalid, "target count does not match row count"
	}
	rowIDs := make(map[string]struct{}, n)
	for _, id := range m.RowIDs {
		if id == "" {
			return KILNE18StatusInvalid, "row ID must be non-empty"
		}
		if _, dup := rowIDs[id]; dup {
			return KILNE18StatusInvalid, "duplicate row ID"
		}
		rowIDs[id] = struct{}{}
	}
	features := make(map[string]struct{}, d)
	for _, name := range m.Features {
		if name == "" {
			return KILNE18StatusInvalid, "feature name must be non-empty"
		}
		if _, dup := features[name]; dup {
			return KILNE18StatusInvalid, "duplicate feature name"
		}
		features[name] = struct{}{}
	}
	for r := 0; r < n; r++ {
		if len(m.Rows[r]) != d {
			return KILNE18StatusInvalid, "row width does not match feature count"
		}
		if math.IsNaN(m.Targets[r]) || math.IsInf(m.Targets[r], 0) {
			return KILNE18StatusInvalid, "non-finite target value"
		}
		for i := 0; i < d; i++ {
			if math.IsNaN(m.Rows[r][i]) || math.IsInf(m.Rows[r][i], 0) {
				return KILNE18StatusInvalid, "non-finite feature value"
			}
		}
	}
	return KILNE18StatusOK, ""
}

// KILNE18BuildGram computes the unregularized Gram matrix X^T X and cross
// product X^T y from a validated matrix in deterministic row-major order.
// Every product and accumulation is checked for finite overflow.
func KILNE18BuildGram(m KILNE18Matrix, limits KILNE18Limits) (KILNE18Gram, KILNE18Status, string) {
	status, reason := KILNE18kilne18ValidateMatrix(m, limits)
	if status != KILNE18StatusOK {
		return KILNE18Gram{}, status, reason
	}
	n := len(m.Rows)
	d := len(m.Features)
	gram := make([]float64, d*d)
	cross := make([]float64, d)

	for r := 0; r < n; r++ {
		row := m.Rows[r]
		y := m.Targets[r]
		for i := 0; i < d; i++ {
			vi := row[i]
			for j := 0; j < d; j++ {
				prod := vi * row[j]
				if math.IsNaN(prod) || math.IsInf(prod, 0) {
					return KILNE18Gram{}, KILNE18StatusOverflow, "Gram product overflow"
				}
				sum := gram[i*d+j] + prod
				if math.IsNaN(sum) || math.IsInf(sum, 0) {
					return KILNE18Gram{}, KILNE18StatusOverflow, "Gram accumulation overflow"
				}
				gram[i*d+j] = sum
			}
			cp := vi * y
			if math.IsNaN(cp) || math.IsInf(cp, 0) {
				return KILNE18Gram{}, KILNE18StatusOverflow, "cross-product overflow"
			}
			sum := cross[i] + cp
			if math.IsNaN(sum) || math.IsInf(sum, 0) {
				return KILNE18Gram{}, KILNE18StatusOverflow, "cross-product accumulation overflow"
			}
			cross[i] = sum
		}
	}

	return KILNE18Gram{
		Rows:         n,
		Features:     append([]string(nil), m.Features...),
		MatrixDigest: KILNE18kilne18DigestMatrix(m, d),
		Gram:         gram,
		Cross:        cross,
	}, KILNE18StatusOK, ""
}

// KILNE18ExtendMatrix returns a deep copy of base with one additional named
// feature column appended. The base input is preserved; the caller can feed
// the result to KILNE18AddFeature to perform an incremental Gram update.
func KILNE18ExtendMatrix(base KILNE18Matrix, name string, column []float64) (KILNE18Matrix, KILNE18Status, string) {
	if base.Source == "" || !KILNE18kilne18UTC(base.AvailableAtUTC) {
		return KILNE18Matrix{}, KILNE18StatusInvalid, "base matrix requires source and explicit UTC availability"
	}
	n := len(base.Rows)
	d := len(base.Features)
	if n < 1 || d < 1 {
		return KILNE18Matrix{}, KILNE18StatusInvalid, "base matrix requires at least one row and one feature"
	}
	if len(base.RowIDs) != n || len(base.Targets) != n {
		return KILNE18Matrix{}, KILNE18StatusInvalid, "base matrix metadata length mismatch"
	}
	if len(column) != n {
		return KILNE18Matrix{}, KILNE18StatusInvalid, "added feature column length does not match row count"
	}
	if name == "" {
		return KILNE18Matrix{}, KILNE18StatusInvalid, "added feature name must be non-empty"
	}
	for _, existing := range base.Features {
		if existing == name {
			return KILNE18Matrix{}, KILNE18StatusInvalid, "added feature name already exists"
		}
	}
	for r := 0; r < n; r++ {
		if len(base.Rows[r]) != d {
			return KILNE18Matrix{}, KILNE18StatusInvalid, "base row width does not match feature count"
		}
		if math.IsNaN(column[r]) || math.IsInf(column[r], 0) {
			return KILNE18Matrix{}, KILNE18StatusInvalid, "non-finite added feature value"
		}
	}
	out := KILNE18Matrix{
		RowIDs:         append([]string(nil), base.RowIDs...),
		Features:       append(append([]string(nil), base.Features...), name),
		Rows:           make([][]float64, n),
		Targets:        append([]float64(nil), base.Targets...),
		Source:         base.Source,
		AvailableAtUTC: base.AvailableAtUTC,
	}
	for r := 0; r < n; r++ {
		row := make([]float64, d+1)
		copy(row, base.Rows[r])
		row[d] = column[r]
		out.Rows[r] = row
	}
	return out, KILNE18StatusOK, ""
}

// KILNE18AddFeature performs one incremental Gram / cross-product update. It
// validates that the first len(base.Features) columns of the augmented matrix
// are exactly the same rows, row order, targets, feature order and scale that
// produced base (via the stored matrix digest), then computes only the new
// cross terms and diagonal entry and reuses the validated base statistics.
//
// A mismatch in row set, row order, scale or feature order is rejected as
// KILNE18StatusInvalid with a "row/identity/order/scale mismatch" reason.
func KILNE18AddFeature(base KILNE18Gram, augmented KILNE18Matrix, limits KILNE18Limits) (KILNE18Gram, KILNE18Status, string) {
	if !KILNE18kilne18LimitsOK(limits) {
		return KILNE18Gram{}, KILNE18StatusInvalid, "limits must be explicit, finite and positive"
	}
	status, reason := KILNE18kilne18ValidateMatrix(augmented, limits)
	if status != KILNE18StatusOK {
		return KILNE18Gram{}, status, reason
	}
	n := len(augmented.Rows)
	dNew := len(augmented.Features)
	d := len(base.Features)
	if base.Rows != n || dNew != d+1 {
		return KILNE18Gram{}, KILNE18StatusInvalid, "base Gram shape does not match augmented matrix"
	}
	if len(base.Gram) != d*d || len(base.Cross) != d || d < 1 {
		return KILNE18Gram{}, KILNE18StatusInvalid, "base Gram storage shape invalid"
	}
	for i := 0; i < d; i++ {
		if augmented.Features[i] != base.Features[i] {
			return KILNE18Gram{}, KILNE18StatusInvalid, "row/identity/order/scale mismatch: feature order differs"
		}
	}
	// The base projection digest binds rows, row IDs, targets, scale and the
	// base feature list/order to the sufficient statistics in base.
	if KILNE18kilne18DigestMatrix(augmented, d) != base.MatrixDigest {
		return KILNE18Gram{}, KILNE18StatusInvalid, "row/identity/order/scale mismatch: base projection differs from validated sufficient statistics"
	}
	// The augmented matrix validation already enforced the N*(d+1) and
	// MaxFeatures caps; guard d*d work for the inherited block as well.
	if int64(d) > limits.MaxWork/int64(d) {
		return KILNE18Gram{}, KILNE18StatusLimitExceeded, "work cap exceeded for d*d"
	}

	newGram := make([]float64, dNew*dNew)
	newCross := make([]float64, dNew)
	for i := 0; i < d; i++ {
		copy(newGram[i*dNew:i*dNew+d], base.Gram[i*d:i*d+d])
		newCross[i] = base.Cross[i]
	}

	// New off-diagonal cross terms between each base feature and the added
	// feature, the new diagonal, and the new target cross product.
	for i := 0; i < d; i++ {
		var sum float64
		for r := 0; r < n; r++ {
			prod := augmented.Rows[r][i] * augmented.Rows[r][d]
			if math.IsNaN(prod) || math.IsInf(prod, 0) {
				return KILNE18Gram{}, KILNE18StatusOverflow, "incremental cross term overflow"
			}
			sum += prod
			if math.IsNaN(sum) || math.IsInf(sum, 0) {
				return KILNE18Gram{}, KILNE18StatusOverflow, "incremental cross term accumulation overflow"
			}
		}
		newGram[i*dNew+d] = sum
		newGram[d*dNew+i] = sum
	}
	var diag float64
	var crossLast float64
	for r := 0; r < n; r++ {
		col := augmented.Rows[r][d]
		sq := col * col
		if math.IsNaN(sq) || math.IsInf(sq, 0) {
			return KILNE18Gram{}, KILNE18StatusOverflow, "incremental diagonal overflow"
		}
		diag += sq
		if math.IsNaN(diag) || math.IsInf(diag, 0) {
			return KILNE18Gram{}, KILNE18StatusOverflow, "incremental diagonal accumulation overflow"
		}
		term := col * augmented.Targets[r]
		if math.IsNaN(term) || math.IsInf(term, 0) {
			return KILNE18Gram{}, KILNE18StatusOverflow, "incremental target cross overflow"
		}
		crossLast += term
		if math.IsNaN(crossLast) || math.IsInf(crossLast, 0) {
			return KILNE18Gram{}, KILNE18StatusOverflow, "incremental target cross accumulation overflow"
		}
	}
	newGram[d*dNew+d] = diag
	newCross[d] = crossLast

	return KILNE18Gram{
		Rows:         n,
		Features:     append([]string(nil), augmented.Features...),
		MatrixDigest: KILNE18kilne18DigestMatrix(augmented, dNew),
		Gram:         newGram,
		Cross:        newCross,
	}, KILNE18StatusOK, ""
}

// KILNE18SolveGram solves (Gram + lambda*I) * beta = Cross with a checked
// Cholesky factorization. Non-positive or non-finite pivots return
// KILNE18StatusRankDeficient; a squared pivot ratio above MaxCondition returns
// KILNE18StatusIllConditioned; any non-finite intermediate returns
// KILNE18StatusOverflow. lambda must be finite and strictly positive.
func KILNE18SolveGram(gram KILNE18Gram, lambda float64, limits KILNE18Limits) (KILNE18Solution, KILNE18Status, string) {
	if !KILNE18kilne18LimitsOK(limits) {
		return KILNE18Solution{}, KILNE18StatusInvalid, "limits must be explicit, finite and positive"
	}
	if math.IsNaN(lambda) || math.IsInf(lambda, 0) || lambda <= 0 {
		return KILNE18Solution{}, KILNE18StatusInvalid, "lambda must be finite and positive"
	}
	d := len(gram.Features)
	if d < 1 || gram.Rows < 1 {
		return KILNE18Solution{}, KILNE18StatusInvalid, "Gram requires at least one row and one feature"
	}
	if d > limits.MaxFeatures {
		return KILNE18Solution{}, KILNE18StatusLimitExceeded, "feature cap exceeded"
	}
	if int64(d) > limits.MaxWork/int64(d) {
		return KILNE18Solution{}, KILNE18StatusLimitExceeded, "work cap exceeded for d*d"
	}
	if len(gram.Gram) != d*d || len(gram.Cross) != d {
		return KILNE18Solution{}, KILNE18StatusInvalid, "Gram storage shape invalid"
	}
	for _, v := range gram.Gram {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return KILNE18Solution{}, KILNE18StatusInvalid, "non-finite Gram entry"
		}
	}
	for _, v := range gram.Cross {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return KILNE18Solution{}, KILNE18StatusInvalid, "non-finite cross-product entry"
		}
	}

	// A = Gram + lambda*I; Cholesky computes lower-triangular L with A = L*L^T.
	a := make([]float64, d*d)
	copy(a, gram.Gram)
	for i := 0; i < d; i++ {
		v := a[i*d+i] + lambda
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return KILNE18Solution{}, KILNE18StatusOverflow, "regularized diagonal overflow"
		}
		a[i*d+i] = v
	}
	l := make([]float64, d*d)
	minPivot := math.Inf(1)
	maxPivot := 0.0
	for j := 0; j < d; j++ {
		// Diagonal entry L[j][j] first: A[j][j] - sum_{k<j} L[j][k]^2.
		diagSum := a[j*d+j]
		for k := 0; k < j; k++ {
			prod := l[j*d+k] * l[j*d+k]
			if math.IsNaN(prod) || math.IsInf(prod, 0) {
				return KILNE18Solution{}, KILNE18StatusOverflow, "Cholesky product overflow"
			}
			diagSum -= prod
			if math.IsNaN(diagSum) || math.IsInf(diagSum, 0) {
				return KILNE18Solution{}, KILNE18StatusOverflow, "Cholesky accumulation overflow"
			}
		}
		if math.IsNaN(diagSum) || math.IsInf(diagSum, 0) {
			return KILNE18Solution{}, KILNE18StatusOverflow, "Cholesky pivot overflow"
		}
		if diagSum <= 0 {
			return KILNE18Solution{}, KILNE18StatusRankDeficient, "Cholesky pivot non-positive"
		}
		pivot := math.Sqrt(diagSum)
		if math.IsNaN(pivot) || math.IsInf(pivot, 0) || pivot <= 0 {
			return KILNE18Solution{}, KILNE18StatusRankDeficient, "Cholesky pivot non-finite"
		}
		l[j*d+j] = pivot
		if pivot < minPivot {
			minPivot = pivot
		}
		if pivot > maxPivot {
			maxPivot = pivot
		}
		// Below-diagonal entries L[i][j] for i > j:
		// (A[i][j] - sum_{k<j} L[i][k]*L[j][k]) / L[j][j].
		for i := j + 1; i < d; i++ {
			sum := a[i*d+j]
			for k := 0; k < j; k++ {
				prod := l[i*d+k] * l[j*d+k]
				if math.IsNaN(prod) || math.IsInf(prod, 0) {
					return KILNE18Solution{}, KILNE18StatusOverflow, "Cholesky product overflow"
				}
				sum -= prod
				if math.IsNaN(sum) || math.IsInf(sum, 0) {
					return KILNE18Solution{}, KILNE18StatusOverflow, "Cholesky accumulation overflow"
				}
			}
			v := sum / pivot
			if math.IsNaN(v) || math.IsInf(v, 0) {
				return KILNE18Solution{}, KILNE18StatusOverflow, "Cholesky off-diagonal overflow"
			}
			l[i*d+j] = v
		}
	}
	ratio := maxPivot / minPivot
	condition := ratio * ratio
	if math.IsNaN(condition) || math.IsInf(condition, 0) || condition > limits.MaxCondition {
		return KILNE18Solution{}, KILNE18StatusIllConditioned, fmt.Sprintf("condition estimate %.6g exceeds cap %.6g", condition, limits.MaxCondition)
	}

	// Forward substitution: L * z = Cross.
	z := make([]float64, d)
	for i := 0; i < d; i++ {
		sum := gram.Cross[i]
		for k := 0; k < i; k++ {
			prod := l[i*d+k] * z[k]
			if math.IsNaN(prod) || math.IsInf(prod, 0) {
				return KILNE18Solution{}, KILNE18StatusOverflow, "forward substitution product overflow"
			}
			sum -= prod
			if math.IsNaN(sum) || math.IsInf(sum, 0) {
				return KILNE18Solution{}, KILNE18StatusOverflow, "forward substitution overflow"
			}
		}
		v := sum / l[i*d+i]
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return KILNE18Solution{}, KILNE18StatusOverflow, "forward substitution divide overflow"
		}
		z[i] = v
	}
	// Back substitution: L^T * beta = z.
	beta := make([]float64, d)
	for i := d - 1; i >= 0; i-- {
		sum := z[i]
		for k := i + 1; k < d; k++ {
			prod := l[k*d+i] * beta[k]
			if math.IsNaN(prod) || math.IsInf(prod, 0) {
				return KILNE18Solution{}, KILNE18StatusOverflow, "back substitution product overflow"
			}
			sum -= prod
			if math.IsNaN(sum) || math.IsInf(sum, 0) {
				return KILNE18Solution{}, KILNE18StatusOverflow, "back substitution overflow"
			}
		}
		v := sum / l[i*d+i]
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return KILNE18Solution{}, KILNE18StatusOverflow, "back substitution divide overflow"
		}
		beta[i] = v
	}

	return KILNE18Solution{
		Rows:              gram.Rows,
		Features:          append([]string(nil), gram.Features...),
		Beta:              beta,
		Lambda:            lambda,
		ConditionEstimate: condition,
		GramDigest:        hex.EncodeToString(gram.MatrixDigest[:]),
	}, KILNE18StatusOK, ""
}

// KILNE18FitDirect builds the Gram matrix from scratch and solves the ridge
// system. It is the direct reference for incremental solves.
func KILNE18FitDirect(m KILNE18Matrix, lambda float64, limits KILNE18Limits) (KILNE18Solution, KILNE18Status, string) {
	gram, status, reason := KILNE18BuildGram(m, limits)
	if status != KILNE18StatusOK {
		return KILNE18Solution{}, status, reason
	}
	return KILNE18SolveGram(gram, lambda, limits)
}

// KILNE18MaxAbsDiff returns the maximum absolute component difference between
// two equally sized vectors. The boolean is false when the lengths differ.
func KILNE18MaxAbsDiff(a, b []float64) (float64, bool) {
	if len(a) != len(b) {
		return 0, false
	}
	maxDiff := 0.0
	for i := range a {
		diff := math.Abs(a[i] - b[i])
		if math.IsNaN(diff) || math.IsInf(diff, 0) {
			return math.Inf(1), true
		}
		if diff > maxDiff {
			maxDiff = diff
		}
	}
	return maxDiff, true
}

// KILNE18WithinTolerance reports whether two vectors agree within the
// documented relative/absolute tolerance: |a-b| <= tol*max(1,|a|,|b|).
func KILNE18WithinTolerance(a, b []float64, tolerance float64) bool {
	if len(a) != len(b) {
		return false
	}
	if math.IsNaN(tolerance) || math.IsInf(tolerance, 0) || tolerance <= 0 {
		return false
	}
	for i := range a {
		diff := math.Abs(a[i] - b[i])
		if math.IsNaN(diff) || math.IsInf(diff, 0) {
			return false
		}
		scale := math.Max(1, math.Max(math.Abs(a[i]), math.Abs(b[i])))
		if diff > tolerance*scale {
			return false
		}
	}
	return true
}

// kilne18FormatFloat is a small deterministic formatter used in test failure
// diagnostics only; it is kept here so tests avoid fmt divergence.
func KILNE18kilne18FormatFloat(v float64) string {
	return strconv.FormatFloat(v, 'g', -1, 64)
}
