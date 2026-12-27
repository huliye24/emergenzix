package strategy

import (
	"errors"
	"math"
	"testing"
)

func KILCG10kilcg10TestRaw(n, seed int) []float64 {
	out := make([]float64, n)
	for i := range out {
		x := float64(i) + 1
		out[i] = 2.5*math.Sin(x*0.37+float64(seed)*1.13) + 0.7*math.Cos(x*0.11-float64(seed)*0.43)
	}
	return out
}

func KILCG10kilcg10TestActive(mask []bool, n int) []bool {
	if mask == nil {
		mask = make([]bool, n)
		for i := range mask {
			mask[i] = true
		}
	}
	return mask
}

// kilcg10TestRef computes an independent naive mean/scale and normalized
// values for the active rows.
func KILCG10kilcg10TestRef(raw []float64, mask []bool, norm KILCG10Normalization) (mean, scale float64, values []float64) {
	n := len(raw)
	mask = KILCG10kilcg10TestActive(mask, n)
	support := 0
	sum := 0.0
	for i := 0; i < n; i++ {
		if mask[i] {
			support++
			sum += raw[i]
		}
	}
	mean = sum / float64(support)
	ss := 0.0
	for i := 0; i < n; i++ {
		if mask[i] {
			d := raw[i] - mean
			ss += d * d
		}
	}
	if norm == KILCG10NormalizationStandardizedPopulation {
		scale = math.Sqrt(ss / float64(support))
	} else {
		scale = math.Sqrt(ss)
	}
	values = make([]float64, n)
	for i := 0; i < n; i++ {
		if mask[i] {
			values[i] = (raw[i] - mean) / scale
		}
	}
	return mean, scale, values
}

func KILCG10kilcg10TestClose(got, want, tol float64) bool {
	scale := math.Max(1, math.Max(math.Abs(got), math.Abs(want)))
	return math.Abs(got-want) <= tol*scale
}

func KILCG10kilcg10TestCheckVector(t *testing.T, v *KILCG10Vector, raw []float64, mask []bool, norm KILCG10Normalization) {
	t.Helper()
	mask = KILCG10kilcg10TestActive(mask, len(raw))
	refMean, refScale, refValues := KILCG10kilcg10TestRef(raw, mask, norm)
	if !KILCG10kilcg10TestClose(v.KILCG10Mean(), refMean, 1e-9) {
		t.Fatalf("mean=%g want %g", v.KILCG10Mean(), refMean)
	}
	if !KILCG10kilcg10TestClose(v.KILCG10Scale(), refScale, 1e-9) {
		t.Fatalf("scale=%g want %g", v.KILCG10Scale(), refScale)
	}
	got := v.KILCG10Values()
	if len(got) != len(raw) {
		t.Fatalf("values len=%d want %d", len(got), len(raw))
	}
	for i := range raw {
		if !mask[i] {
			if got[i] != 0 {
				t.Fatalf("inactive value[%d]=%g want 0", i, got[i])
			}
			continue
		}
		if !KILCG10kilcg10TestClose(got[i], refValues[i], 1e-9) {
			t.Fatalf("value[%d]=%g want %g", i, got[i], refValues[i])
		}
	}
}

func TestKILCG10NormalizationMatchesIndependentReference(t *testing.T) {
	const n = 40
	rawA := KILCG10kilcg10TestRaw(n, 1)
	rawB := KILCG10kilcg10TestRaw(n, 2)
	mask := make([]bool, n)
	for i := range mask {
		mask[i] = i%5 != 3
	}
	support := 0
	for _, ok := range mask {
		if ok {
			support++
		}
	}

	var unitDot float64
	for _, norm := range []KILCG10Normalization{
		KILCG10NormalizationCenteredUnitL2,
		KILCG10NormalizationStandardizedPopulation,
	} {
		a, err := KILCG10NormalizeVector("factor-a", rawA, mask, norm)
		if err != nil {
			t.Fatalf("normalize a (%s): %v", KILCG10NormalizationLabel(norm), err)
		}
		b, err := KILCG10NormalizeVector("factor-b", rawB, mask, norm)
		if err != nil {
			t.Fatalf("normalize b (%s): %v", KILCG10NormalizationLabel(norm), err)
		}
		if a.KILCG10ID() != "factor-a" || b.KILCG10ID() != "factor-b" {
			t.Fatalf("identities not preserved")
		}
		if a.KILCG10Normalization() != norm || b.KILCG10Normalization() != norm {
			t.Fatalf("normalization not preserved")
		}
		if a.KILCG10Len() != n || a.KILCG10Support() != support {
			t.Fatalf("len/support mismatch: %d/%d", a.KILCG10Len(), a.KILCG10Support())
		}
		KILCG10kilcg10TestCheckVector(t, a, rawA, mask, norm)
		KILCG10kilcg10TestCheckVector(t, b, rawB, mask, norm)

		// Independent dot reference.
		_, _, refA := KILCG10kilcg10TestRef(rawA, mask, norm)
		_, _, refB := KILCG10kilcg10TestRef(rawB, mask, norm)
		want := 0.0
		for i := 0; i < n; i++ {
			if mask[i] {
				want += refA[i] * refB[i]
			}
		}
		got, err := KILCG10FullDot(a, b)
		if err != nil {
			t.Fatalf("FullDot (%s): %v", KILCG10NormalizationLabel(norm), err)
		}
		if !KILCG10kilcg10TestClose(got, want, 1e-9) {
			t.Fatalf("dot (%s)=%g want %g", KILCG10NormalizationLabel(norm), got, want)
		}
		if norm == KILCG10NormalizationCenteredUnitL2 {
			unitDot = got
		} else if !KILCG10kilcg10TestClose(got, float64(support)*unitDot, 1e-9) {
			t.Fatalf("population dot=%g want support*unit=%g", got, float64(support)*unitDot)
		}
	}
}

func TestKILCG10ValidationUnknownAndImmutability(t *testing.T) {
	const n = 6
	raw := KILCG10kilcg10TestRaw(n, 3)

	tests := []struct {
		name string
		run  func() error
		want error
	}{
		{
			name: "empty id",
			run: func() error {
				_, err := KILCG10NormalizeVector("", raw, nil, KILCG10NormalizationCenteredUnitL2)
				return err
			},
			want: KILCG10ErrInvalid,
		},
		{
			name: "unspecified normalization",
			run: func() error {
				_, err := KILCG10NormalizeVector("v", raw, nil, KILCG10NormalizationUnspecified)
				return err
			},
			want: KILCG10ErrInvalid,
		},
		{
			name: "empty raw",
			run: func() error {
				_, err := KILCG10NormalizeVector("v", nil, nil, KILCG10NormalizationCenteredUnitL2)
				return err
			},
			want: KILCG10ErrInvalid,
		},
		{
			name: "mask length mismatch",
			run: func() error {
				_, err := KILCG10NormalizeVector("v", raw, make([]bool, n-1), KILCG10NormalizationCenteredUnitL2)
				return err
			},
			want: KILCG10ErrInvalid,
		},
		{
			name: "active nan",
			run: func() error {
				bad := append([]float64(nil), raw...)
				bad[2] = math.NaN()
				_, err := KILCG10NormalizeVector("v", bad, nil, KILCG10NormalizationCenteredUnitL2)
				return err
			},
			want: KILCG10ErrInvalid,
		},
		{
			name: "active inf",
			run: func() error {
				bad := append([]float64(nil), raw...)
				bad[4] = math.Inf(-1)
				_, err := KILCG10NormalizeVector("v", bad, nil, KILCG10NormalizationCenteredUnitL2)
				return err
			},
			want: KILCG10ErrInvalid,
		},
		{
			name: "support one",
			run: func() error {
				mask := make([]bool, n)
				mask[0] = true
				_, err := KILCG10NormalizeVector("v", raw, mask, KILCG10NormalizationCenteredUnitL2)
				return err
			},
			want: KILCG10ErrUnknown,
		},
		{
			name: "zero support",
			run: func() error {
				_, err := KILCG10NormalizeVector("v", raw, make([]bool, n), KILCG10NormalizationCenteredUnitL2)
				return err
			},
			want: KILCG10ErrUnknown,
		},
		{
			name: "constant active vector",
			run: func() error {
				constant := []float64{0.25, 0.25, 0.25, 0.25}
				_, err := KILCG10NormalizeVector("v", constant, nil, KILCG10NormalizationCenteredUnitL2)
				return err
			},
			want: KILCG10ErrUnknown,
		},
		{
			name: "numerically constant active vector",
			run: func() error {
				near := []float64{1, 1 + 3e-16, 1, 1 + 3e-16}
				_, err := KILCG10NormalizeVector("v", near, nil, KILCG10NormalizationCenteredUnitL2)
				return err
			},
			want: KILCG10ErrUnknown,
		},
		{
			name: "row cap",
			run: func() error {
				big := make([]float64, KILCG10MaxRows+1)
				_, err := KILCG10NormalizeVector("v", big, nil, KILCG10NormalizationCenteredUnitL2)
				return err
			},
			want: KILCG10ErrInvalid,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if err := tc.run(); !errors.Is(err, tc.want) {
				t.Fatalf("error=%v want %v", err, tc.want)
			}
		})
	}

	// Inactive rows are ignored, including non-finite raw values there, and
	// normalize to zero.
	rawWithNaN := append([]float64(nil), raw...)
	rawWithNaN[1] = math.NaN()
	mask := []bool{true, false, true, true, false, true}
	vec, err := KILCG10NormalizeVector("masked", rawWithNaN, mask, KILCG10NormalizationCenteredUnitL2)
	if err != nil {
		t.Fatalf("inactive non-finite raw value rejected: %v", err)
	}
	if vec.KILCG10Support() != 4 {
		t.Fatalf("support=%d want 4", vec.KILCG10Support())
	}
	if got := vec.KILCG10Values(); got[1] != 0 || got[4] != 0 {
		t.Fatalf("inactive normalized values = %g,%g want 0", got[1], got[4])
	}

	// Input and output alias mutation must not change the vector.
	beforeDigest := vec.KILCG10Digest()
	beforeValues := vec.KILCG10Values()
	rawWithNaN[0] = 1e9
	mask[0] = false
	gotMask := vec.KILCG10Mask()
	gotMask[0] = false
	gotValues := vec.KILCG10Values()
	gotValues[0] = 1e9
	if vec.KILCG10Support() != 4 {
		t.Fatalf("support changed after alias mutation")
	}
	if vec.KILCG10Digest() != beforeDigest {
		t.Fatalf("digest changed after alias mutation")
	}
	if vec.KILCG10Values()[0] != beforeValues[0] {
		t.Fatalf("values changed after alias mutation")
	}
	if !vec.KILCG10Mask()[0] {
		t.Fatalf("mask changed after alias mutation")
	}

	// A nil mask and an explicit all-true mask have the same effective
	// identity.
	allTrue := make([]bool, n)
	for i := range allTrue {
		allTrue[i] = true
	}
	a, err := KILCG10NormalizeVector("same", raw, nil, KILCG10NormalizationCenteredUnitL2)
	if err != nil {
		t.Fatal(err)
	}
	b, err := KILCG10NormalizeVector("same", raw, allTrue, KILCG10NormalizationCenteredUnitL2)
	if err != nil {
		t.Fatal(err)
	}
	if a.KILCG10Digest() != b.KILCG10Digest() || a.KILCG10MaskDigest() != b.KILCG10MaskDigest() {
		t.Fatalf("nil and all-true masks should have the same effective identity")
	}

	// Identity sensitivity.
	otherID, err := KILCG10NormalizeVector("other", raw, nil, KILCG10NormalizationCenteredUnitL2)
	if err != nil {
		t.Fatal(err)
	}
	otherNorm, err := KILCG10NormalizeVector("same", raw, nil, KILCG10NormalizationStandardizedPopulation)
	if err != nil {
		t.Fatal(err)
	}
	otherMask, err := KILCG10NormalizeVector("same", raw, []bool{true, true, false, true, true, true}, KILCG10NormalizationCenteredUnitL2)
	if err != nil {
		t.Fatal(err)
	}
	if a.KILCG10Digest() == otherID.KILCG10Digest() {
		t.Fatalf("id is not bound into digest")
	}
	if a.KILCG10Digest() == otherNorm.KILCG10Digest() {
		t.Fatalf("normalization is not bound into digest")
	}
	if a.KILCG10Digest() == otherMask.KILCG10Digest() {
		t.Fatalf("mask is not bound into digest")
	}
}

func TestKILCG10UnevenShardsReconcile(t *testing.T) {
	const n = 23
	a, err := KILCG10NormalizeVector("a", KILCG10kilcg10TestRaw(n, 4), nil, KILCG10NormalizationCenteredUnitL2)
	if err != nil {
		t.Fatal(err)
	}
	b, err := KILCG10NormalizeVector("b", KILCG10kilcg10TestRaw(n, 5), nil, KILCG10NormalizationCenteredUnitL2)
	if err != nil {
		t.Fatal(err)
	}
	ranges := [][2]int{{0, 2}, {2, 7}, {7, 8}, {8, 23}}
	receipts := make([]KILCG10Receipt, len(ranges))
	for i, rg := range ranges {
		rec, err := KILCG10ComputeShard(a, b, rg[0], rg[1])
		if err != nil {
			t.Fatalf("shard %v: %v", rg, err)
		}
		if rec.KILCG10Start != rg[0] || rec.KILCG10End != rg[1] {
			t.Fatalf("receipt range=%d..%d", rec.KILCG10Start, rec.KILCG10End)
		}
		if rec.KILCG10Support != rg[1]-rg[0] {
			t.Fatalf("receipt support=%d want %d", rec.KILCG10Support, rg[1]-rg[0])
		}
		if math.IsNaN(rec.KILCG10Partial) || math.IsInf(rec.KILCG10Partial, 0) {
			t.Fatalf("receipt partial not finite")
		}
		if rec.KILCG10VectorA != a.KILCG10ID() || rec.KILCG10VectorADigest != a.KILCG10Digest() ||
			rec.KILCG10VectorB != b.KILCG10ID() || rec.KILCG10VectorBDigest != b.KILCG10Digest() ||
			rec.KILCG10Norm != a.KILCG10Normalization() || rec.KILCG10N != n ||
			rec.KILCG10MaskDigest != a.KILCG10MaskDigest() ||
			rec.KILCG10Convention != KILCG10SummationNeumaier {
			t.Fatalf("receipt identity fields mismatch")
		}
		// Independent naive partial check.
		want := 0.0
		valsA := a.KILCG10Values()
		valsB := b.KILCG10Values()
		for row := rg[0]; row < rg[1]; row++ {
			want += valsA[row] * valsB[row]
		}
		if !KILCG10kilcg10TestClose(rec.KILCG10Partial, want, 1e-11) {
			t.Fatalf("receipt partial=%g want %g", rec.KILCG10Partial, want)
		}
		receipts[i] = rec
	}

	full, err := KILCG10FullDot(a, b)
	if err != nil {
		t.Fatal(err)
	}
	res, err := KILCG10Reconcile(a, b, receipts)
	if err != nil {
		t.Fatal(err)
	}
	if !KILCG10Equivalent(res.KILCG10Sum, full) {
		t.Fatalf("reconciled=%g full=%g outside equivalence", res.KILCG10Sum, full)
	}
	if res.KILCG10N != n || res.KILCG10Support != n || res.KILCG10Shards != len(ranges) {
		t.Fatalf("result shape n=%d support=%d shards=%d", res.KILCG10N, res.KILCG10Support, res.KILCG10Shards)
	}
	if res.KILCG10VectorA != "a" || res.KILCG10VectorB != "b" ||
		res.KILCG10VectorADigest != a.KILCG10Digest() || res.KILCG10VectorBDigest != b.KILCG10Digest() ||
		res.KILCG10Norm != a.KILCG10Normalization() || res.KILCG10Convention != KILCG10SummationNeumaier {
		t.Fatalf("result identity mismatch")
	}
	if res.KILCG10ReceiptDigest == ([32]byte{}) {
		t.Fatalf("receipt digest is zero")
	}

	// Repeated reconciliation is bitwise deterministic.
	resAgain, err := KILCG10Reconcile(a, b, receipts)
	if err != nil {
		t.Fatal(err)
	}
	if math.Float64bits(res.KILCG10Sum) != math.Float64bits(resAgain.KILCG10Sum) ||
		res.KILCG10ReceiptDigest != resAgain.KILCG10ReceiptDigest {
		t.Fatalf("reconciliation is not deterministic")
	}

	// Tiled reduction is a same-work full-vector reference.
	for _, tile := range []int{1, 7, 23} {
		got, err := KILCG10PairTiledDot(a, b, tile)
		if err != nil {
			t.Fatalf("tile=%d: %v", tile, err)
		}
		if !KILCG10Equivalent(got, full) {
			t.Fatalf("tiled(%d)=%g full=%g", tile, got, full)
		}
	}
}

func TestKILCG10MixedSignCancellation(t *testing.T) {
	const n = 256
	rawA := make([]float64, n)
	rawB := make([]float64, n)
	for i := 0; i < n; i++ {
		if i%2 == 0 {
			rawA[i] = 1
		} else {
			rawA[i] = -1
		}
		rawB[i] = float64(i + 1) // linear trend produces alternating-sign products
	}
	a, err := KILCG10NormalizeVector("cancell-a", rawA, nil, KILCG10NormalizationCenteredUnitL2)
	if err != nil {
		t.Fatal(err)
	}
	b, err := KILCG10NormalizeVector("cancell-b", rawB, nil, KILCG10NormalizationCenteredUnitL2)
	if err != nil {
		t.Fatal(err)
	}
	full, err := KILCG10FullDot(a, b)
	if err != nil {
		t.Fatal(err)
	}
	// Uneven shards of varying widths.
	ranges := [][2]int{{0, 1}, {1, 4}, {4, 11}, {11, 27}, {27, 63}, {63, 64}, {64, 192}, {192, 256}}
	receipts := make([]KILCG10Receipt, len(ranges))
	for i, rg := range ranges {
		rec, err := KILCG10ComputeShard(a, b, rg[0], rg[1])
		if err != nil {
			t.Fatalf("shard %v: %v", rg, err)
		}
		receipts[i] = rec
	}
	res, err := KILCG10Reconcile(a, b, receipts)
	if err != nil {
		t.Fatal(err)
	}
	if !KILCG10Equivalent(res.KILCG10Sum, full) {
		t.Fatalf("reconciled=%g full=%g", res.KILCG10Sum, full)
	}
	// Independent cancellation check: the signed sum must be much smaller
	// than the sum of absolute products.
	va := a.KILCG10Values()
	vb := b.KILCG10Values()
	want := 0.0
	sumAbs := 0.0
	for i := 0; i < n; i++ {
		term := va[i] * vb[i]
		want += term
		sumAbs += math.Abs(term)
	}
	if !KILCG10kilcg10TestClose(res.KILCG10Sum, want, 1e-9) {
		t.Fatalf("reconciled=%g independent=%g", res.KILCG10Sum, want)
	}
	if math.Abs(want) >= 0.25*sumAbs {
		t.Fatalf("fixture should cancel: |dot|=%g sumAbs=%g", math.Abs(want), sumAbs)
	}
	tiled, err := KILCG10PairTiledDot(a, b, 16)
	if err != nil {
		t.Fatal(err)
	}
	if !KILCG10Equivalent(tiled, full) {
		t.Fatalf("tiled=%g full=%g", tiled, full)
	}
}

func TestKILCG10ExtremeRawFixtures(t *testing.T) {
	const n = 32
	rawA := make([]float64, n)
	rawB := make([]float64, n)
	for i := 0; i < n; i++ {
		rawA[i] = 1e150 * (1 + 0.4*math.Sin(float64(i)*1.1))
		rawB[i] = 1e150 * (0.5 + 0.6*math.Cos(float64(i)*0.7))
	}
	for _, norm := range []KILCG10Normalization{
		KILCG10NormalizationCenteredUnitL2,
		KILCG10NormalizationStandardizedPopulation,
	} {
		a, err := KILCG10NormalizeVector("extreme-a", rawA, nil, norm)
		if err != nil {
			t.Fatalf("extreme normalize (%s): %v", KILCG10NormalizationLabel(norm), err)
		}
		b, err := KILCG10NormalizeVector("extreme-b", rawB, nil, norm)
		if err != nil {
			t.Fatalf("extreme normalize (%s): %v", KILCG10NormalizationLabel(norm), err)
		}
		KILCG10kilcg10TestCheckVector(t, a, rawA, nil, norm)
		KILCG10kilcg10TestCheckVector(t, b, rawB, nil, norm)
		full, err := KILCG10FullDot(a, b)
		if err != nil {
			t.Fatal(err)
		}
		if math.IsNaN(full) || math.IsInf(full, 0) {
			t.Fatalf("extreme dot not finite")
		}
		receipts := make([]KILCG10Receipt, 0, 5)
		for _, rg := range [][2]int{{0, 3}, {3, 8}, {8, 9}, {9, 21}, {21, 32}} {
			rec, err := KILCG10ComputeShard(a, b, rg[0], rg[1])
			if err != nil {
				t.Fatalf("extreme shard %v: %v", rg, err)
			}
			receipts = append(receipts, rec)
		}
		res, err := KILCG10Reconcile(a, b, receipts)
		if err != nil {
			t.Fatal(err)
		}
		if !KILCG10Equivalent(res.KILCG10Sum, full) {
			t.Fatalf("extreme reconciled=%g full=%g", res.KILCG10Sum, full)
		}
		tiled, err := KILCG10PairTiledDot(a, b, 5)
		if err != nil {
			t.Fatal(err)
		}
		if !KILCG10Equivalent(tiled, full) {
			t.Fatalf("extreme tiled=%g full=%g", tiled, full)
		}
	}

	// Raw values at the float64 magnitude boundary: population
	// standardization remains representable, while the unit-L2 divisor is not
	// representable and must be rejected rather than returning NaN/Inf.
	boundary := []float64{math.MaxFloat64, -math.MaxFloat64, math.MaxFloat64 * 0.5, -math.MaxFloat64 * 0.5}
	if _, err := KILCG10NormalizeVector("unit-boundary", boundary, nil, KILCG10NormalizationCenteredUnitL2); !errors.Is(err, KILCG10ErrInvalid) {
		t.Fatalf("unit boundary error=%v want ErrInvalid", err)
	}
	popVec, err := KILCG10NormalizeVector("pop-boundary", boundary, nil, KILCG10NormalizationStandardizedPopulation)
	if err != nil {
		t.Fatalf("population boundary should be representable: %v", err)
	}
	for i, v := range popVec.KILCG10Values() {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			t.Fatalf("population boundary value[%d] not finite", i)
		}
	}
}

func TestKILCG10SampleMaskShardsAndSupport(t *testing.T) {
	const n = 17
	rawA := KILCG10kilcg10TestRaw(n, 6)
	rawB := KILCG10kilcg10TestRaw(n, 7)
	mask := make([]bool, n)
	for i := range mask {
		mask[i] = i%2 == 0
	}
	// Make both vectors share this matched sample mask.
	maskB := append([]bool(nil), mask...)
	a, err := KILCG10NormalizeVector("masked-a", rawA, mask, KILCG10NormalizationCenteredUnitL2)
	if err != nil {
		t.Fatal(err)
	}
	b, err := KILCG10NormalizeVector("masked-b", rawB, maskB, KILCG10NormalizationCenteredUnitL2)
	if err != nil {
		t.Fatal(err)
	}
	ranges := [][2]int{{0, 4}, {4, 8}, {8, 12}, {12, 17}}
	wantSupport := []int{2, 2, 2, 3}
	receipts := make([]KILCG10Receipt, len(ranges))
	for i, rg := range ranges {
		rec, err := KILCG10ComputeShard(a, b, rg[0], rg[1])
		if err != nil {
			t.Fatalf("masked shard %v: %v", rg, err)
		}
		if rec.KILCG10Support != wantSupport[i] {
			t.Fatalf("range %v support=%d want %d", rg, rec.KILCG10Support, wantSupport[i])
		}
		receipts[i] = rec
	}
	res, err := KILCG10Reconcile(a, b, receipts)
	if err != nil {
		t.Fatal(err)
	}
	if res.KILCG10Support != a.KILCG10Support() || res.KILCG10Support != 9 {
		t.Fatalf("reconciled support=%d want 9", res.KILCG10Support)
	}
	full, err := KILCG10FullDot(a, b)
	if err != nil {
		t.Fatal(err)
	}
	if !KILCG10Equivalent(res.KILCG10Sum, full) {
		t.Fatalf("masked reconciled=%g full=%g", res.KILCG10Sum, full)
	}

	// A range with no active rows is UNKNOWN, not a zero receipt.
	sparseMask := make([]bool, n)
	sparseMask[0] = true
	sparseMask[16] = true
	sparseA, err := KILCG10NormalizeVector("sparse-a", rawA, sparseMask, KILCG10NormalizationCenteredUnitL2)
	if err != nil {
		t.Fatal(err)
	}
	sparseB, err := KILCG10NormalizeVector("sparse-b", rawB, sparseMask, KILCG10NormalizationCenteredUnitL2)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := KILCG10ComputeShard(sparseA, sparseB, 1, 16); !errors.Is(err, KILCG10ErrUnknown) {
		t.Fatalf("empty active range error=%v want ErrUnknown", err)
	}

	// Different sample masks in a pair are an identity conflict, not a
	// silently intersected support.
	otherMask := append([]bool(nil), mask...)
	otherMask[0] = false
	other, err := KILCG10NormalizeVector("other-mask", rawB, otherMask, KILCG10NormalizationCenteredUnitL2)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := KILCG10FullDot(a, other); !errors.Is(err, KILCG10ErrIdentity) {
		t.Fatalf("mask mismatch FullDot error=%v", err)
	}
	if _, err := KILCG10ComputeShard(a, other, 0, 4); !errors.Is(err, KILCG10ErrIdentity) {
		t.Fatalf("mask mismatch shard error=%v", err)
	}
	if _, err := KILCG10Reconcile(a, other, receipts); !errors.Is(err, KILCG10ErrIdentity) {
		t.Fatalf("mask mismatch reconcile error=%v", err)
	}
}

func TestKILCG10ReconcileRejectsBadReceipts(t *testing.T) {
	const n = 12
	a, err := KILCG10NormalizeVector("a", KILCG10kilcg10TestRaw(n, 8), nil, KILCG10NormalizationCenteredUnitL2)
	if err != nil {
		t.Fatal(err)
	}
	b, err := KILCG10NormalizeVector("b", KILCG10kilcg10TestRaw(n, 9), nil, KILCG10NormalizationCenteredUnitL2)
	if err != nil {
		t.Fatal(err)
	}
	valid := make([]KILCG10Receipt, 3)
	for i, rg := range [][2]int{{0, 4}, {4, 8}, {8, 12}} {
		rec, err := KILCG10ComputeShard(a, b, rg[0], rg[1])
		if err != nil {
			t.Fatal(err)
		}
		valid[i] = rec
	}
	clone := func(src []KILCG10Receipt) []KILCG10Receipt {
		return append([]KILCG10Receipt(nil), src...)
	}

	tests := []struct {
		name     string
		receipts []KILCG10Receipt
		want     error
	}{
		{
			name:     "empty receipts",
			receipts: nil,
			want:     KILCG10ErrCoverage,
		},
		{
			name:     "gap",
			receipts: []KILCG10Receipt{valid[0], valid[2]},
			want:     KILCG10ErrCoverage,
		},
		{
			name:     "incomplete tail",
			receipts: valid[:2],
			want:     KILCG10ErrCoverage,
		},
		{
			name: "overlap",
			receipts: func() []KILCG10Receipt {
				r := clone(valid)
				r[1].KILCG10Start = 3
				return r
			}(),
			want: KILCG10ErrCoverage,
		},
		{
			name:     "out of order",
			receipts: []KILCG10Receipt{valid[1], valid[0], valid[2]},
			want:     KILCG10ErrCoverage,
		},
		{
			name:     "duplicate receipt",
			receipts: []KILCG10Receipt{valid[0], valid[0], valid[2]},
			want:     KILCG10ErrCoverage,
		},
		{
			name: "missing first rows",
			receipts: func() []KILCG10Receipt {
				r := clone(valid)
				r[0].KILCG10Start = 1
				return r
			}(),
			want: KILCG10ErrCoverage,
		},
		{
			name: "negative start",
			receipts: func() []KILCG10Receipt {
				r := clone(valid)
				r[0].KILCG10Start = -1
				return r
			}(),
			want: KILCG10ErrCoverage,
		},
		{
			name: "zero length range",
			receipts: func() []KILCG10Receipt {
				r := clone(valid)
				r[0].KILCG10End = 0
				return r
			}(),
			want: KILCG10ErrCoverage,
		},
		{
			name: "range beyond n",
			receipts: func() []KILCG10Receipt {
				r := clone(valid)
				r[0].KILCG10End = 13
				return r
			}(),
			want: KILCG10ErrCoverage,
		},
		{
			name: "wrong vector a id",
			receipts: func() []KILCG10Receipt {
				r := clone(valid)
				r[0].KILCG10VectorA = "other"
				return r
			}(),
			want: KILCG10ErrIdentity,
		},
		{
			name: "wrong vector a digest",
			receipts: func() []KILCG10Receipt {
				r := clone(valid)
				r[0].KILCG10VectorADigest[0] ^= 1
				return r
			}(),
			want: KILCG10ErrIdentity,
		},
		{
			name: "wrong vector b id",
			receipts: func() []KILCG10Receipt {
				r := clone(valid)
				r[0].KILCG10VectorB = "other"
				return r
			}(),
			want: KILCG10ErrIdentity,
		},
		{
			name: "wrong vector b digest",
			receipts: func() []KILCG10Receipt {
				r := clone(valid)
				r[1].KILCG10VectorBDigest[0] ^= 1
				return r
			}(),
			want: KILCG10ErrIdentity,
		},
		{
			name: "normalization mismatch",
			receipts: func() []KILCG10Receipt {
				r := clone(valid)
				r[0].KILCG10Norm = KILCG10NormalizationStandardizedPopulation
				return r
			}(),
			want: KILCG10ErrIdentity,
		},
		{
			name: "n mismatch",
			receipts: func() []KILCG10Receipt {
				r := clone(valid)
				r[0].KILCG10N = n - 1
				return r
			}(),
			want: KILCG10ErrIdentity,
		},
		{
			name: "mask digest mismatch",
			receipts: func() []KILCG10Receipt {
				r := clone(valid)
				r[0].KILCG10MaskDigest[0] ^= 1
				return r
			}(),
			want: KILCG10ErrIdentity,
		},
		{
			name: "summation convention mismatch",
			receipts: func() []KILCG10Receipt {
				r := clone(valid)
				r[0].KILCG10Convention = "naive"
				return r
			}(),
			want: KILCG10ErrIdentity,
		},
		{
			name: "support mismatch",
			receipts: func() []KILCG10Receipt {
				r := clone(valid)
				r[0].KILCG10Support = 5
				return r
			}(),
			want: KILCG10ErrIdentity,
		},
		{
			name: "nan partial",
			receipts: func() []KILCG10Receipt {
				r := clone(valid)
				r[1].KILCG10Partial = math.NaN()
				return r
			}(),
			want: KILCG10ErrNonFinite,
		},
		{
			name: "inf partial",
			receipts: func() []KILCG10Receipt {
				r := clone(valid)
				r[2].KILCG10Partial = math.Inf(1)
				return r
			}(),
			want: KILCG10ErrNonFinite,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := KILCG10Reconcile(a, b, tc.receipts); !errors.Is(err, tc.want) {
				t.Fatalf("error=%v want %v", err, tc.want)
			}
		})
	}
}

func TestKILCG10ShardBoundariesAndPairValidation(t *testing.T) {
	a, err := KILCG10NormalizeVector("a", KILCG10kilcg10TestRaw(8, 10), nil, KILCG10NormalizationCenteredUnitL2)
	if err != nil {
		t.Fatal(err)
	}
	b, err := KILCG10NormalizeVector("b", KILCG10kilcg10TestRaw(8, 11), nil, KILCG10NormalizationCenteredUnitL2)
	if err != nil {
		t.Fatal(err)
	}
	for _, rg := range [][2]int{{-1, 2}, {0, 0}, {3, 3}, {4, 3}, {7, 9}, {8, 8}} {
		if _, err := KILCG10ComputeShard(a, b, rg[0], rg[1]); !errors.Is(err, KILCG10ErrCoverage) {
			t.Fatalf("range %v error=%v want ErrCoverage", rg, err)
		}
	}
	if _, err := KILCG10ComputeShard(nil, b, 0, 1); !errors.Is(err, KILCG10ErrInvalid) {
		t.Fatalf("nil vector error=%v want ErrInvalid", err)
	}

	// Different lengths, different normalizations and different masks are all
	// identity conflicts and never silently mixed.
	short, err := KILCG10NormalizeVector("short", KILCG10kilcg10TestRaw(7, 10), nil, KILCG10NormalizationCenteredUnitL2)
	if err != nil {
		t.Fatal(err)
	}
	pop, err := KILCG10NormalizeVector("pop", KILCG10kilcg10TestRaw(8, 11), nil, KILCG10NormalizationStandardizedPopulation)
	if err != nil {
		t.Fatal(err)
	}
	mask := make([]bool, 8)
	for i := range mask {
		mask[i] = i != 0
	}
	masked, err := KILCG10NormalizeVector("masked", KILCG10kilcg10TestRaw(8, 11), mask, KILCG10NormalizationCenteredUnitL2)
	if err != nil {
		t.Fatal(err)
	}
	for name, pair := range map[string]*KILCG10Vector{"length": short, "normalization": pop, "mask": masked} {
		if _, err := KILCG10FullDot(a, pair); !errors.Is(err, KILCG10ErrIdentity) {
			t.Fatalf("%s mismatch FullDot error=%v", name, err)
		}
		if _, err := KILCG10ComputeShard(a, pair, 0, 2); !errors.Is(err, KILCG10ErrIdentity) {
			t.Fatalf("%s mismatch shard error=%v", name, err)
		}
		if _, err := KILCG10PairTiledDot(a, pair, 2); !errors.Is(err, KILCG10ErrIdentity) {
			t.Fatalf("%s mismatch tiled error=%v", name, err)
		}
	}
	if _, err := KILCG10PairTiledDot(a, b, 0); !errors.Is(err, KILCG10ErrInvalid) {
		t.Fatalf("tileRows=0 error=%v", err)
	}
	if _, err := KILCG10PairTiledDot(a, b, 9); !errors.Is(err, KILCG10ErrInvalid) {
		t.Fatalf("tileRows>n error=%v", err)
	}
}

// Benchmarks are same-work, same-environment comparisons. They report
// ns/op, B/op and allocs/op through the standard Go testing framework. They
// make no multi-server or network speedup claim; a slower shard-reduced
// result is a valid negative finding.
func KILCG10kilcg10BenchSetup(b *testing.B) (*KILCG10Vector, *KILCG10Vector, int) {
	b.Helper()
	const n = 4096
	rawA := make([]float64, n)
	rawB := make([]float64, n)
	for i := 0; i < n; i++ {
		rawA[i] = math.Sin(float64(i)*0.013) + 0.2*math.Cos(float64(i)*0.071)
		rawB[i] = math.Cos(float64(i)*0.017) - 0.15*math.Sin(float64(i)*0.033)
	}
	a, err := KILCG10NormalizeVector("bench-a", rawA, nil, KILCG10NormalizationCenteredUnitL2)
	if err != nil {
		b.Fatal(err)
	}
	bv, err := KILCG10NormalizeVector("bench-b", rawB, nil, KILCG10NormalizationCenteredUnitL2)
	if err != nil {
		b.Fatal(err)
	}
	return a, bv, n
}

func KILCG10BenchmarkKILCG10FullDot(b *testing.B) {
	a, bv, _ := KILCG10kilcg10BenchSetup(b)
	b.ReportAllocs()
	b.ResetTimer()
	sink := 0.0
	for i := 0; i < b.N; i++ {
		v, err := KILCG10FullDot(a, bv)
		if err != nil {
			b.Fatal(err)
		}
		sink += v
	}
	_ = sink
}

func KILCG10BenchmarkKILCG10ShardReconcile(b *testing.B) {
	a, bv, n := KILCG10kilcg10BenchSetup(b)
	const shardRows = 64
	ranges := make([][2]int, 0, (n+shardRows-1)/shardRows)
	for start := 0; start < n; start += shardRows {
		end := start + shardRows
		if end > n {
			end = n
		}
		ranges = append(ranges, [2]int{start, end})
	}
	receipts := make([]KILCG10Receipt, len(ranges))
	b.ReportAllocs()
	b.ResetTimer()
	sink := 0.0
	for i := 0; i < b.N; i++ {
		for j, rg := range ranges {
			rec, err := KILCG10ComputeShard(a, bv, rg[0], rg[1])
			if err != nil {
				b.Fatal(err)
			}
			receipts[j] = rec
		}
		res, err := KILCG10Reconcile(a, bv, receipts)
		if err != nil {
			b.Fatal(err)
		}
		sink += res.KILCG10Sum
	}
	_ = sink
}

func KILCG10BenchmarkKILCG10PairTiledDot(b *testing.B) {
	a, bv, _ := KILCG10kilcg10BenchSetup(b)
	b.ReportAllocs()
	b.ResetTimer()
	sink := 0.0
	for i := 0; i < b.N; i++ {
		v, err := KILCG10PairTiledDot(a, bv, 64)
		if err != nil {
			b.Fatal(err)
		}
		sink += v
	}
	_ = sink
}
