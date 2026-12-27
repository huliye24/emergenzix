// KILCG10 implements deterministic row-sharded dot-product reduction over
// globally centered and normalized vectors. It is an offline KIL numerical
// research primitive: it performs no filesystem, network, clock, market,
// account, model or command access.
//
// Normalization is global and explicit. KILCG10NormalizationCenteredUnitL2
// maps an active vector v to x_i = (v_i-mean)/sqrt(sum_j (v_j-mean)^2), so
// sum_i x_i^2 = 1 and the dot product of two such vectors is their Pearson
// correlation. KILCG10NormalizationStandardizedPopulation divides by the
// population standard deviation instead, so sum_i x_i^2 = support and the dot
// product is support times Pearson correlation. The two conventions are never
// mixed: vector identities bind the convention, and a pair with different
// conventions is rejected.
//
// Shards operate on the already globally normalized components. A shard never
// re-normalizes its own rows, and reconciliation adds the partial sums in
// ascending row order; it never averages shard correlations. Every partial
// sum and the final reduction use the Neumaier compensated summation
// convention recorded in each receipt as KILCG10SummationNeumaier.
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
	// KILCG10MaxRows bounds the number of rows in a vector and therefore the
	// work and memory of one shard or reconciliation.
	KILCG10MaxRows = 1 << 20

	// KILCG10MinRelativeSpread rejects a vector whose scaled root-mean-square
	// deviation is numerically indistinguishable from a constant vector.
	KILCG10MinRelativeSpread = 1e-15

	// KILCG10NormalizationTolerance is the tolerance used to verify the
	// squared norm of normalized components.
	KILCG10NormalizationTolerance = 1e-9

	// KILCG10AbsTolerance and KILCG10RelTolerance define the documented
	// equivalence test for comparing a shard reduction with the compensated
	// full-vector reference. They are comparison tolerances, not acceptance of
	// invalid arithmetic.
	KILCG10AbsTolerance = 1e-11
	KILCG10RelTolerance = 1e-11

	// KILCG10SummationNeumaier is the stable summation convention recorded in
	// partial receipts and final results.
	KILCG10SummationNeumaier = "neumaier-compensated-v1"
)

var (
	KILCG10ErrInvalid   = errors.New("KILCG10: INVALID evidence")
	KILCG10ErrUnknown   = errors.New("KILCG10: UNKNOWN degenerate or missing evidence")
	KILCG10ErrIdentity  = errors.New("KILCG10: identity or normalization conflict")
	KILCG10ErrCoverage  = errors.New("KILCG10: shard coverage conflict")
	KILCG10ErrNonFinite = errors.New("KILCG10: non-finite arithmetic")
)

// KILCG10Normalization identifies the documented global normalization.
type KILCG10Normalization uint8

const (
	// KILCG10NormalizationUnspecified is the zero value and is always rejected.
	KILCG10NormalizationUnspecified KILCG10Normalization = iota
	// KILCG10NormalizationCenteredUnitL2 means centered and scaled to unit L2
	// norm (Pearson inner product equivalence).
	KILCG10NormalizationCenteredUnitL2
	// KILCG10NormalizationStandardizedPopulation means centered and divided by
	// the population standard deviation.
	KILCG10NormalizationStandardizedPopulation
)

// KILCG10NormalizationValid reports whether n is a supported convention.
func KILCG10NormalizationValid(n KILCG10Normalization) bool {
	return n == KILCG10NormalizationCenteredUnitL2 || n == KILCG10NormalizationStandardizedPopulation
}

// KILCG10NormalizationLabel returns a stable label for the convention.
func KILCG10NormalizationLabel(n KILCG10Normalization) string {
	switch n {
	case KILCG10NormalizationCenteredUnitL2:
		return "centered-unit-l2"
	case KILCG10NormalizationStandardizedPopulation:
		return "standardized-population"
	default:
		return "unspecified"
	}
}

// KILCG10Add performs one Neumaier compensated-summation step and returns the
// updated running sum and compensation.
func KILCG10Add(sum, comp, value float64) (float64, float64) {
	t := sum + value
	if math.Abs(sum) >= math.Abs(value) {
		comp += (sum - t) + value
	} else {
		comp += (value - t) + sum
	}
	return t, comp
}

// KILCG10Equivalent reports whether got and want agree within the documented
// absolute/relative comparison tolerance.
func KILCG10Equivalent(got, want float64) bool {
	if math.IsNaN(got) || math.IsNaN(want) || math.IsInf(got, 0) || math.IsInf(want, 0) {
		return false
	}
	scale := math.Max(1, math.Max(math.Abs(got), math.Abs(want)))
	return math.Abs(got-want) <= KILCG10AbsTolerance+KILCG10RelTolerance*scale
}

// KILCG10WriteString writes a canonical length-prefixed string into h.
func KILCG10WriteString(h hash.Hash, s string) {
	var buf [8]byte
	binary.LittleEndian.PutUint64(buf[:], uint64(len(s)))
	_, _ = h.Write(buf[:])
	_, _ = h.Write([]byte(s))
}

// KILCG10WriteFloat writes the IEEE-754 bits of v in little-endian order.
func KILCG10WriteFloat(h hash.Hash, v float64) {
	var buf [8]byte
	binary.LittleEndian.PutUint64(buf[:], math.Float64bits(v))
	_, _ = h.Write(buf[:])
}

// KILCG10ComputeMaskDigest computes a stable digest of the effective sample
// mask (one bit per row, packed LSB first, plus the active count). Passing a
// nil mask is equivalent to an all-true mask and produces the same digest.
func KILCG10ComputeMaskDigest(n int, mask []bool) [32]byte {
	h := sha256.New()
	_, _ = h.Write([]byte("KILCG10MASK\x00v1\x00"))
	var buf [8]byte
	binary.LittleEndian.PutUint64(buf[:], uint64(n))
	_, _ = h.Write(buf[:])
	active := 0
	for i := 0; i < n; i++ {
		if mask[i] {
			active++
		}
	}
	binary.LittleEndian.PutUint64(buf[:], uint64(active))
	_, _ = h.Write(buf[:])
	for i := 0; i < n; i += 8 {
		var packed byte
		for j := 0; j < 8 && i+j < n; j++ {
			if mask[i+j] {
				packed |= 1 << uint(j)
			}
		}
		_, _ = h.Write([]byte{packed})
	}
	var out [32]byte
	copy(out[:], h.Sum(nil))
	return out
}

// KILCG10ComputeVectorDigest binds the vector identity, normalization,
// derived mean/scale, support, mask digest and every normalized component.
func KILCG10ComputeVectorDigest(id string, normalization KILCG10Normalization, n int, mean, scale float64, support int, maskDigest [32]byte, values []float64) [32]byte {
	h := sha256.New()
	_, _ = h.Write([]byte("KILCG10VEC\x00v1\x00"))
	KILCG10WriteString(h, id)
	_, _ = h.Write([]byte{byte(normalization)})
	var buf [8]byte
	binary.LittleEndian.PutUint64(buf[:], uint64(n))
	_, _ = h.Write(buf[:])
	KILCG10WriteFloat(h, mean)
	KILCG10WriteFloat(h, scale)
	binary.LittleEndian.PutUint64(buf[:], uint64(support))
	_, _ = h.Write(buf[:])
	_, _ = h.Write(maskDigest[:])
	for _, v := range values {
		KILCG10WriteFloat(h, v)
	}
	var out [32]byte
	copy(out[:], h.Sum(nil))
	return out
}

// KILCG10Vector is an immutable globally normalized vector. Its fields are
// unexported; every accessor returns a copy of any slice, so callers cannot
// mutate the normalized components, sample mask or identity through an alias.
type KILCG10Vector struct {
	id            string
	normalization KILCG10Normalization
	n             int
	mean          float64
	scale         float64
	support       int
	mask          []bool
	maskDigest    [32]byte
	values        []float64
	digest        [32]byte
}

// KILCG10NormalizeVector validates frozen caller-supplied raw rows and computes
// the global normalization. mask may be nil for a complete vector; otherwise it
// must have length len(raw) and true marks active rows. Inactive rows are
// ignored (including any non-finite raw value there) and normalize to zero.
// Active rows must be finite, at least two in number, and have non-degenerate
// spread. Degenerate or missing support is reported as KILCG10ErrUnknown;
// malformed or non-representable input is reported as KILCG10ErrInvalid.
func KILCG10NormalizeVector(id string, raw []float64, mask []bool, normalization KILCG10Normalization) (*KILCG10Vector, error) {
	if strings.TrimSpace(id) == "" {
		return nil, fmt.Errorf("%w: empty vector identity", KILCG10ErrInvalid)
	}
	if !KILCG10NormalizationValid(normalization) {
		return nil, fmt.Errorf("%w: normalization=%s", KILCG10ErrInvalid, KILCG10NormalizationLabel(normalization))
	}
	n := len(raw)
	if n <= 0 {
		return nil, fmt.Errorf("%w: empty raw vector", KILCG10ErrInvalid)
	}
	if n > KILCG10MaxRows {
		return nil, fmt.Errorf("%w: rows=%d exceeds cap %d", KILCG10ErrInvalid, n, KILCG10MaxRows)
	}
	active := make([]bool, n)
	if mask != nil {
		if len(mask) != n {
			return nil, fmt.Errorf("%w: mask length=%d want=%d", KILCG10ErrInvalid, len(mask), n)
		}
		copy(active, mask)
	} else {
		for i := range active {
			active[i] = true
		}
	}

	support := 0
	maxAbs := 0.0
	for i := 0; i < n; i++ {
		if !active[i] {
			continue
		}
		v := raw[i]
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return nil, fmt.Errorf("%w: non-finite active raw value at row %d", KILCG10ErrInvalid, i)
		}
		support++
		if a := math.Abs(v); a > maxAbs {
			maxAbs = a
		}
	}
	if support == 0 {
		return nil, fmt.Errorf("%w: no active rows", KILCG10ErrUnknown)
	}
	if support < 2 {
		return nil, fmt.Errorf("%w: degenerate support=%d", KILCG10ErrUnknown, support)
	}
	if maxAbs == 0 {
		return nil, fmt.Errorf("%w: zero-variance constant vector", KILCG10ErrUnknown)
	}

	// Work in scaled coordinates s_i = raw_i/maxAbs, in [-1,1]. Summing and
	// squaring s_i cannot overflow, and the scale maxAbs cancels out of the
	// normalized components. The original-unit mean and scale are formed only
	// after every derived value is checked.
	sum, comp := 0.0, 0.0
	for i := 0; i < n; i++ {
		if !active[i] {
			continue
		}
		sum, comp = KILCG10Add(sum, comp, raw[i]/maxAbs)
	}
	meanS := (sum + comp) / float64(support)
	if math.IsNaN(meanS) || math.IsInf(meanS, 0) {
		return nil, fmt.Errorf("%w: scaled mean is not finite", KILCG10ErrNonFinite)
	}
	// The mathematical mean of values in [-1,1] lies in [-1,1]; clamping only
	// guards the final rounding so meanS*maxAbs stays representable.
	if meanS > 1 {
		meanS = 1
	} else if meanS < -1 {
		meanS = -1
	}

	sumSq, compSq := 0.0, 0.0
	for i := 0; i < n; i++ {
		if !active[i] {
			continue
		}
		d := raw[i]/maxAbs - meanS
		term := d * d
		if math.IsNaN(term) || math.IsInf(term, 0) {
			return nil, fmt.Errorf("%w: scaled squared deviation at row %d", KILCG10ErrNonFinite, i)
		}
		sumSq, compSq = KILCG10Add(sumSq, compSq, term)
	}
	sumSq += compSq
	if math.IsNaN(sumSq) || math.IsInf(sumSq, 0) {
		return nil, fmt.Errorf("%w: scaled variance is not finite", KILCG10ErrNonFinite)
	}
	if sumSq <= 0 {
		return nil, fmt.Errorf("%w: zero-variance constant vector", KILCG10ErrUnknown)
	}
	rmsS := math.Sqrt(sumSq / float64(support))
	if rmsS <= KILCG10MinRelativeSpread {
		return nil, fmt.Errorf("%w: degenerate relative spread=%g", KILCG10ErrUnknown, rmsS)
	}
	scaleS := math.Sqrt(sumSq)
	expectedNormSq := 1.0
	if normalization == KILCG10NormalizationStandardizedPopulation {
		scaleS = math.Sqrt(sumSq / float64(support))
		expectedNormSq = float64(support)
	}
	if !(scaleS > 0) || math.IsNaN(scaleS) || math.IsInf(scaleS, 0) {
		return nil, fmt.Errorf("%w: scaled spread is not finite", KILCG10ErrNonFinite)
	}

	values := make([]float64, n)
	normSq, normComp := 0.0, 0.0
	for i := 0; i < n; i++ {
		if !active[i] {
			continue
		}
		v := (raw[i]/maxAbs - meanS) / scaleS
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return nil, fmt.Errorf("%w: normalized component at row %d", KILCG10ErrNonFinite, i)
		}
		values[i] = v
		term := v * v
		if math.IsNaN(term) || math.IsInf(term, 0) {
			return nil, fmt.Errorf("%w: normalized square at row %d", KILCG10ErrNonFinite, i)
		}
		normSq, normComp = KILCG10Add(normSq, normComp, term)
	}
	normSq += normComp
	if math.Abs(normSq-expectedNormSq) > KILCG10NormalizationTolerance*(1+expectedNormSq) {
		return nil, fmt.Errorf("%w: normalized squared norm=%g expected=%g", KILCG10ErrInvalid, normSq, expectedNormSq)
	}

	mean := meanS * maxAbs
	scale := scaleS * maxAbs
	if math.IsNaN(mean) || math.IsInf(mean, 0) || math.IsNaN(scale) || math.IsInf(scale, 0) || !(scale > 0) {
		return nil, fmt.Errorf("%w: derived mean/scale is not finite representable", KILCG10ErrInvalid)
	}

	maskDigest := KILCG10ComputeMaskDigest(n, active)
	digest := KILCG10ComputeVectorDigest(id, normalization, n, mean, scale, support, maskDigest, values)
	return &KILCG10Vector{
		id:            id,
		normalization: normalization,
		n:             n,
		mean:          mean,
		scale:         scale,
		support:       support,
		mask:          active,
		maskDigest:    maskDigest,
		values:        values,
		digest:        digest,
	}, nil
}

// KILCG10ID returns the caller-supplied identity bound into the vector.
func (v *KILCG10Vector) KILCG10ID() string {
	if v == nil {
		return ""
	}
	return v.id
}

// KILCG10Normalization returns the declared global normalization.
func (v *KILCG10Vector) KILCG10Normalization() KILCG10Normalization {
	if v == nil {
		return KILCG10NormalizationUnspecified
	}
	return v.normalization
}

// KILCG10Len returns the global row count.
func (v *KILCG10Vector) KILCG10Len() int {
	if v == nil {
		return 0
	}
	return v.n
}

// KILCG10Mean returns the derived original-unit mean.
func (v *KILCG10Vector) KILCG10Mean() float64 {
	if v == nil {
		return 0
	}
	return v.mean
}

// KILCG10Scale returns the derived original-unit normalization divisor.
func (v *KILCG10Vector) KILCG10Scale() float64 {
	if v == nil {
		return 0
	}
	return v.scale
}

// KILCG10Support returns the number of active rows.
func (v *KILCG10Vector) KILCG10Support() int {
	if v == nil {
		return 0
	}
	return v.support
}

// KILCG10Mask returns a copy of the effective sample mask.
func (v *KILCG10Vector) KILCG10Mask() []bool {
	if v == nil {
		return nil
	}
	return append([]bool(nil), v.mask...)
}

// KILCG10MaskDigest returns the stable digest of the effective sample mask.
func (v *KILCG10Vector) KILCG10MaskDigest() [32]byte {
	if v == nil {
		return [32]byte{}
	}
	return v.maskDigest
}

// KILCG10Values returns a copy of the globally normalized components.
func (v *KILCG10Vector) KILCG10Values() []float64 {
	if v == nil {
		return nil
	}
	return append([]float64(nil), v.values...)
}

// KILCG10Digest returns the stable identity digest of the vector.
func (v *KILCG10Vector) KILCG10Digest() [32]byte {
	if v == nil {
		return [32]byte{}
	}
	return v.digest
}

// KILCG10ValidatePair checks that a and b share length, normalization, sample
// mask and support, so their dot product is a well-defined matched-pair inner
// product. It never mixes normalization conventions.
func KILCG10ValidatePair(a, b *KILCG10Vector) error {
	if a == nil || b == nil {
		return fmt.Errorf("%w: nil vector", KILCG10ErrInvalid)
	}
	if len(a.values) != a.n || len(b.values) != b.n || len(a.mask) != a.n || len(b.mask) != b.n {
		return fmt.Errorf("%w: inconsistent vector storage", KILCG10ErrInvalid)
	}
	if a.n <= 0 || a.n > KILCG10MaxRows {
		return fmt.Errorf("%w: vector length=%d", KILCG10ErrInvalid, a.n)
	}
	if a.n != b.n {
		return fmt.Errorf("%w: lengths a=%d b=%d", KILCG10ErrIdentity, a.n, b.n)
	}
	if a.normalization != b.normalization {
		return fmt.Errorf("%w: normalization a=%s b=%s", KILCG10ErrIdentity,
			KILCG10NormalizationLabel(a.normalization), KILCG10NormalizationLabel(b.normalization))
	}
	if a.support != b.support || a.maskDigest != b.maskDigest {
		return fmt.Errorf("%w: sample mask/support differs", KILCG10ErrIdentity)
	}
	for i := 0; i < a.n; i++ {
		if a.mask[i] != b.mask[i] {
			return fmt.Errorf("%w: sample mask differs at row %d", KILCG10ErrIdentity, i)
		}
	}
	return nil
}

// KILCG10Receipt is a partial dot-product receipt for one contiguous row range.
// KILCG10Partial is the Neumaier-compensated sum over that range using the
// global normalization; KILCG10Support is the number of active rows in the
// range. Receipts are value data; reconciliation re-validates every field.
type KILCG10Receipt struct {
	KILCG10Start         int
	KILCG10End           int
	KILCG10Support       int
	KILCG10Partial       float64
	KILCG10VectorA       string
	KILCG10VectorADigest [32]byte
	KILCG10VectorB       string
	KILCG10VectorBDigest [32]byte
	KILCG10Norm          KILCG10Normalization
	KILCG10N             int
	KILCG10MaskDigest    [32]byte
	KILCG10Convention    string
}

// KILCG10ComputeShard reduces rows [start,end) of a matched pair using their
// global normalized components and returns a receipt. The range must be
// non-empty, in bounds and contain at least one active row. No per-shard
// normalization is performed.
func KILCG10ComputeShard(a, b *KILCG10Vector, start, end int) (KILCG10Receipt, error) {
	if err := KILCG10ValidatePair(a, b); err != nil {
		return KILCG10Receipt{}, err
	}
	if start < 0 || end > a.n || start >= end {
		return KILCG10Receipt{}, fmt.Errorf("%w: range [%d,%d) for n=%d", KILCG10ErrCoverage, start, end, a.n)
	}
	sum, comp := 0.0, 0.0
	support := 0
	for i := start; i < end; i++ {
		if !a.mask[i] {
			continue
		}
		term := a.values[i] * b.values[i]
		if math.IsNaN(term) || math.IsInf(term, 0) {
			return KILCG10Receipt{}, fmt.Errorf("%w: product at row %d", KILCG10ErrNonFinite, i)
		}
		sum, comp = KILCG10Add(sum, comp, term)
		support++
	}
	if support == 0 {
		return KILCG10Receipt{}, fmt.Errorf("%w: range [%d,%d) contains no active rows", KILCG10ErrUnknown, start, end)
	}
	partial := sum + comp
	if math.IsNaN(partial) || math.IsInf(partial, 0) {
		return KILCG10Receipt{}, fmt.Errorf("%w: partial sum for range [%d,%d)", KILCG10ErrNonFinite, start, end)
	}
	return KILCG10Receipt{
		KILCG10Start:         start,
		KILCG10End:           end,
		KILCG10Support:       support,
		KILCG10Partial:       partial,
		KILCG10VectorA:       a.id,
		KILCG10VectorADigest: a.digest,
		KILCG10VectorB:       b.id,
		KILCG10VectorBDigest: b.digest,
		KILCG10Norm:          a.normalization,
		KILCG10N:             a.n,
		KILCG10MaskDigest:    a.maskDigest,
		KILCG10Convention:    KILCG10SummationNeumaier,
	}, nil
}

// KILCG10Result is the reconciled full-vector dot product.
type KILCG10Result struct {
	KILCG10Sum           float64
	KILCG10N             int
	KILCG10Support       int
	KILCG10Shards        int
	KILCG10Norm          KILCG10Normalization
	KILCG10VectorA       string
	KILCG10VectorB       string
	KILCG10VectorADigest [32]byte
	KILCG10VectorBDigest [32]byte
	KILCG10MaskDigest    [32]byte
	KILCG10Convention    string
	KILCG10ReceiptDigest [32]byte
}

// KILCG10ComputeReceiptDigest binds the ordered receipt chain and final sum.
func KILCG10ComputeReceiptDigest(a, b *KILCG10Vector, receipts []KILCG10Receipt, sum float64) [32]byte {
	h := sha256.New()
	_, _ = h.Write([]byte("KILCG10RECEIPTS\x00v1\x00"))
	KILCG10WriteString(h, a.id)
	_, _ = h.Write(a.digest[:])
	KILCG10WriteString(h, b.id)
	_, _ = h.Write(b.digest[:])
	_, _ = h.Write([]byte{byte(a.normalization)})
	var buf [8]byte
	binary.LittleEndian.PutUint64(buf[:], uint64(a.n))
	_, _ = h.Write(buf[:])
	_, _ = h.Write(a.maskDigest[:])
	KILCG10WriteString(h, KILCG10SummationNeumaier)
	binary.LittleEndian.PutUint64(buf[:], uint64(len(receipts)))
	_, _ = h.Write(buf[:])
	for _, r := range receipts {
		binary.LittleEndian.PutUint64(buf[:], uint64(r.KILCG10Start))
		_, _ = h.Write(buf[:])
		binary.LittleEndian.PutUint64(buf[:], uint64(r.KILCG10End))
		_, _ = h.Write(buf[:])
		binary.LittleEndian.PutUint64(buf[:], uint64(r.KILCG10Support))
		_, _ = h.Write(buf[:])
		KILCG10WriteFloat(h, r.KILCG10Partial)
		KILCG10WriteString(h, r.KILCG10VectorA)
		_, _ = h.Write(r.KILCG10VectorADigest[:])
		KILCG10WriteString(h, r.KILCG10VectorB)
		_, _ = h.Write(r.KILCG10VectorBDigest[:])
		_, _ = h.Write([]byte{byte(r.KILCG10Norm)})
		KILCG10WriteString(h, r.KILCG10Convention)
	}
	KILCG10WriteFloat(h, sum)
	var out [32]byte
	copy(out[:], h.Sum(nil))
	return out
}

// KILCG10Reconcile validates an ordered shard chain and adds the partial sums
// in ascending row order with Neumaier compensation. Receipts must cover rows
// [0,n) exactly once with no gap, overlap, duplicate, out-of-order range or
// identity conflict. The result is inserted in ascending row order; shard
// correlations are never averaged or re-normalized.
func KILCG10Reconcile(a, b *KILCG10Vector, receipts []KILCG10Receipt) (KILCG10Result, error) {
	if err := KILCG10ValidatePair(a, b); err != nil {
		return KILCG10Result{}, err
	}
	if len(receipts) == 0 {
		return KILCG10Result{}, fmt.Errorf("%w: no receipts", KILCG10ErrCoverage)
	}
	if len(receipts) > a.n {
		return KILCG10Result{}, fmt.Errorf("%w: receipts=%d exceed rows=%d", KILCG10ErrCoverage, len(receipts), a.n)
	}
	cursor := 0
	totalSupport := 0
	sum, comp := 0.0, 0.0
	for idx, r := range receipts {
		if r.KILCG10Start != cursor {
			return KILCG10Result{}, fmt.Errorf("%w: receipt %d starts at %d want %d", KILCG10ErrCoverage, idx, r.KILCG10Start, cursor)
		}
		if r.KILCG10Start < 0 || r.KILCG10End <= r.KILCG10Start || r.KILCG10End > a.n {
			return KILCG10Result{}, fmt.Errorf("%w: receipt %d range [%d,%d)", KILCG10ErrCoverage, idx, r.KILCG10Start, r.KILCG10End)
		}
		if r.KILCG10VectorA != a.id || r.KILCG10VectorADigest != a.digest ||
			r.KILCG10VectorB != b.id || r.KILCG10VectorBDigest != b.digest {
			return KILCG10Result{}, fmt.Errorf("%w: receipt %d does not bind the expected vector pair", KILCG10ErrIdentity, idx)
		}
		if r.KILCG10Norm != a.normalization || r.KILCG10N != a.n || r.KILCG10MaskDigest != a.maskDigest {
			return KILCG10Result{}, fmt.Errorf("%w: receipt %d metadata mismatch", KILCG10ErrIdentity, idx)
		}
		if r.KILCG10Convention != KILCG10SummationNeumaier {
			return KILCG10Result{}, fmt.Errorf("%w: receipt %d summation convention %q", KILCG10ErrIdentity, idx, r.KILCG10Convention)
		}
		if math.IsNaN(r.KILCG10Partial) || math.IsInf(r.KILCG10Partial, 0) {
			return KILCG10Result{}, fmt.Errorf("%w: receipt %d partial sum", KILCG10ErrNonFinite, idx)
		}
		expectedSupport := 0
		for i := r.KILCG10Start; i < r.KILCG10End; i++ {
			if a.mask[i] {
				expectedSupport++
			}
		}
		if expectedSupport == 0 {
			return KILCG10Result{}, fmt.Errorf("%w: receipt %d range has no active rows", KILCG10ErrUnknown, idx)
		}
		if r.KILCG10Support != expectedSupport {
			return KILCG10Result{}, fmt.Errorf("%w: receipt %d support=%d want %d", KILCG10ErrIdentity, idx, r.KILCG10Support, expectedSupport)
		}
		sum, comp = KILCG10Add(sum, comp, r.KILCG10Partial)
		totalSupport += expectedSupport
		cursor = r.KILCG10End
	}
	if cursor != a.n {
		return KILCG10Result{}, fmt.Errorf("%w: covered [0,%d) want [0,%d)", KILCG10ErrCoverage, cursor, a.n)
	}
	if totalSupport != a.support || totalSupport != b.support {
		return KILCG10Result{}, fmt.Errorf("%w: support=%d want %d", KILCG10ErrCoverage, totalSupport, a.support)
	}
	total := sum + comp
	if math.IsNaN(total) || math.IsInf(total, 0) {
		return KILCG10Result{}, fmt.Errorf("%w: reconciled sum", KILCG10ErrNonFinite)
	}
	return KILCG10Result{
		KILCG10Sum:           total,
		KILCG10N:             a.n,
		KILCG10Support:       totalSupport,
		KILCG10Shards:        len(receipts),
		KILCG10Norm:          a.normalization,
		KILCG10VectorA:       a.id,
		KILCG10VectorB:       b.id,
		KILCG10VectorADigest: a.digest,
		KILCG10VectorBDigest: b.digest,
		KILCG10MaskDigest:    a.maskDigest,
		KILCG10Convention:    KILCG10SummationNeumaier,
		KILCG10ReceiptDigest: KILCG10ComputeReceiptDigest(a, b, receipts, total),
	}, nil
}

// KILCG10FullDot is the full-vector compensated reference reduction over the
// globally normalized components.
func KILCG10FullDot(a, b *KILCG10Vector) (float64, error) {
	if err := KILCG10ValidatePair(a, b); err != nil {
		return 0, err
	}
	sum, comp := 0.0, 0.0
	for i := 0; i < a.n; i++ {
		if !a.mask[i] {
			continue
		}
		term := a.values[i] * b.values[i]
		if math.IsNaN(term) || math.IsInf(term, 0) {
			return 0, fmt.Errorf("%w: product at row %d", KILCG10ErrNonFinite, i)
		}
		sum, comp = KILCG10Add(sum, comp, term)
	}
	total := sum + comp
	if math.IsNaN(total) || math.IsInf(total, 0) {
		return 0, fmt.Errorf("%w: full-vector sum", KILCG10ErrNonFinite)
	}
	return total, nil
}

// KILCG10PairTiledDot computes the full-vector dot product by processing rows
// in tiles and combining per-tile Neumaier sums with an outer Neumaier sum.
// Normalization remains global; tiling only changes the deterministic
// reduction order and is provided as a same-work comparison baseline.
func KILCG10PairTiledDot(a, b *KILCG10Vector, tileRows int) (float64, error) {
	if err := KILCG10ValidatePair(a, b); err != nil {
		return 0, err
	}
	if tileRows <= 0 || tileRows > a.n {
		return 0, fmt.Errorf("%w: tileRows=%d for n=%d", KILCG10ErrInvalid, tileRows, a.n)
	}
	outer, outerComp := 0.0, 0.0
	for start := 0; start < a.n; start += tileRows {
		end := start + tileRows
		if end > a.n {
			end = a.n
		}
		inner, innerComp := 0.0, 0.0
		for i := start; i < end; i++ {
			if !a.mask[i] {
				continue
			}
			term := a.values[i] * b.values[i]
			if math.IsNaN(term) || math.IsInf(term, 0) {
				return 0, fmt.Errorf("%w: product at row %d", KILCG10ErrNonFinite, i)
			}
			inner, innerComp = KILCG10Add(inner, innerComp, term)
		}
		outer, outerComp = KILCG10Add(outer, outerComp, inner+innerComp)
	}
	total := outer + outerComp
	if math.IsNaN(total) || math.IsInf(total, 0) {
		return 0, fmt.Errorf("%w: tiled sum", KILCG10ErrNonFinite)
	}
	return total, nil
}
