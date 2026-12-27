package strategy

import (
	"encoding/hex"
	"errors"
	"math"
	"testing"
)

func KILAP03kilPoolAP03TestCompatibility() KILAP03KILPoolAP03Compatibility {
	return KILAP03KILPoolAP03Compatibility{ScalerID: "scaler-1", FitID: "fit-1", UnitsID: "units-1"}
}

func KILAP03kilPoolAP03TestRequest() KILAP03KILPoolAP03Request {
	return KILAP03KILPoolAP03Request{
		OldOrder:              []string{"alpha", "beta", "gamma"},
		OldWeights:            []KILAP03KILPoolAP03OldWeight{{FactorID: "alpha", Coefficient: 0.125}, {FactorID: "beta", Coefficient: -0.5}, {FactorID: "gamma", Coefficient: 0.75}},
		ExpandedOrder:         []string{"gamma", "alpha", "delta", "beta"},
		NewFactorID:           "delta",
		OldCompatibility:      KILAP03kilPoolAP03TestCompatibility(),
		ExpandedCompatibility: KILAP03kilPoolAP03TestCompatibility(),
		Initialization:        KILAP03KILPoolAP03Initialization{Mode: KILAP03KILPoolAP03InitZero},
		Bounds:                KILAP03KILPoolAP03Bounds{Minimum: -1, Maximum: 1},
	}
}

func TestKILAP03KILPoolAP03PermutationAndAddedFactor(t *testing.T) {
	request := KILAP03kilPoolAP03TestRequest()
	oldOrderBefore := append([]string(nil), request.OldOrder...)
	oldWeightsBefore := append([]KILAP03KILPoolAP03OldWeight(nil), request.OldWeights...)
	expandedBefore := append([]string(nil), request.ExpandedOrder...)

	got, err := KILAP03KILPoolAP03WarmStartFrom(request)
	if err != nil {
		t.Fatalf("permuted expanded pool rejected: %v", err)
	}
	wantIDs := []string{"gamma", "alpha", "delta", "beta"}
	wantCoefficients := []float64{0.75, 0.125, 0, -0.5}
	if len(got.FactorIDs) != len(wantIDs) || len(got.Coefficients) != len(wantCoefficients) {
		t.Fatalf("unexpected result shape: %+v", got)
	}
	for i := range wantIDs {
		if got.FactorIDs[i] != wantIDs[i] {
			t.Fatalf("factorIDs[%d] = %q, want %q", i, got.FactorIDs[i], wantIDs[i])
		}
	}
	for i := range wantCoefficients {
		if got.Coefficients[i] != wantCoefficients[i] {
			t.Fatalf("coefficient[%d] = %v, want %v", i, got.Coefficients[i], wantCoefficients[i])
		}
	}
	if len(got.ProvenanceDigest) != 64 {
		t.Fatalf("digest length = %d, want 64", len(got.ProvenanceDigest))
	}
	if _, err := hex.DecodeString(got.ProvenanceDigest); err != nil {
		t.Fatalf("digest is not hex: %v", err)
	}
	for i := range oldOrderBefore {
		if request.OldOrder[i] != oldOrderBefore[i] || request.OldWeights[i] != oldWeightsBefore[i] {
			t.Fatal("request old inputs were mutated")
		}
	}
	for i := range expandedBefore {
		if request.ExpandedOrder[i] != expandedBefore[i] {
			t.Fatal("request expanded order was mutated")
		}
	}

	appended := KILAP03kilPoolAP03TestRequest()
	appended.ExpandedOrder = []string{"alpha", "beta", "gamma", "delta"}
	appendedGot, err := KILAP03KILPoolAP03WarmStartFrom(appended)
	if err != nil {
		t.Fatalf("appended expanded pool rejected: %v", err)
	}
	wantAppended := []float64{0.125, -0.5, 0.75, 0}
	for i := range wantAppended {
		if appendedGot.Coefficients[i] != wantAppended[i] {
			t.Fatalf("appended coefficient[%d] = %v, want %v", i, appendedGot.Coefficients[i], wantAppended[i])
		}
	}

	emptyOld := KILAP03kilPoolAP03TestRequest()
	emptyOld.OldOrder = nil
	emptyOld.OldWeights = nil
	emptyOld.ExpandedOrder = []string{"delta"}
	emptyGot, err := KILAP03KILPoolAP03WarmStartFrom(emptyOld)
	if err != nil {
		t.Fatalf("empty old initialization rejected: %v", err)
	}
	if len(emptyGot.FactorIDs) != 1 || emptyGot.FactorIDs[0] != "delta" || len(emptyGot.Coefficients) != 1 || emptyGot.Coefficients[0] != 0 {
		t.Fatalf("unexpected empty-old result: %+v", emptyGot)
	}
}

func TestKILAP03KILPoolAP03ZeroVsSeededReplay(t *testing.T) {
	oldOrder := []string{"alpha"}
	oldWeights := []KILAP03KILPoolAP03OldWeight{{FactorID: "alpha", Coefficient: 0.25}}
	compatibility := KILAP03kilPoolAP03TestCompatibility()
	bounds := KILAP03KILPoolAP03Bounds{Minimum: -0.75, Maximum: 0.75}

	zeroRequest := KILAP03KILPoolAP03Request{
		OldOrder:              oldOrder,
		OldWeights:            oldWeights,
		ExpandedOrder:         []string{"alpha", "delta"},
		NewFactorID:           "delta",
		OldCompatibility:      compatibility,
		ExpandedCompatibility: compatibility,
		Initialization:        KILAP03KILPoolAP03Initialization{Mode: KILAP03KILPoolAP03InitZero, Seed: 42},
		Bounds:                bounds,
	}
	zeroA, err := KILAP03KILPoolAP03WarmStartFrom(zeroRequest)
	if err != nil {
		t.Fatalf("zero initialization rejected: %v", err)
	}
	if zeroA.Coefficients[0] != 0.25 || zeroA.Coefficients[1] != 0 {
		t.Fatalf("unexpected zero result: %v", zeroA.Coefficients)
	}
	zeroRequest.Initialization.Seed = 999
	zeroB, err := KILAP03KILPoolAP03WarmStartFrom(zeroRequest)
	if err != nil {
		t.Fatalf("second zero initialization rejected: %v", err)
	}
	if zeroB.Coefficients[1] != 0 || zeroB.ProvenanceDigest != zeroA.ProvenanceDigest {
		t.Fatalf("zero initialization did not ignore seed replay: %+v vs %+v", zeroA, zeroB)
	}

	seededRequest := zeroRequest
	seededRequest.Initialization = KILAP03KILPoolAP03Initialization{Mode: KILAP03KILPoolAP03InitSeeded, Seed: 42}
	seededA, err := KILAP03KILPoolAP03WarmStartFrom(seededRequest)
	if err != nil {
		t.Fatalf("seeded initialization rejected: %v", err)
	}
	if seededA.Coefficients[0] != 0.25 {
		t.Fatalf("old coefficient changed under seeded mode: %v", seededA.Coefficients[0])
	}
	if got := seededA.Coefficients[1]; got < bounds.Minimum || got > bounds.Maximum || math.IsNaN(got) || math.IsInf(got, 0) {
		t.Fatalf("seeded coefficient %v outside declared bounds", got)
	}
	seededB, err := KILAP03KILPoolAP03WarmStartFrom(seededRequest)
	if err != nil {
		t.Fatalf("seeded replay rejected: %v", err)
	}
	if seededB.Coefficients[1] != seededA.Coefficients[1] || seededB.ProvenanceDigest != seededA.ProvenanceDigest {
		t.Fatalf("seeded replay was not deterministic: %+v vs %+v", seededA, seededB)
	}
	seededRequest.Initialization.Seed = 43
	seededOther, err := KILAP03KILPoolAP03WarmStartFrom(seededRequest)
	if err != nil {
		t.Fatalf("other seeded initialization rejected: %v", err)
	}
	if seededOther.ProvenanceDigest == seededA.ProvenanceDigest {
		t.Fatal("different seed did not change provenance digest")
	}
	otherFactor := seededRequest
	otherFactor.Initialization.Seed = 42
	otherFactor.NewFactorID = "epsilon"
	otherFactor.ExpandedOrder = []string{"alpha", "epsilon"}
	seededOtherFactor, err := KILAP03KILPoolAP03WarmStartFrom(otherFactor)
	if err != nil {
		t.Fatalf("other factor initialization rejected: %v", err)
	}
	if seededOtherFactor.ProvenanceDigest == seededA.ProvenanceDigest {
		t.Fatal("different new factor ID did not change provenance digest")
	}

	for seed := uint64(0); seed < 16; seed++ {
		loopRequest := seededRequest
		loopRequest.Initialization.Seed = seed
		first, err := KILAP03KILPoolAP03WarmStartFrom(loopRequest)
		if err != nil {
			t.Fatalf("seed %d rejected: %v", seed, err)
		}
		value := first.Coefficients[1]
		if value < bounds.Minimum || value > bounds.Maximum || math.IsNaN(value) || math.IsInf(value, 0) {
			t.Fatalf("seed %d value %v outside bounds", seed, value)
		}
		second, err := KILAP03KILPoolAP03WarmStartFrom(loopRequest)
		if err != nil || second.Coefficients[1] != value || second.ProvenanceDigest != first.ProvenanceDigest {
			t.Fatalf("seed %d replay mismatch: %+v vs %+v, err %v", seed, first, second, err)
		}
	}

	tight := seededRequest
	tight.Initialization.Seed = 42
	tight.OldWeights = []KILAP03KILPoolAP03OldWeight{{FactorID: "alpha", Coefficient: 0.3}}
	tight.Bounds = KILAP03KILPoolAP03Bounds{Minimum: 0.3, Maximum: 0.3}
	tightGot, err := KILAP03KILPoolAP03WarmStartFrom(tight)
	if err != nil {
		t.Fatalf("tight seeded bounds rejected: %v", err)
	}
	if tightGot.Coefficients[1] != 0.3 {
		t.Fatalf("tight seeded bound = %v, want 0.3", tightGot.Coefficients[1])
	}
}

func TestKILAP03KILPoolAP03BoundsAndInputImmutability(t *testing.T) {
	request := KILAP03kilPoolAP03TestRequest()
	request.Bounds = KILAP03KILPoolAP03Bounds{Minimum: -0.5, Maximum: 0.5}
	request.OldWeights = []KILAP03KILPoolAP03OldWeight{{FactorID: "alpha", Coefficient: 0.12345678901234567}, {FactorID: "beta", Coefficient: -0.5}, {FactorID: "gamma", Coefficient: 0.5}}
	oldOrderBefore := append([]string(nil), request.OldOrder...)
	oldWeightsBefore := append([]KILAP03KILPoolAP03OldWeight(nil), request.OldWeights...)
	expandedBefore := append([]string(nil), request.ExpandedOrder...)

	got, err := KILAP03KILPoolAP03WarmStartFrom(request)
	if err != nil {
		t.Fatalf("in-bounds request rejected: %v", err)
	}
	digestBefore := got.ProvenanceDigest
	coefficientsBefore := append([]float64(nil), got.Coefficients...)
	idsBefore := append([]string(nil), got.FactorIDs...)
	request.OldOrder[0] = "mutated"
	request.OldWeights[0].Coefficient = 99
	request.ExpandedOrder[0] = "mutated"
	if got.ProvenanceDigest != digestBefore {
		t.Fatal("input mutation changed result digest")
	}
	for i := range idsBefore {
		if got.FactorIDs[i] != idsBefore[i] {
			t.Fatalf("result FactorIDs alias request input at %d", i)
		}
	}
	for i := range coefficientsBefore {
		if got.Coefficients[i] != coefficientsBefore[i] {
			t.Fatalf("result coefficients alias request input at %d", i)
		}
	}
	if math.Float64bits(got.Coefficients[1]) != math.Float64bits(oldWeightsBefore[0].Coefficient) {
		t.Fatal("reused old coefficient was not preserved bit-exactly")
	}
	request.OldOrder[0] = oldOrderBefore[0]
	request.ExpandedOrder[0] = expandedBefore[0]
	request.OldWeights[0] = oldWeightsBefore[0]
	got, err = KILAP03KILPoolAP03WarmStartFrom(request)
	if err != nil || math.Float64bits(got.Coefficients[1]) != math.Float64bits(oldWeightsBefore[0].Coefficient) {
		t.Fatalf("exact old coefficient not preserved: got %v err %v", got.Coefficients, err)
	}

	zeroOutOfBounds := KILAP03kilPoolAP03TestRequest()
	zeroOutOfBounds.Bounds = KILAP03KILPoolAP03Bounds{Minimum: 0.25, Maximum: 0.5}
	if _, err := KILAP03KILPoolAP03WarmStartFrom(zeroOutOfBounds); !errors.Is(err, KILAP03KILPoolAP03ErrBounds) {
		t.Fatalf("zero outside bounds error = %v", err)
	}
	oldOutOfBounds := KILAP03kilPoolAP03TestRequest()
	oldOutOfBounds.Bounds = KILAP03KILPoolAP03Bounds{Minimum: -0.4, Maximum: 0.4}
	if _, err := KILAP03KILPoolAP03WarmStartFrom(oldOutOfBounds); !errors.Is(err, KILAP03KILPoolAP03ErrBounds) {
		t.Fatalf("old coefficient out of bounds error = %v", err)
	}
	for _, coefficient := range []float64{math.NaN(), math.Inf(1), math.Inf(-1)} {
		bad := KILAP03kilPoolAP03TestRequest()
		bad.OldWeights[0].Coefficient = coefficient
		if _, err := KILAP03KILPoolAP03WarmStartFrom(bad); !errors.Is(err, KILAP03KILPoolAP03ErrBounds) {
			t.Fatalf("old coefficient %v error = %v", coefficient, err)
		}
	}
	badBounds := []KILAP03KILPoolAP03Bounds{
		{Minimum: 0.5, Maximum: -0.5},
		{Minimum: math.NaN(), Maximum: 1},
		{Minimum: -1, Maximum: math.Inf(1)},
		{Minimum: -KILAP03KILPoolAP03MaxAbsCoefficient - 1, Maximum: 1},
		{Minimum: -1, Maximum: KILAP03KILPoolAP03MaxAbsCoefficient + 1},
	}
	for _, bounds := range badBounds {
		bad := KILAP03kilPoolAP03TestRequest()
		bad.Bounds = bounds
		if _, err := KILAP03KILPoolAP03WarmStartFrom(bad); !errors.Is(err, KILAP03KILPoolAP03ErrBounds) {
			t.Fatalf("bad bounds %+v error = %v", bounds, err)
		}
	}
}

func TestKILAP03KILPoolAP03RejectsInvalidInputs(t *testing.T) {
	cases := []struct {
		name   string
		mutate func(*KILAP03KILPoolAP03Request)
		want   error
	}{
		{"duplicate old order", func(r *KILAP03KILPoolAP03Request) { r.OldOrder[1] = "alpha" }, KILAP03KILPoolAP03ErrDuplicate},
		{"duplicate old weight", func(r *KILAP03KILPoolAP03Request) { r.OldWeights[1].FactorID = "alpha" }, KILAP03KILPoolAP03ErrDuplicate},
		{"old weight count", func(r *KILAP03KILPoolAP03Request) {
			r.OldWeights = append(r.OldWeights, KILAP03KILPoolAP03OldWeight{FactorID: "omega", Coefficient: 0})
		}, KILAP03KILPoolAP03ErrShape},
		{"reorder mismatch", func(r *KILAP03KILPoolAP03Request) {
			r.OldWeights[0], r.OldWeights[1] = r.OldWeights[1], r.OldWeights[0]
		}, KILAP03KILPoolAP03ErrReorder},
		{"reversed old weights", func(r *KILAP03KILPoolAP03Request) {
			r.OldWeights[0], r.OldWeights[2] = r.OldWeights[2], r.OldWeights[0]
		}, KILAP03KILPoolAP03ErrReorder},
		{"unknown old weight ID", func(r *KILAP03KILPoolAP03Request) { r.OldWeights[2].FactorID = "omega" }, KILAP03KILPoolAP03ErrUnknown},
		{"unknown expanded ID", func(r *KILAP03KILPoolAP03Request) { r.ExpandedOrder[0] = "omega" }, KILAP03KILPoolAP03ErrUnknown},
		{"duplicate expanded ID", func(r *KILAP03KILPoolAP03Request) { r.ExpandedOrder[1] = "gamma" }, KILAP03KILPoolAP03ErrDuplicate},
		{"new factor already old", func(r *KILAP03KILPoolAP03Request) { r.NewFactorID = "alpha" }, KILAP03KILPoolAP03ErrDuplicate},
		{"invalid old order ID", func(r *KILAP03KILPoolAP03Request) { r.OldOrder[0] = ""; r.OldWeights[0].FactorID = "" }, KILAP03KILPoolAP03ErrInvalid},
		{"invalid expanded ID", func(r *KILAP03KILPoolAP03Request) { r.ExpandedOrder[0] = " gamma" }, KILAP03KILPoolAP03ErrInvalid},
		{"invalid new ID", func(r *KILAP03KILPoolAP03Request) { r.NewFactorID = "" }, KILAP03KILPoolAP03ErrInvalid},
		{"expanded too short", func(r *KILAP03KILPoolAP03Request) { r.ExpandedOrder = r.ExpandedOrder[:3] }, KILAP03KILPoolAP03ErrShape},
		{"expanded too long", func(r *KILAP03KILPoolAP03Request) { r.ExpandedOrder = append(r.ExpandedOrder, "epsilon") }, KILAP03KILPoolAP03ErrShape},
		{"empty old with weight", func(r *KILAP03KILPoolAP03Request) { r.OldOrder = nil; r.ExpandedOrder = []string{"delta"} }, KILAP03KILPoolAP03ErrShape},
		{"unknown init mode", func(r *KILAP03KILPoolAP03Request) { r.Initialization.Mode = "gaussian" }, KILAP03KILPoolAP03ErrInvalid},
		{"scaler mismatch", func(r *KILAP03KILPoolAP03Request) { r.ExpandedCompatibility.ScalerID = "scaler-2" }, KILAP03KILPoolAP03ErrCompatibility},
		{"fit mismatch", func(r *KILAP03KILPoolAP03Request) { r.ExpandedCompatibility.FitID = "fit-2" }, KILAP03KILPoolAP03ErrCompatibility},
		{"units mismatch", func(r *KILAP03KILPoolAP03Request) { r.ExpandedCompatibility.UnitsID = "units-2" }, KILAP03KILPoolAP03ErrCompatibility},
		{"empty old compatibility", func(r *KILAP03KILPoolAP03Request) { r.OldCompatibility.FitID = "" }, KILAP03KILPoolAP03ErrInvalid},
		{"empty expanded compatibility", func(r *KILAP03KILPoolAP03Request) { r.ExpandedCompatibility.UnitsID = " " }, KILAP03KILPoolAP03ErrInvalid},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			request := KILAP03kilPoolAP03TestRequest()
			testCase.mutate(&request)
			if _, err := KILAP03KILPoolAP03WarmStartFrom(request); !errors.Is(err, testCase.want) {
				t.Fatalf("error = %v, want %v", err, testCase.want)
			}
		})
	}
}

func TestKILAP03KILPoolAP03DeterministicDigest(t *testing.T) {
	first, err := KILAP03KILPoolAP03WarmStartFrom(KILAP03kilPoolAP03TestRequest())
	if err != nil {
		t.Fatalf("fixture rejected: %v", err)
	}
	second, err := KILAP03KILPoolAP03WarmStartFrom(KILAP03kilPoolAP03TestRequest())
	if err != nil {
		t.Fatalf("repeat fixture rejected: %v", err)
	}
	if first.ProvenanceDigest != second.ProvenanceDigest {
		t.Fatal("identical requests produced different digests")
	}
	variants := []func(*KILAP03KILPoolAP03Request){}
	variants = append(variants, func(r *KILAP03KILPoolAP03Request) {
		r.Initialization = KILAP03KILPoolAP03Initialization{Mode: KILAP03KILPoolAP03InitSeeded, Seed: 42}
	})
	variants = append(variants, func(r *KILAP03KILPoolAP03Request) {
		r.Bounds = KILAP03KILPoolAP03Bounds{Minimum: -2, Maximum: 2}
	})
	variants = append(variants, func(r *KILAP03KILPoolAP03Request) {
		compatibility := KILAP03KILPoolAP03Compatibility{ScalerID: "scaler-2", FitID: "fit-1", UnitsID: "units-1"}
		r.OldCompatibility = compatibility
		r.ExpandedCompatibility = compatibility
	})
	variants = append(variants, func(r *KILAP03KILPoolAP03Request) {
		r.ExpandedOrder = []string{"alpha", "delta", "beta", "gamma"}
	})
	variants = append(variants, func(r *KILAP03KILPoolAP03Request) {
		r.OldWeights[0].Coefficient = 0.2
	})
	for i, mutate := range variants {
		request := KILAP03kilPoolAP03TestRequest()
		mutate(&request)
		got, err := KILAP03KILPoolAP03WarmStartFrom(request)
		if err != nil {
			t.Fatalf("variant %d rejected: %v", i, err)
		}
		if got.ProvenanceDigest == first.ProvenanceDigest {
			t.Fatalf("variant %d did not change provenance digest", i)
		}
		if len(got.ProvenanceDigest) != 64 {
			t.Fatalf("variant %d digest length = %d", i, len(got.ProvenanceDigest))
		}
	}
}
