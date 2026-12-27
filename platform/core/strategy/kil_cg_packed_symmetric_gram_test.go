package strategy

import (
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"math"
	"testing"
)

func KILCG05kilcg05TestWriteString(dst []byte, s string) []byte {
	var buf [8]byte
	binary.LittleEndian.PutUint64(buf[:], uint64(len(s)))
	dst = append(dst, buf[:]...)
	return append(dst, []byte(s)...)
}

func KILCG05kilcg05TestDigest(factorIDs []string, cohortID string, norm KILCG05Normalization, n int, packed []float64) [32]byte {
	var preimage []byte
	preimage = append(preimage, []byte("KILCG05\x00v1\x00")...)
	var buf [8]byte
	binary.LittleEndian.PutUint64(buf[:], uint64(n))
	preimage = append(preimage, buf[:]...)
	preimage = append(preimage, byte(norm))
	preimage = KILCG05kilcg05TestWriteString(preimage, cohortID)
	for _, id := range factorIDs {
		preimage = KILCG05kilcg05TestWriteString(preimage, id)
	}
	for _, v := range packed {
		binary.LittleEndian.PutUint64(buf[:], math.Float64bits(v))
		preimage = append(preimage, buf[:]...)
	}
	return sha256.Sum256(preimage)
}

// kilcg05TestMatrix builds a deterministic symmetric unit-diagonal matrix.
func KILCG05kilcg05TestMatrix(n int) [][]float64 {
	full := make([][]float64, n)
	for i := range full {
		full[i] = make([]float64, n)
		full[i][i] = 1
	}
	for i := 0; i < n; i++ {
		for j := i + 1; j < n; j++ {
			v := 0.9 * math.Sin(float64((i+1)*(j+2)))
			full[i][j] = v
			full[j][i] = v
		}
	}
	return full
}

func TestKILCG05PackedSizeBoundaries(t *testing.T) {
	cases := []struct {
		n    int
		want int
	}{
		{0, 0}, {1, 1}, {2, 3}, {3, 6}, {4, 10}, {5, 15},
		{KILCG05MaxFactors, KILCG05MaxFactors * (KILCG05MaxFactors + 1) / 2},
	}
	for _, tc := range cases {
		got, err := KILCG05PackedSize(tc.n)
		if err != nil {
			t.Fatalf("KILCG05PackedSize(%d) unexpected error: %v", tc.n, err)
		}
		if got != tc.want {
			t.Fatalf("KILCG05PackedSize(%d)=%d want %d", tc.n, got, tc.want)
		}
	}

	if _, err := KILCG05PackedSize(-1); !errors.Is(err, KILCG05ErrInvalidSize) {
		t.Fatalf("negative size error = %v, want ErrInvalidSize", err)
	}
	if _, err := KILCG05PackedSize(KILCG05MaxFactors + 1); !errors.Is(err, KILCG05ErrSizeCap) {
		t.Fatalf("over-cap size error = %v, want ErrSizeCap", err)
	}
	maxInt := int(^uint(0) >> 1)
	if _, err := KILCG05PackedSize(maxInt); !errors.Is(err, KILCG05ErrSizeOverflow) {
		t.Fatalf("maxInt size error = %v, want ErrSizeOverflow", err)
	}
	if _, err := KILCG05PackedSize(maxInt - 1); !errors.Is(err, KILCG05ErrSizeOverflow) {
		t.Fatalf("maxInt-1 size error = %v, want ErrSizeOverflow", err)
	}
}

func TestKILCG05PackedIndexMappingAndLastSlot(t *testing.T) {
	const n = 5
	size, err := KILCG05PackedSize(n)
	if err != nil {
		t.Fatal(err)
	}
	expected := map[[2]int]int{
		{0, 0}: 0, {0, 1}: 1, {0, 4}: 4,
		{1, 1}: 5, {1, 2}: 6, {1, 4}: 8,
		{2, 2}: 9, {2, 4}: 11,
		{3, 3}: 12, {3, 4}: 13,
		{4, 4}: 14,
	}
	for coord, want := range expected {
		got, err := KILCG05PackedIndex(n, coord[0], coord[1])
		if err != nil {
			t.Fatalf("index(%v) error: %v", coord, err)
		}
		if got != want {
			t.Fatalf("index(%v)=%d want %d", coord, got, want)
		}
		// Symmetric access must map to the same slot.
		swapped, err := KILCG05PackedIndex(n, coord[1], coord[0])
		if err != nil || swapped != want {
			t.Fatalf("swapped index(%v)=%d err=%v want %d", coord, swapped, err, want)
		}
	}
	last, err := KILCG05PackedIndex(n, n-1, n-1)
	if err != nil || last != size-1 {
		t.Fatalf("last slot=%d err=%v want %d", last, err, size-1)
	}

	if _, err := KILCG05PackedIndex(-1, 0, 0); !errors.Is(err, KILCG05ErrInvalidSize) {
		t.Fatalf("negative n error = %v", err)
	}
	if _, err := KILCG05PackedIndex(KILCG05MaxFactors+1, 0, 0); !errors.Is(err, KILCG05ErrSizeCap) {
		t.Fatalf("over-cap n error = %v", err)
	}
	for _, bad := range [][2]int{{-1, 0}, {0, -1}, {n, 0}, {0, n}, {n + 3, n + 3}} {
		if _, err := KILCG05PackedIndex(n, bad[0], bad[1]); !errors.Is(err, KILCG05ErrIndex) {
			t.Fatalf("index(%v) error = %v, want ErrIndex", bad, err)
		}
	}
}

func TestKILCG05RoundTripSmallMatrices(t *testing.T) {
	for n := 0; n <= 6; n++ {
		factorIDs := make([]string, n)
		for i := range factorIDs {
			factorIDs[i] = string(rune('a' + i))
		}
		full := KILCG05kilcg05TestMatrix(n)
		gram, err := KILCG05NewPackedGram(factorIDs, "cohort-k", KILCG05NormalizationCenteredUnitL2, full)
		if err != nil {
			t.Fatalf("n=%d construct error: %v", n, err)
		}
		if gram.KILCG05Len() != n {
			t.Fatalf("n=%d len=%d", n, gram.KILCG05Len())
		}
		size, _ := KILCG05PackedSize(n)
		if len(gram.KILCG05Packed()) != size {
			t.Fatalf("n=%d packed len=%d want %d", n, len(gram.KILCG05Packed()), size)
		}

		// Packed upper triangle must equal the full upper reference in
		// row-major order.
		packed := gram.KILCG05Packed()
		idx := 0
		for i := 0; i < n; i++ {
			for j := i; j < n; j++ {
				if packed[idx] != full[i][j] {
					t.Fatalf("n=%d packed[%d]=%v want %v", n, idx, packed[idx], full[i][j])
				}
				idx++
			}
		}

		gotFull, err := gram.KILCG05Full()
		if err != nil {
			t.Fatalf("n=%d Full error: %v", n, err)
		}
		if len(gotFull) != n {
			t.Fatalf("n=%d full rows=%d", n, len(gotFull))
		}
		for i := 0; i < n; i++ {
			if len(gotFull[i]) != n {
				t.Fatalf("n=%d full row %d len=%d", n, i, len(gotFull[i]))
			}
			for j := 0; j < n; j++ {
				if gotFull[i][j] != full[i][j] {
					t.Fatalf("n=%d full[%d][%d]=%v want %v", n, i, j, gotFull[i][j], full[i][j])
				}
				at, err := gram.KILCG05At(i, j)
				if err != nil {
					t.Fatalf("n=%d At(%d,%d) error: %v", n, i, j, err)
				}
				if at != full[i][j] {
					t.Fatalf("n=%d At(%d,%d)=%v want %v", n, i, j, at, full[i][j])
				}
			}
		}

		// Independent digest preimage check.
		wantDigest := KILCG05kilcg05TestDigest(factorIDs, "cohort-k", KILCG05NormalizationCenteredUnitL2, n, packed)
		if gram.KILCG05Digest() != wantDigest {
			t.Fatalf("n=%d digest mismatch", n)
		}
		if gram.KILCG05CohortID() != "cohort-k" {
			t.Fatalf("n=%d cohort mismatch", n)
		}
		if gram.KILCG05Normalization() != KILCG05NormalizationCenteredUnitL2 {
			t.Fatalf("n=%d normalization mismatch", n)
		}
		if len(gram.KILCG05FactorIDs()) != n {
			t.Fatalf("n=%d factor ids length mismatch", n)
		}
		for i, id := range gram.KILCG05FactorIDs() {
			if id != factorIDs[i] {
				t.Fatalf("n=%d factor id %d=%q want %q", n, i, id, factorIDs[i])
			}
		}
	}
}

func TestKILCG05ValidationRejectsBadInput(t *testing.T) {
	base := KILCG05kilcg05TestMatrix(3)
	ids := []string{"a", "b", "c"}

	tests := []struct {
		name string
		run  func() error
		want error
	}{
		{
			name: "unspecified normalization",
			run: func() error {
				_, err := KILCG05NewPackedGram(ids, "cohort", KILCG05NormalizationUnspecified, base)
				return err
			},
			want: KILCG05ErrMetadata,
		},
		{
			name: "blank cohort",
			run: func() error {
				_, err := KILCG05NewPackedGram(ids, "   ", KILCG05NormalizationCenteredUnitL2, base)
				return err
			},
			want: KILCG05ErrMetadata,
		},
		{
			name: "duplicate factor id",
			run: func() error {
				_, err := KILCG05NewPackedGram([]string{"a", "a", "c"}, "cohort", KILCG05NormalizationCenteredUnitL2, base)
				return err
			},
			want: KILCG05ErrMetadata,
		},
		{
			name: "empty factor id",
			run: func() error {
				_, err := KILCG05NewPackedGram([]string{"a", "", "c"}, "cohort", KILCG05NormalizationCenteredUnitL2, base)
				return err
			},
			want: KILCG05ErrMetadata,
		},
		{
			name: "rows do not match factor count",
			run: func() error {
				_, err := KILCG05NewPackedGram(ids, "cohort", KILCG05NormalizationCenteredUnitL2, base[:2])
				return err
			},
			want: KILCG05ErrRagged,
		},
		{
			name: "ragged row",
			run: func() error {
				ragged := KILCG05kilcg05TestMatrix(3)
				ragged[1] = ragged[1][:2]
				_, err := KILCG05NewPackedGram(ids, "cohort", KILCG05NormalizationCenteredUnitL2, ragged)
				return err
			},
			want: KILCG05ErrRagged,
		},
		{
			name: "asymmetric",
			run: func() error {
				bad := KILCG05kilcg05TestMatrix(3)
				bad[0][1] = 0.25
				bad[1][0] = 0.75
				_, err := KILCG05NewPackedGram(ids, "cohort", KILCG05NormalizationCenteredUnitL2, bad)
				return err
			},
			want: KILCG05ErrAsymmetric,
		},
		{
			name: "diagonal not one",
			run: func() error {
				bad := KILCG05kilcg05TestMatrix(3)
				bad[1][1] = 0.9
				_, err := KILCG05NewPackedGram(ids, "cohort", KILCG05NormalizationCenteredUnitL2, bad)
				return err
			},
			want: KILCG05ErrDiagonal,
		},
		{
			name: "entry outside correlation range",
			run: func() error {
				bad := KILCG05kilcg05TestMatrix(3)
				bad[0][1] = 1.25
				bad[1][0] = 1.25
				_, err := KILCG05NewPackedGram(ids, "cohort", KILCG05NormalizationCenteredUnitL2, bad)
				return err
			},
			want: KILCG05ErrCorrelation,
		},
		{
			name: "nan entry",
			run: func() error {
				bad := KILCG05kilcg05TestMatrix(3)
				bad[0][1] = math.NaN()
				bad[1][0] = math.NaN()
				_, err := KILCG05NewPackedGram(ids, "cohort", KILCG05NormalizationCenteredUnitL2, bad)
				return err
			},
			want: KILCG05ErrNonFinite,
		},
		{
			name: "inf entry",
			run: func() error {
				bad := KILCG05kilcg05TestMatrix(3)
				bad[2][2] = math.Inf(1)
				_, err := KILCG05NewPackedGram(ids, "cohort", KILCG05NormalizationCenteredUnitL2, bad)
				return err
			},
			want: KILCG05ErrNonFinite,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.run()
			if !errors.Is(err, tc.want) {
				t.Fatalf("error = %v, want %v", err, tc.want)
			}
		})
	}
}

func TestKILCG05ToleranceBoundaries(t *testing.T) {
	ids := []string{"a", "b"}
	within := func() [][]float64 {
		m := [][]float64{{1, 0.5}, {0.5, 1}}
		return m
	}

	// Diagonal within tolerance is accepted.
	okDiag := within()
	okDiag[0][0] = 1 + 5e-10
	if _, err := KILCG05NewPackedGram(ids, "c", KILCG05NormalizationCenteredUnitL2, okDiag); err != nil {
		t.Fatalf("diagonal within tolerance rejected: %v", err)
	}
	badDiag := within()
	badDiag[0][0] = 1 + 5e-9
	if _, err := KILCG05NewPackedGram(ids, "c", KILCG05NormalizationCenteredUnitL2, badDiag); !errors.Is(err, KILCG05ErrDiagonal) {
		t.Fatalf("diagonal outside tolerance error = %v", err)
	}

	// Symmetric difference within relative tolerance is accepted.
	okSym := within()
	okSym[0][1] = 0.5 + 5e-10
	okSym[1][0] = 0.5
	if _, err := KILCG05NewPackedGram(ids, "c", KILCG05NormalizationCenteredUnitL2, okSym); err != nil {
		t.Fatalf("symmetric difference within tolerance rejected: %v", err)
	}
	badSym := within()
	badSym[0][1] = 0.5 + 1e-6
	badSym[1][0] = 0.5
	if _, err := KILCG05NewPackedGram(ids, "c", KILCG05NormalizationCenteredUnitL2, badSym); !errors.Is(err, KILCG05ErrAsymmetric) {
		t.Fatalf("asymmetric difference error = %v", err)
	}

	// Correlation range tolerance boundary.
	okRange := within()
	okRange[0][1] = 1 + 5e-9
	okRange[1][0] = 1 + 5e-9
	if _, err := KILCG05NewPackedGram(ids, "c", KILCG05NormalizationCenteredUnitL2, okRange); err != nil {
		t.Fatalf("correlation entry within tolerance rejected: %v", err)
	}
	badRange := within()
	badRange[0][1] = 1 + 2e-8
	badRange[1][0] = 1 + 2e-8
	if _, err := KILCG05NewPackedGram(ids, "c", KILCG05NormalizationCenteredUnitL2, badRange); !errors.Is(err, KILCG05ErrCorrelation) {
		t.Fatalf("correlation entry outside tolerance error = %v", err)
	}
}

func TestKILCG05ImmutableAliasingAndNilReceiver(t *testing.T) {
	ids := []string{"a", "b", "c"}
	full := KILCG05kilcg05TestMatrix(3)

	gram, err := KILCG05NewPackedGram(ids, "cohort", KILCG05NormalizationStandardizedPopulation, full)
	if err != nil {
		t.Fatal(err)
	}
	wantDigest := gram.KILCG05Digest()
	wantFull, _ := gram.KILCG05Full()
	wantPacked := gram.KILCG05Packed()

	// Mutate the caller's input slices after construction.
	full[0][0] = 99
	full[0][1] = -99
	full[1][0] = -99
	ids[0] = "mutated"

	if got := gram.KILCG05FactorIDs()[0]; got != "a" {
		t.Fatalf("factor id alias mutated: %q", got)
	}
	if got := gram.KILCG05CohortID(); got != "cohort" {
		t.Fatalf("cohort mutated: %q", got)
	}
	if got := gram.KILCG05Digest(); got != wantDigest {
		t.Fatalf("digest changed after input mutation")
	}
	gotAt, err := gram.KILCG05At(0, 0)
	if err != nil || gotAt != 1 {
		t.Fatalf("At(0,0)=%v err=%v after input mutation", gotAt, err)
	}

	// Mutate copies returned by accessors.
	gotIDs := gram.KILCG05FactorIDs()
	gotIDs[0] = "mutated-again"
	gotPacked := gram.KILCG05Packed()
	gotPacked[0] = 12345
	gotFull, err := gram.KILCG05Full()
	if err != nil {
		t.Fatal(err)
	}
	gotFull[0][0] = -12345
	gotFull[1][2] = 42

	if gram.KILCG05FactorIDs()[0] != "a" {
		t.Fatalf("FactorIDs accessor returned aliased slice")
	}
	if gram.KILCG05Packed()[0] != wantPacked[0] {
		t.Fatalf("Packed accessor returned aliased slice")
	}
	if v, _ := gram.KILCG05At(0, 0); v != 1 {
		t.Fatalf("At mutated through returned copy: %v", v)
	}
	if v, _ := gram.KILCG05At(1, 2); v != wantFull[1][2] {
		t.Fatalf("At(1,2)=%v want %v after mutation", v, wantFull[1][2])
	}
	if gram.KILCG05Digest() != wantDigest {
		t.Fatalf("digest changed after output mutation")
	}
	if gram.KILCG05Normalization() != KILCG05NormalizationStandardizedPopulation {
		t.Fatalf("normalization changed")
	}

	// A second construction with equal data yields the same digest.
	again, err := KILCG05NewPackedGram([]string{"a", "b", "c"}, "cohort", KILCG05NormalizationStandardizedPopulation, KILCG05kilcg05TestMatrix(3))
	if err != nil {
		t.Fatal(err)
	}
	if again.KILCG05Digest() != wantDigest {
		t.Fatalf("digest is not deterministic")
	}

	var nilGram *KILCG05PackedGram
	if _, err := nilGram.KILCG05At(0, 0); !errors.Is(err, KILCG05ErrNilReceiver) {
		t.Fatalf("nil At error = %v", err)
	}
	if _, err := nilGram.KILCG05Full(); !errors.Is(err, KILCG05ErrNilReceiver) {
		t.Fatalf("nil Full error = %v", err)
	}
	if nilGram.KILCG05Len() != 0 || nilGram.KILCG05FactorIDs() != nil ||
		nilGram.KILCG05Packed() != nil || nilGram.KILCG05CohortID() != "" ||
		nilGram.KILCG05Normalization() != KILCG05NormalizationUnspecified ||
		nilGram.KILCG05Digest() != [32]byte{} {
		t.Fatalf("nil receiver accessors must return zero values")
	}

	// Out-of-range access on a valid matrix.
	if _, err := gram.KILCG05At(-1, 0); !errors.Is(err, KILCG05ErrIndex) {
		t.Fatalf("At(-1,0) error = %v", err)
	}
	if _, err := gram.KILCG05At(3, 0); !errors.Is(err, KILCG05ErrIndex) {
		t.Fatalf("At(3,0) error = %v", err)
	}
	if _, err := gram.KILCG05At(0, 3); !errors.Is(err, KILCG05ErrIndex) {
		t.Fatalf("At(0,3) error = %v", err)
	}
}

func TestKILCG05DigestStableAndSensitive(t *testing.T) {
	ids := []string{"a", "b", "c"}
	full := KILCG05kilcg05TestMatrix(3)
	base, err := KILCG05NewPackedGram(ids, "cohort-1", KILCG05NormalizationCenteredUnitL2, full)
	if err != nil {
		t.Fatal(err)
	}
	baseDigest := base.KILCG05Digest()

	// Reordered factor IDs on the same matrix must change the identity.
	reordered, err := KILCG05NewPackedGram([]string{"c", "b", "a"}, "cohort-1", KILCG05NormalizationCenteredUnitL2, full)
	if err != nil {
		t.Fatal(err)
	}
	if reordered.KILCG05Digest() == baseDigest {
		t.Fatalf("factor order is not bound into digest")
	}

	// Cohort identity must be bound.
	otherCohort, err := KILCG05NewPackedGram(ids, "cohort-2", KILCG05NormalizationCenteredUnitL2, full)
	if err != nil {
		t.Fatal(err)
	}
	if otherCohort.KILCG05Digest() == baseDigest {
		t.Fatalf("cohort identity is not bound into digest")
	}

	// Normalization convention must be bound and not mixed silently.
	otherNorm, err := KILCG05NewPackedGram(ids, "cohort-1", KILCG05NormalizationStandardizedPopulation, full)
	if err != nil {
		t.Fatal(err)
	}
	if otherNorm.KILCG05Digest() == baseDigest {
		t.Fatalf("normalization is not bound into digest")
	}
	if otherNorm.KILCG05Normalization() != KILCG05NormalizationStandardizedPopulation {
		t.Fatalf("normalization identity changed")
	}

	// A changed matrix value must be bound.
	changed := KILCG05kilcg05TestMatrix(3)
	changed[0][1] = 0.123456
	changed[1][0] = 0.123456
	changedGram, err := KILCG05NewPackedGram(ids, "cohort-1", KILCG05NormalizationCenteredUnitL2, changed)
	if err != nil {
		t.Fatal(err)
	}
	if changedGram.KILCG05Digest() == baseDigest {
		t.Fatalf("packed values are not bound into digest")
	}

	// Normalization labels are stable and unspecified is never valid.
	if KILCG05NormalizationLabel(KILCG05NormalizationCenteredUnitL2) != "centered-unit-l2" ||
		KILCG05NormalizationLabel(KILCG05NormalizationStandardizedPopulation) != "standardized-population" ||
		KILCG05NormalizationLabel(KILCG05NormalizationUnspecified) != "unspecified" {
		t.Fatalf("normalization labels changed")
	}
	if KILCG05NormalizationValid(KILCG05NormalizationUnspecified) {
		t.Fatalf("unspecified normalization reported valid")
	}
	if !KILCG05NormalizationValid(KILCG05NormalizationCenteredUnitL2) ||
		!KILCG05NormalizationValid(KILCG05NormalizationStandardizedPopulation) {
		t.Fatalf("supported normalization reported invalid")
	}
}
