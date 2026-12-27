// KILPoolAP03 constructs a deterministic warm-start coefficient vector for a
// k -> k+1 expanded Alpha factor pool. Old coefficients are reused verbatim
// by canonical factor ID (never by slice position), while the single new
// factor receives either a pre-registered zero or a deterministic bounded
// seeded value. This is a pure stdlib research primitive: it is not an
// optimizer, does not interpret risk or leverage, and performs no filesystem,
// network, clock, market, account or model access.
//
// All identifiers introduced by this card start with KILPoolAP03 (or its
// lower-case test/helper form) so the primitive can coexist with sibling
// KIL-POOL cards in package strategy.
package strategy

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"hash"
	"math"
	"strings"
	"unicode"
)

const (
	// KILPoolAP03InitZero pre-registers a zero weight for the new factor.
	KILAP03KILPoolAP03InitZero = "zero"
	// KILPoolAP03InitSeeded derives a bounded value from Seed and factor ID.
	KILAP03KILPoolAP03InitSeeded = "seeded"
	// KILPoolAP03MaxIDLength bounds every factor and identity identifier.
	KILAP03KILPoolAP03MaxIDLength = 256
	// KILPoolAP03MaxFactors bounds the request's old and expanded vectors.
	KILAP03KILPoolAP03MaxFactors = 4096
	// KILPoolAP03MaxAbsCoefficient bounds both declared bounds and values.
	KILAP03KILPoolAP03MaxAbsCoefficient = 1e6
)

var (
	KILAP03KILPoolAP03ErrInvalid       = errors.New("KILPoolAP03: invalid input")
	KILAP03KILPoolAP03ErrDuplicate     = errors.New("KILPoolAP03: duplicate factor ID")
	KILAP03KILPoolAP03ErrReorder       = errors.New("KILPoolAP03: reorder mismatch")
	KILAP03KILPoolAP03ErrUnknown       = errors.New("KILPoolAP03: unknown old factor ID")
	KILAP03KILPoolAP03ErrShape         = errors.New("KILPoolAP03: shape mismatch")
	KILAP03KILPoolAP03ErrCompatibility = errors.New("KILPoolAP03: incompatible scaler/fit/units identity")
	KILAP03KILPoolAP03ErrBounds        = errors.New("KILPoolAP03: non-finite or out-of-bounds coefficient")
)

// KILPoolAP03OldWeight binds one old coefficient to its canonical factor ID.
type KILAP03KILPoolAP03OldWeight struct {
	FactorID    string
	Coefficient float64
}

// KILPoolAP03Compatibility binds the scaler/fit/units identity that must be
// identical for every reused weight.
type KILAP03KILPoolAP03Compatibility struct {
	ScalerID string
	FitID    string
	UnitsID  string
}

// KILPoolAP03Initialization selects zero or seeded bounded initialization.
type KILAP03KILPoolAP03Initialization struct {
	Mode string
	Seed uint64
}

// KILPoolAP03Bounds is the inclusive pre-registered coefficient domain.
type KILAP03KILPoolAP03Bounds struct {
	Minimum float64
	Maximum float64
}

// KILPoolAP03Request describes one warm-start construction. OldWeights must
// be in OldOrder order, but ExpandedOrder may permute old factors and place
// the new factor at any single position. Nothing in the request is mutated.
type KILAP03KILPoolAP03Request struct {
	OldOrder              []string
	OldWeights            []KILAP03KILPoolAP03OldWeight
	ExpandedOrder         []string
	NewFactorID           string
	OldCompatibility      KILAP03KILPoolAP03Compatibility
	ExpandedCompatibility KILAP03KILPoolAP03Compatibility
	Initialization        KILAP03KILPoolAP03Initialization
	Bounds                KILAP03KILPoolAP03Bounds
}

// KILPoolAP03WarmStart is the resulting initial weight vector and its
// deterministic provenance digest. The slices are owned by the result.
type KILAP03KILPoolAP03WarmStart struct {
	FactorIDs        []string
	Coefficients     []float64
	ProvenanceDigest string
}

// KILPoolAP03WarmStartFrom validates the request and returns the warm-start
// vector without mutating any input. On error no partial valid result exists.
func KILAP03KILPoolAP03WarmStartFrom(request KILAP03KILPoolAP03Request) (KILAP03KILPoolAP03WarmStart, error) {
	if err := KILAP03kilPoolAP03ValidateBounds(request.Bounds); err != nil {
		return KILAP03KILPoolAP03WarmStart{}, err
	}
	if request.Initialization.Mode != KILAP03KILPoolAP03InitZero && request.Initialization.Mode != KILAP03KILPoolAP03InitSeeded {
		return KILAP03KILPoolAP03WarmStart{}, fmt.Errorf("%w: initialization mode %q", KILAP03KILPoolAP03ErrInvalid, request.Initialization.Mode)
	}
	effectiveSeed := request.Initialization.Seed
	if request.Initialization.Mode == KILAP03KILPoolAP03InitZero {
		effectiveSeed = 0
	}
	if err := KILAP03kilPoolAP03ValidateCompatibility(request.OldCompatibility); err != nil {
		return KILAP03KILPoolAP03WarmStart{}, err
	}
	if err := KILAP03kilPoolAP03ValidateCompatibility(request.ExpandedCompatibility); err != nil {
		return KILAP03KILPoolAP03WarmStart{}, err
	}
	if request.OldCompatibility != request.ExpandedCompatibility {
		return KILAP03KILPoolAP03WarmStart{}, fmt.Errorf("%w", KILAP03KILPoolAP03ErrCompatibility)
	}
	if len(request.OldOrder) > KILAP03KILPoolAP03MaxFactors || len(request.ExpandedOrder) > KILAP03KILPoolAP03MaxFactors {
		return KILAP03KILPoolAP03WarmStart{}, fmt.Errorf("%w: factor count exceeds bound", KILAP03KILPoolAP03ErrInvalid)
	}
	if len(request.OldWeights) != len(request.OldOrder) {
		return KILAP03KILPoolAP03WarmStart{}, fmt.Errorf("%w: %d old weights for %d old IDs", KILAP03KILPoolAP03ErrShape, len(request.OldWeights), len(request.OldOrder))
	}

	oldIndex := make(map[string]int, len(request.OldOrder))
	for index, id := range request.OldOrder {
		if !KILAP03kilPoolAP03ValidID(id) {
			return KILAP03KILPoolAP03WarmStart{}, fmt.Errorf("%w: old factor ID", KILAP03KILPoolAP03ErrInvalid)
		}
		if _, exists := oldIndex[id]; exists {
			return KILAP03KILPoolAP03WarmStart{}, fmt.Errorf("%w: old order %q", KILAP03KILPoolAP03ErrDuplicate, id)
		}
		oldIndex[id] = index
	}
	oldCoefficients := make([]float64, len(request.OldOrder))
	seenWeights := make(map[string]struct{}, len(request.OldWeights))
	for index, weight := range request.OldWeights {
		if !KILAP03kilPoolAP03ValidID(weight.FactorID) {
			return KILAP03KILPoolAP03WarmStart{}, fmt.Errorf("%w: old weight ID", KILAP03KILPoolAP03ErrInvalid)
		}
		if _, exists := seenWeights[weight.FactorID]; exists {
			return KILAP03KILPoolAP03WarmStart{}, fmt.Errorf("%w: old weight %q", KILAP03KILPoolAP03ErrDuplicate, weight.FactorID)
		}
		seenWeights[weight.FactorID] = struct{}{}
		oldPosition, known := oldIndex[weight.FactorID]
		if !known {
			return KILAP03KILPoolAP03WarmStart{}, fmt.Errorf("%w: %q", KILAP03KILPoolAP03ErrUnknown, weight.FactorID)
		}
		if oldPosition != index {
			return KILAP03KILPoolAP03WarmStart{}, fmt.Errorf("%w: old weight %q at %d, old order declares %d", KILAP03KILPoolAP03ErrReorder, weight.FactorID, index, oldPosition)
		}
		if err := KILAP03kilPoolAP03ValidateCoefficient(weight.Coefficient, request.Bounds); err != nil {
			return KILAP03KILPoolAP03WarmStart{}, err
		}
		oldCoefficients[index] = weight.Coefficient
	}

	if !KILAP03kilPoolAP03ValidID(request.NewFactorID) {
		return KILAP03KILPoolAP03WarmStart{}, fmt.Errorf("%w: new factor ID", KILAP03KILPoolAP03ErrInvalid)
	}
	if _, exists := oldIndex[request.NewFactorID]; exists {
		return KILAP03KILPoolAP03WarmStart{}, fmt.Errorf("%w: new factor %q already in old pool", KILAP03KILPoolAP03ErrDuplicate, request.NewFactorID)
	}
	if len(request.ExpandedOrder) != len(request.OldOrder)+1 {
		return KILAP03KILPoolAP03WarmStart{}, fmt.Errorf("%w: %d expanded IDs for %d old IDs", KILAP03KILPoolAP03ErrShape, len(request.ExpandedOrder), len(request.OldOrder))
	}
	expandedSeen := make(map[string]struct{}, len(request.ExpandedOrder))
	newCount := 0
	for _, id := range request.ExpandedOrder {
		if !KILAP03kilPoolAP03ValidID(id) {
			return KILAP03KILPoolAP03WarmStart{}, fmt.Errorf("%w: expanded factor ID", KILAP03KILPoolAP03ErrInvalid)
		}
		if _, exists := expandedSeen[id]; exists {
			return KILAP03KILPoolAP03WarmStart{}, fmt.Errorf("%w: expanded %q", KILAP03KILPoolAP03ErrDuplicate, id)
		}
		expandedSeen[id] = struct{}{}
		if id == request.NewFactorID {
			newCount++
			continue
		}
		if _, known := oldIndex[id]; !known {
			return KILAP03KILPoolAP03WarmStart{}, fmt.Errorf("%w: %q", KILAP03KILPoolAP03ErrUnknown, id)
		}
	}
	if newCount != 1 {
		return KILAP03KILPoolAP03WarmStart{}, fmt.Errorf("%w: new factor must appear exactly once", KILAP03KILPoolAP03ErrShape)
	}

	var newCoefficient float64
	switch request.Initialization.Mode {
	case KILAP03KILPoolAP03InitZero:
		newCoefficient = 0
	case KILAP03KILPoolAP03InitSeeded:
		newCoefficient = KILAP03kilPoolAP03SeededCoefficient(effectiveSeed, request.NewFactorID, request.Bounds)
	}
	if err := KILAP03kilPoolAP03ValidateCoefficient(newCoefficient, request.Bounds); err != nil {
		return KILAP03KILPoolAP03WarmStart{}, err
	}

	outputIDs := append([]string(nil), request.ExpandedOrder...)
	outputCoefficients := make([]float64, len(outputIDs))
	for index, id := range outputIDs {
		if id == request.NewFactorID {
			outputCoefficients[index] = newCoefficient
			continue
		}
		outputCoefficients[index] = oldCoefficients[oldIndex[id]]
	}
	digest := KILAP03kilPoolAP03Digest(request, effectiveSeed, outputCoefficients)
	return KILAP03KILPoolAP03WarmStart{
		FactorIDs:        outputIDs,
		Coefficients:     outputCoefficients,
		ProvenanceDigest: digest,
	}, nil
}

func KILAP03kilPoolAP03ValidateBounds(bounds KILAP03KILPoolAP03Bounds) error {
	if math.IsNaN(bounds.Minimum) || math.IsInf(bounds.Minimum, 0) || math.IsNaN(bounds.Maximum) || math.IsInf(bounds.Maximum, 0) {
		return fmt.Errorf("%w: non-finite bound", KILAP03KILPoolAP03ErrBounds)
	}
	if bounds.Minimum > bounds.Maximum {
		return fmt.Errorf("%w: minimum exceeds maximum", KILAP03KILPoolAP03ErrBounds)
	}
	if bounds.Minimum < -KILAP03KILPoolAP03MaxAbsCoefficient || bounds.Maximum > KILAP03KILPoolAP03MaxAbsCoefficient {
		return fmt.Errorf("%w: bound exceeds absolute limit", KILAP03KILPoolAP03ErrBounds)
	}
	if math.IsInf(bounds.Maximum-bounds.Minimum, 0) || math.IsNaN(bounds.Maximum-bounds.Minimum) {
		return fmt.Errorf("%w: non-finite bound span", KILAP03KILPoolAP03ErrBounds)
	}
	return nil
}

func KILAP03kilPoolAP03ValidateCoefficient(coefficient float64, bounds KILAP03KILPoolAP03Bounds) error {
	if math.IsNaN(coefficient) || math.IsInf(coefficient, 0) {
		return fmt.Errorf("%w: non-finite coefficient", KILAP03KILPoolAP03ErrBounds)
	}
	if coefficient < bounds.Minimum || coefficient > bounds.Maximum {
		return fmt.Errorf("%w: coefficient outside declared bounds", KILAP03KILPoolAP03ErrBounds)
	}
	return nil
}

func KILAP03kilPoolAP03ValidateCompatibility(compatibility KILAP03KILPoolAP03Compatibility) error {
	if !KILAP03kilPoolAP03ValidID(compatibility.ScalerID) || !KILAP03kilPoolAP03ValidID(compatibility.FitID) || !KILAP03kilPoolAP03ValidID(compatibility.UnitsID) {
		return fmt.Errorf("%w: scaler/fit/units identity", KILAP03KILPoolAP03ErrInvalid)
	}
	return nil
}

func KILAP03kilPoolAP03ValidID(id string) bool {
	if id == "" || len(id) > KILAP03KILPoolAP03MaxIDLength || strings.TrimSpace(id) != id {
		return false
	}
	for _, r := range id {
		if unicode.IsSpace(r) || unicode.IsControl(r) {
			return false
		}
	}
	return true
}

// kilPoolAP03SeededCoefficient mixes the explicit seed with the canonical
// factor ID and maps one SplitMix64 output into the inclusive bounds. The
// mapping is replayable from the request alone and uses no global state.
func KILAP03kilPoolAP03SeededCoefficient(seed uint64, factorID string, bounds KILAP03KILPoolAP03Bounds) float64 {
	sum := sha256.Sum256([]byte("kil-pool-ap03-init-v0\x00" + factorID))
	state := seed ^ binary.BigEndian.Uint64(sum[:8])
	unit := float64(KILAP03kilPoolAP03SplitMix64(&state)>>11) * (1.0 / float64(uint64(1)<<53))
	return bounds.Minimum + (bounds.Maximum-bounds.Minimum)*unit
}

func KILAP03kilPoolAP03SplitMix64(state *uint64) uint64 {
	*state += 0x9e3779b97f4a7c15
	value := *state
	value = (value ^ (value >> 30)) * 0xbf58476d1ce4e5b9
	value = (value ^ (value >> 27)) * 0x94d049bb133111eb
	return value ^ (value >> 31)
}

func KILAP03kilPoolAP03Digest(request KILAP03KILPoolAP03Request, effectiveSeed uint64, outputCoefficients []float64) string {
	h := sha256.New()
	_, _ = h.Write([]byte("kil-pool-ap03-warm-start-v0\x00"))
	KILAP03kilPoolAP03HashUint64(h, uint64(len(request.OldOrder)))
	for _, id := range request.OldOrder {
		KILAP03kilPoolAP03HashString(h, id)
	}
	KILAP03kilPoolAP03HashUint64(h, uint64(len(request.OldWeights)))
	for _, weight := range request.OldWeights {
		KILAP03kilPoolAP03HashString(h, weight.FactorID)
		KILAP03kilPoolAP03HashUint64(h, math.Float64bits(weight.Coefficient))
	}
	KILAP03kilPoolAP03HashUint64(h, uint64(len(request.ExpandedOrder)))
	for _, id := range request.ExpandedOrder {
		KILAP03kilPoolAP03HashString(h, id)
	}
	KILAP03kilPoolAP03HashString(h, request.NewFactorID)
	KILAP03kilPoolAP03HashString(h, request.OldCompatibility.ScalerID)
	KILAP03kilPoolAP03HashString(h, request.OldCompatibility.FitID)
	KILAP03kilPoolAP03HashString(h, request.OldCompatibility.UnitsID)
	KILAP03kilPoolAP03HashString(h, request.ExpandedCompatibility.ScalerID)
	KILAP03kilPoolAP03HashString(h, request.ExpandedCompatibility.FitID)
	KILAP03kilPoolAP03HashString(h, request.ExpandedCompatibility.UnitsID)
	KILAP03kilPoolAP03HashString(h, request.Initialization.Mode)
	KILAP03kilPoolAP03HashUint64(h, effectiveSeed)
	KILAP03kilPoolAP03HashUint64(h, math.Float64bits(request.Bounds.Minimum))
	KILAP03kilPoolAP03HashUint64(h, math.Float64bits(request.Bounds.Maximum))
	KILAP03kilPoolAP03HashUint64(h, uint64(len(outputCoefficients)))
	for _, coefficient := range outputCoefficients {
		KILAP03kilPoolAP03HashUint64(h, math.Float64bits(coefficient))
	}
	return hex.EncodeToString(h.Sum(nil))
}

func KILAP03kilPoolAP03HashString(h hash.Hash, value string) {
	KILAP03kilPoolAP03HashUint64(h, uint64(len(value)))
	_, _ = h.Write([]byte(value))
}

func KILAP03kilPoolAP03HashUint64(h hash.Hash, value uint64) {
	var buf [8]byte
	binary.BigEndian.PutUint64(buf[:], value)
	_, _ = h.Write(buf[:])
}
