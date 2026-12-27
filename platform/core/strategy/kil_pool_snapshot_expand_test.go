package strategy

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"math"
	"strings"
	"testing"
)

func KILAP01kilPoolAP01TestFactor(id string) KILAP01KILPoolAP01Factor {
	sum := sha256.Sum256([]byte("kil-pool-ap01-factor:" + id))
	return KILAP01KILPoolAP01Factor{FactorID: id, Digest: hex.EncodeToString(sum[:])}
}

func KILAP01kilPoolAP01TestIdentity() KILAP01KILPoolAP01Identity {
	return KILAP01KILPoolAP01Identity{
		ScalerID:    "scaler-1",
		FitID:       "fit-1",
		CohortID:    "cohort-1",
		CostID:      "cost-1",
		EvaluatorID: "eval-1",
	}
}

func TestKILAP01KILPoolAP01K1EmptyAndTransientExpansion(t *testing.T) {
	identity := KILAP01kilPoolAP01TestIdentity()
	empty, err := KILAP01KILPoolAP01NewSnapshot(nil, nil, KILAP01KILPoolAP01SchemaV0, 1, identity, 0)
	if err != nil {
		t.Fatalf("empty snapshot rejected: %v", err)
	}
	if got := len(KILAP01KILPoolAP01Factors(empty)); got != 0 {
		t.Fatalf("empty factors = %d, want 0", got)
	}
	if got := len(KILAP01KILPoolAP01Coefficients(empty)); got != 0 {
		t.Fatalf("empty coefficients = %d, want 0", got)
	}
	if got := KILAP01KILPoolAP01Capacity(empty); got != 1 {
		t.Fatalf("capacity = %d, want 1", got)
	}
	if got := len(KILAP01KILPoolAP01Digest(empty)); got != 64 {
		t.Fatalf("digest length = %d, want 64", got)
	}

	a, b, c := KILAP01kilPoolAP01TestFactor("factor-a"), KILAP01kilPoolAP01TestFactor("factor-b"), KILAP01kilPoolAP01TestFactor("factor-c")
	one, err := KILAP01KILPoolAP01Expand(empty, a, 0.5)
	if err != nil {
		t.Fatalf("expand to K failed: %v", err)
	}
	if KILAP01KILPoolAP01Revision(one) != 1 || len(KILAP01KILPoolAP01Factors(one)) != 1 {
		t.Fatalf("unexpected K snapshot: %+v", one)
	}
	two, err := KILAP01KILPoolAP01Expand(one, b, 0.25)
	if err != nil {
		t.Fatalf("full K -> K+1 transient failed: %v", err)
	}
	if KILAP01KILPoolAP01Capacity(two) != 1 || KILAP01KILPoolAP01Revision(two) != 2 {
		t.Fatalf("unexpected transient capacity/revision: %d/%d", KILAP01KILPoolAP01Capacity(two), KILAP01KILPoolAP01Revision(two))
	}
	if got := KILAP01KILPoolAP01Factors(two); len(got) != 2 || got[0].FactorID != "factor-a" || got[1].FactorID != "factor-b" {
		t.Fatalf("unexpected expanded factors: %+v", got)
	}
	if got := KILAP01KILPoolAP01Coefficients(two); len(got) != 2 || got[0] != 0.5 || got[1] != 0.25 {
		t.Fatalf("old weights were not preserved exactly: %v", got)
	}

	parentDigest, parentRevision := KILAP01KILPoolAP01Digest(one), KILAP01KILPoolAP01Revision(one)
	if _, err := KILAP01KILPoolAP01Expand(two, c, 0.125); !errors.Is(err, KILAP01KILPoolAP01ErrCapacity) {
		t.Fatalf("overflow error = %v, want capacity overflow", err)
	}
	if KILAP01KILPoolAP01Digest(one) != parentDigest || KILAP01KILPoolAP01Revision(one) != parentRevision {
		t.Fatal("rejected expansion mutated the parent snapshot")
	}

	rebuilt, err := KILAP01KILPoolAP01NewSnapshot(KILAP01KILPoolAP01Factors(two), KILAP01KILPoolAP01Coefficients(two), KILAP01KILPoolAP01SchemaV0, 1, identity, 2)
	if err != nil {
		t.Fatalf("transient snapshot could not be rebuilt: %v", err)
	}
	if KILAP01KILPoolAP01Digest(rebuilt) != KILAP01KILPoolAP01Digest(two) {
		t.Fatal("rebuilt transient snapshot digest changed")
	}
	three := append(KILAP01KILPoolAP01Factors(two), c)
	if _, err := KILAP01KILPoolAP01NewSnapshot(three, []float64{0.5, 0.25, 0.125}, KILAP01KILPoolAP01SchemaV0, 1, identity, 2); !errors.Is(err, KILAP01KILPoolAP01ErrCapacity) {
		t.Fatalf("K+2 construction error = %v, want capacity overflow", err)
	}
}

func TestKILAP01KILPoolAP01DeterministicDigestAndImmutability(t *testing.T) {
	identity := KILAP01kilPoolAP01TestIdentity()
	a, b, c := KILAP01kilPoolAP01TestFactor("factor-a"), KILAP01kilPoolAP01TestFactor("factor-b"), KILAP01kilPoolAP01TestFactor("factor-c")
	factors := []KILAP01KILPoolAP01Factor{a, b}
	coefficients := []float64{0.75, -0.5}
	snapshot, err := KILAP01KILPoolAP01NewSnapshot(factors, coefficients, KILAP01KILPoolAP01SchemaV0, 2, identity, 7)
	if err != nil {
		t.Fatalf("snapshot rejected: %v", err)
	}
	factors[0].FactorID = "mutated"
	coefficients[0] = 999
	if got := KILAP01KILPoolAP01Factors(snapshot); got[0].FactorID != "factor-a" {
		t.Fatalf("input mutation leaked into snapshot: %+v", got)
	}
	if got := KILAP01KILPoolAP01Coefficients(snapshot); got[0] != 0.75 {
		t.Fatalf("input mutation leaked into snapshot: %v", got)
	}
	returnedFactors := KILAP01KILPoolAP01Factors(snapshot)
	returnedFactors[0].Digest = strings.Repeat("0", 64)
	returnedCoefficients := KILAP01KILPoolAP01Coefficients(snapshot)
	returnedCoefficients[0] = 123
	if got := KILAP01KILPoolAP01Factors(snapshot); got[0] != a {
		t.Fatalf("accessor mutation leaked into snapshot: %+v", got)
	}
	if got := KILAP01KILPoolAP01Coefficients(snapshot); got[0] != 0.75 {
		t.Fatalf("accessor mutation leaked into snapshot: %v", got)
	}

	repeat, err := KILAP01KILPoolAP01NewSnapshot([]KILAP01KILPoolAP01Factor{a, b}, []float64{0.75, -0.5}, KILAP01KILPoolAP01SchemaV0, 2, identity, 7)
	if err != nil {
		t.Fatalf("repeat snapshot rejected: %v", err)
	}
	if KILAP01KILPoolAP01Digest(snapshot) != KILAP01KILPoolAP01Digest(repeat) {
		t.Fatal("identical snapshots produced different digests")
	}
	variants := []KILAP01KILPoolAP01Snapshot{}
	changedRevision, _ := KILAP01KILPoolAP01NewSnapshot([]KILAP01KILPoolAP01Factor{a, b}, []float64{0.75, -0.5}, KILAP01KILPoolAP01SchemaV0, 2, identity, 8)
	variants = append(variants, changedRevision)
	changedOrder, _ := KILAP01KILPoolAP01NewSnapshot([]KILAP01KILPoolAP01Factor{b, a}, []float64{-0.5, 0.75}, KILAP01KILPoolAP01SchemaV0, 2, identity, 7)
	variants = append(variants, changedOrder)
	changedCapacity, _ := KILAP01KILPoolAP01NewSnapshot([]KILAP01KILPoolAP01Factor{a, b}, []float64{0.75, -0.5}, KILAP01KILPoolAP01SchemaV0, 3, identity, 7)
	variants = append(variants, changedCapacity)
	changedIdentity := identity
	changedIdentity.FitID = "fit-2"
	changedFit, _ := KILAP01KILPoolAP01NewSnapshot([]KILAP01KILPoolAP01Factor{a, b}, []float64{0.75, -0.5}, KILAP01KILPoolAP01SchemaV0, 2, changedIdentity, 7)
	variants = append(variants, changedFit)
	for i, variant := range variants {
		if KILAP01KILPoolAP01Digest(variant) == KILAP01KILPoolAP01Digest(snapshot) {
			t.Fatalf("variant %d did not change the digest", i)
		}
	}

	expanded, err := KILAP01KILPoolAP01Expand(snapshot, c, -0.125)
	if err != nil {
		t.Fatalf("expand rejected: %v", err)
	}
	expandedBefore := KILAP01KILPoolAP01Digest(expanded)
	expandedFactors := KILAP01KILPoolAP01Factors(expanded)
	expandedFactors[0].FactorID = "mutated"
	expandedCoefficients := KILAP01KILPoolAP01Coefficients(expanded)
	expandedCoefficients[1] = 42
	if KILAP01KILPoolAP01Digest(expanded) != expandedBefore || KILAP01KILPoolAP01Factors(expanded)[0].FactorID != "factor-a" || KILAP01KILPoolAP01Coefficients(expanded)[1] != -0.5 {
		t.Fatal("expansion result shares mutable storage with returned copies")
	}
	if KILAP01KILPoolAP01Digest(snapshot) != KILAP01KILPoolAP01Digest(repeat) {
		t.Fatal("expansion mutated the parent snapshot")
	}
}

func TestKILAP01KILPoolAP01RejectsInvalidInputs(t *testing.T) {
	identity := KILAP01kilPoolAP01TestIdentity()
	a, b := KILAP01kilPoolAP01TestFactor("factor-a"), KILAP01kilPoolAP01TestFactor("factor-b")
	valid, err := KILAP01KILPoolAP01NewSnapshot([]KILAP01KILPoolAP01Factor{a}, []float64{0.5}, KILAP01KILPoolAP01SchemaV0, 1, identity, 0)
	if err != nil {
		t.Fatalf("fixture rejected: %v", err)
	}

	if _, err := KILAP01KILPoolAP01NewSnapshot(nil, nil, "kil-pool/v1", 1, identity, 0); !errors.Is(err, KILAP01KILPoolAP01ErrVersion) {
		t.Fatalf("schema mismatch error = %v", err)
	}
	for _, capacity := range []int{0, -1, KILAP01KILPoolAP01MaxCapacity + 1} {
		if _, err := KILAP01KILPoolAP01NewSnapshot(nil, nil, KILAP01KILPoolAP01SchemaV0, capacity, identity, 0); !errors.Is(err, KILAP01KILPoolAP01ErrInvalid) {
			t.Fatalf("capacity %d error = %v", capacity, err)
		}
	}
	revisions := []int{-1}
	maxRev := int64(KILAP01KILPoolAP01MaxRevision)
	if maxRev < int64(^uint(0)>>1) {
		revisions = append(revisions, int(maxRev)+1)
	}
	for _, revision := range revisions {
		if _, err := KILAP01KILPoolAP01NewSnapshot(nil, nil, KILAP01KILPoolAP01SchemaV0, 1, identity, revision); !errors.Is(err, KILAP01KILPoolAP01ErrInvalid) {
			t.Fatalf("revision %d error = %v", revision, err)
		}
	}
	if _, err := KILAP01KILPoolAP01NewSnapshot([]KILAP01KILPoolAP01Factor{a}, nil, KILAP01KILPoolAP01SchemaV0, 1, identity, 0); !errors.Is(err, KILAP01KILPoolAP01ErrShape) {
		t.Fatalf("shape mismatch error = %v", err)
	}
	if _, err := KILAP01KILPoolAP01NewSnapshot([]KILAP01KILPoolAP01Factor{a, b}, []float64{0.5, 0.25}, KILAP01KILPoolAP01SchemaV0, 0, identity, 0); !errors.Is(err, KILAP01KILPoolAP01ErrInvalid) {
		t.Fatalf("bad capacity error = %v", err)
	}
	badIDs := []KILAP01KILPoolAP01Factor{
		{FactorID: "", Digest: a.Digest},
		{FactorID: " factor-a", Digest: a.Digest},
		{FactorID: "factor a", Digest: a.Digest},
		{FactorID: "factor-a", Digest: ""},
		{FactorID: "factor-a", Digest: strings.Repeat("a", 63)},
		{FactorID: "factor-a", Digest: strings.Repeat("z", 64)},
	}
	for _, bad := range badIDs {
		if _, err := KILAP01KILPoolAP01NewSnapshot([]KILAP01KILPoolAP01Factor{bad}, []float64{0.5}, KILAP01KILPoolAP01SchemaV0, 1, identity, 0); !errors.Is(err, KILAP01KILPoolAP01ErrInvalid) {
			t.Fatalf("bad factor %+v error = %v", bad, err)
		}
	}
	if _, err := KILAP01KILPoolAP01NewSnapshot([]KILAP01KILPoolAP01Factor{a, a}, []float64{0.5, 0.25}, KILAP01KILPoolAP01SchemaV0, 2, identity, 0); !errors.Is(err, KILAP01KILPoolAP01ErrDuplicate) {
		t.Fatalf("duplicate factor error = %v", err)
	}
	for _, coefficient := range []float64{math.NaN(), math.Inf(1), math.Inf(-1)} {
		if _, err := KILAP01KILPoolAP01NewSnapshot([]KILAP01KILPoolAP01Factor{a}, []float64{coefficient}, KILAP01KILPoolAP01SchemaV0, 1, identity, 0); !errors.Is(err, KILAP01KILPoolAP01ErrNonFinite) {
			t.Fatalf("coefficient %v error = %v", coefficient, err)
		}
	}
	badIdentities := []KILAP01KILPoolAP01Identity{}
	for i := 0; i < 5; i++ {
		bad := identity
		switch i {
		case 0:
			bad.ScalerID = ""
		case 1:
			bad.FitID = " "
		case 2:
			bad.CohortID = ""
		case 3:
			bad.CostID = ""
		case 4:
			bad.EvaluatorID = ""
		}
		badIdentities = append(badIdentities, bad)
	}
	for _, bad := range badIdentities {
		if _, err := KILAP01KILPoolAP01NewSnapshot(nil, nil, KILAP01KILPoolAP01SchemaV0, 1, bad, 0); !errors.Is(err, KILAP01KILPoolAP01ErrInvalid) {
			t.Fatalf("bad identity %+v error = %v", bad, err)
		}
	}

	before := KILAP01KILPoolAP01Digest(valid)
	if _, err := KILAP01KILPoolAP01Expand(valid, a, 0.25); !errors.Is(err, KILAP01KILPoolAP01ErrDuplicate) {
		t.Fatalf("duplicate candidate error = %v", err)
	}
	badCandidate := b
	badCandidate.FactorID = " factor-b"
	if _, err := KILAP01KILPoolAP01Expand(valid, badCandidate, 0.25); !errors.Is(err, KILAP01KILPoolAP01ErrInvalid) {
		t.Fatalf("invalid candidate error = %v", err)
	}
	for _, coefficient := range []float64{math.NaN(), math.Inf(1)} {
		if _, err := KILAP01KILPoolAP01Expand(valid, b, coefficient); !errors.Is(err, KILAP01KILPoolAP01ErrNonFinite) {
			t.Fatalf("new coefficient %v error = %v", coefficient, err)
		}
	}
	if _, err := KILAP01KILPoolAP01Expand(KILAP01KILPoolAP01Snapshot{}, b, 0); !errors.Is(err, KILAP01KILPoolAP01ErrVersion) {
		t.Fatalf("zero snapshot error = %v", err)
	}
	forged := valid
	forged.revision = 99
	if _, err := KILAP01KILPoolAP01Expand(forged, b, 0); !errors.Is(err, KILAP01KILPoolAP01ErrInvalid) {
		t.Fatalf("forged snapshot error = %v", err)
	}
	if KILAP01KILPoolAP01Digest(valid) != before || KILAP01KILPoolAP01Revision(valid) != 0 {
		t.Fatal("rejected expansion mutated the valid snapshot")
	}
}
