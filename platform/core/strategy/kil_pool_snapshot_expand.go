// KILPoolAP01 implements an immutable research-only Alpha factor-pool
// snapshot and a single bounded k -> k+1 proposal expansion. It is a pure
// stdlib primitive: it performs no optimization, does not inherit metrics,
// and has no filesystem, network, clock, market, account or model access.
//
// All identifiers introduced by this card start with KILPoolAP01 (or its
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
	// KILPoolAP01SchemaV0 is the only pre-registered schema version.
	KILAP01KILPoolAP01SchemaV0 = "kil-pool/v0"
	// KILPoolAP01MaxCapacity bounds K and therefore all allocations.
	KILAP01KILPoolAP01MaxCapacity = 1024
	// KILPoolAP01MaxRevision bounds the monotone pool revision counter.
	KILAP01KILPoolAP01MaxRevision = int64(1)<<62 - 1
	// KILPoolAP01MaxIDLength bounds every bound identifier/digest slot.
	KILAP01KILPoolAP01MaxIDLength = 256
)

var (
	KILAP01KILPoolAP01ErrInvalid   = errors.New("KILPoolAP01: invalid input")
	KILAP01KILPoolAP01ErrDuplicate = errors.New("KILPoolAP01: duplicate factor ID")
	KILAP01KILPoolAP01ErrShape     = errors.New("KILPoolAP01: factor/coefficient shape mismatch")
	KILAP01KILPoolAP01ErrVersion   = errors.New("KILPoolAP01: unsupported schema version")
	KILAP01KILPoolAP01ErrNonFinite = errors.New("KILPoolAP01: non-finite coefficient")
	KILAP01KILPoolAP01ErrCapacity  = errors.New("KILPoolAP01: capacity overflow")
)

// KILPoolAP01Factor binds an ordered factor identity to its frozen digest.
type KILAP01KILPoolAP01Factor struct {
	FactorID string
	Digest   string
}

// KILPoolAP01Identity binds the shared scaler/fit/cohort/cost/evaluator
// identity required for a snapshot to be comparable with another snapshot.
type KILAP01KILPoolAP01Identity struct {
	ScalerID    string
	FitID       string
	CohortID    string
	CostID      string
	EvaluatorID string
}

// KILPoolAP01Snapshot is an immutable value: all fields are private and all
// accessors return copies. A snapshot may hold at most K+1 factors: K slots
// plus one bounded transient proposal slot. It never carries metrics.
type KILAP01KILPoolAP01Snapshot struct {
	factors      []KILAP01KILPoolAP01Factor
	coefficients []float64
	schema       string
	capacity     int
	identity     KILAP01KILPoolAP01Identity
	revision     int
	digest       string
}

// KILPoolAP01NewSnapshot validates and deep-copies the supplied pool. An
// empty initialization (no factors, no coefficients) is valid for any K>=1.
func KILAP01KILPoolAP01NewSnapshot(factors []KILAP01KILPoolAP01Factor, coefficients []float64, schema string, capacity int, identity KILAP01KILPoolAP01Identity, revision int) (KILAP01KILPoolAP01Snapshot, error) {
	snapshot := KILAP01KILPoolAP01Snapshot{
		factors:      append([]KILAP01KILPoolAP01Factor(nil), factors...),
		coefficients: append([]float64(nil), coefficients...),
		schema:       schema,
		capacity:     capacity,
		identity:     identity,
		revision:     revision,
	}
	if err := KILAP01kilPoolAP01Check(snapshot); err != nil {
		return KILAP01KILPoolAP01Snapshot{}, err
	}
	snapshot.digest = KILAP01kilPoolAP01Digest(snapshot)
	return snapshot, nil
}

// KILPoolAP01Expand adds exactly one new unique candidate to a verified
// snapshot and appends the caller-supplied new coefficient. The coefficient
// is accepted verbatim (for example zero or a warm start supplied by AP03);
// this primitive never optimizes it. The parent snapshot is not mutated.
func KILAP01KILPoolAP01Expand(snapshot KILAP01KILPoolAP01Snapshot, candidate KILAP01KILPoolAP01Factor, newCoefficient float64) (KILAP01KILPoolAP01Snapshot, error) {
	if err := KILAP01kilPoolAP01Check(snapshot); err != nil {
		return KILAP01KILPoolAP01Snapshot{}, err
	}
	if snapshot.digest == "" || snapshot.digest != KILAP01kilPoolAP01Digest(snapshot) {
		return KILAP01KILPoolAP01Snapshot{}, fmt.Errorf("%w: snapshot digest mismatch", KILAP01KILPoolAP01ErrInvalid)
	}
	if err := KILAP01kilPoolAP01ValidateFactor(candidate); err != nil {
		return KILAP01KILPoolAP01Snapshot{}, err
	}
	if math.IsNaN(newCoefficient) || math.IsInf(newCoefficient, 0) {
		return KILAP01KILPoolAP01Snapshot{}, fmt.Errorf("%w: new coefficient", KILAP01KILPoolAP01ErrNonFinite)
	}
	if len(snapshot.factors) >= snapshot.capacity+1 {
		return KILAP01KILPoolAP01Snapshot{}, fmt.Errorf("%w: K+1 transient slot is full", KILAP01KILPoolAP01ErrCapacity)
	}
	for _, factor := range snapshot.factors {
		if factor.FactorID == candidate.FactorID {
			return KILAP01KILPoolAP01Snapshot{}, fmt.Errorf("%w: %q", KILAP01KILPoolAP01ErrDuplicate, candidate.FactorID)
		}
	}
	if int64(snapshot.revision) >= KILAP01KILPoolAP01MaxRevision {
		return KILAP01KILPoolAP01Snapshot{}, fmt.Errorf("%w: revision exhausted", KILAP01KILPoolAP01ErrInvalid)
	}
	expanded := KILAP01KILPoolAP01Snapshot{
		factors:      make([]KILAP01KILPoolAP01Factor, len(snapshot.factors)+1),
		coefficients: make([]float64, len(snapshot.coefficients)+1),
		schema:       snapshot.schema,
		capacity:     snapshot.capacity,
		identity:     snapshot.identity,
		revision:     snapshot.revision + 1,
	}
	copy(expanded.factors, snapshot.factors)
	copy(expanded.coefficients, snapshot.coefficients)
	expanded.factors[len(snapshot.factors)] = candidate
	expanded.coefficients[len(snapshot.coefficients)] = newCoefficient
	expanded.digest = KILAP01kilPoolAP01Digest(expanded)
	return expanded, nil
}

// KILPoolAP01Factors returns a copy of the ordered factor bindings.
func KILAP01KILPoolAP01Factors(snapshot KILAP01KILPoolAP01Snapshot) []KILAP01KILPoolAP01Factor {
	out := make([]KILAP01KILPoolAP01Factor, len(snapshot.factors))
	copy(out, snapshot.factors)
	return out
}

// KILPoolAP01Coefficients returns a copy of the coefficient vector.
func KILAP01KILPoolAP01Coefficients(snapshot KILAP01KILPoolAP01Snapshot) []float64 {
	out := make([]float64, len(snapshot.coefficients))
	copy(out, snapshot.coefficients)
	return out
}

// KILPoolAP01Schema returns the bound schema version.
func KILAP01KILPoolAP01Schema(snapshot KILAP01KILPoolAP01Snapshot) string { return snapshot.schema }

// KILPoolAP01Capacity returns the bound nominal capacity K.
func KILAP01KILPoolAP01Capacity(snapshot KILAP01KILPoolAP01Snapshot) int { return snapshot.capacity }

// KILPoolAP01IdentityOf returns the bound identity value.
func KILAP01KILPoolAP01IdentityOf(snapshot KILAP01KILPoolAP01Snapshot) KILAP01KILPoolAP01Identity {
	return snapshot.identity
}

// KILPoolAP01Revision returns the monotone pool revision.
func KILAP01KILPoolAP01Revision(snapshot KILAP01KILPoolAP01Snapshot) int { return snapshot.revision }

// KILPoolAP01Digest returns the deterministic SHA-256 snapshot digest.
func KILAP01KILPoolAP01Digest(snapshot KILAP01KILPoolAP01Snapshot) string { return snapshot.digest }

func KILAP01kilPoolAP01Check(snapshot KILAP01KILPoolAP01Snapshot) error {
	if snapshot.schema != KILAP01KILPoolAP01SchemaV0 {
		return fmt.Errorf("%w: %q", KILAP01KILPoolAP01ErrVersion, snapshot.schema)
	}
	if snapshot.capacity < 1 || snapshot.capacity > KILAP01KILPoolAP01MaxCapacity {
		return fmt.Errorf("%w: capacity %d", KILAP01KILPoolAP01ErrInvalid, snapshot.capacity)
	}
	if int64(snapshot.revision) < 0 || int64(snapshot.revision) > KILAP01KILPoolAP01MaxRevision {
		return fmt.Errorf("%w: revision %d", KILAP01KILPoolAP01ErrInvalid, snapshot.revision)
	}
	if err := KILAP01kilPoolAP01ValidateIdentity(snapshot.identity); err != nil {
		return err
	}
	if len(snapshot.factors) > snapshot.capacity+1 {
		return fmt.Errorf("%w: %d factors for capacity %d", KILAP01KILPoolAP01ErrCapacity, len(snapshot.factors), snapshot.capacity)
	}
	if len(snapshot.factors) != len(snapshot.coefficients) {
		return fmt.Errorf("%w: %d factors, %d coefficients", KILAP01KILPoolAP01ErrShape, len(snapshot.factors), len(snapshot.coefficients))
	}
	seen := make(map[string]struct{}, len(snapshot.factors))
	for _, factor := range snapshot.factors {
		if err := KILAP01kilPoolAP01ValidateFactor(factor); err != nil {
			return err
		}
		if _, exists := seen[factor.FactorID]; exists {
			return fmt.Errorf("%w: %q", KILAP01KILPoolAP01ErrDuplicate, factor.FactorID)
		}
		seen[factor.FactorID] = struct{}{}
	}
	for _, coefficient := range snapshot.coefficients {
		if math.IsNaN(coefficient) || math.IsInf(coefficient, 0) {
			return fmt.Errorf("%w: coefficient", KILAP01KILPoolAP01ErrNonFinite)
		}
	}
	return nil
}

func KILAP01kilPoolAP01ValidateFactor(factor KILAP01KILPoolAP01Factor) error {
	if !KILAP01kilPoolAP01ValidID(factor.FactorID) {
		return fmt.Errorf("%w: factor ID", KILAP01KILPoolAP01ErrInvalid)
	}
	if len(factor.Digest) != 64 {
		return fmt.Errorf("%w: factor digest length", KILAP01KILPoolAP01ErrInvalid)
	}
	if _, err := hex.DecodeString(factor.Digest); err != nil {
		return fmt.Errorf("%w: factor digest is not hex", KILAP01KILPoolAP01ErrInvalid)
	}
	return nil
}

func KILAP01kilPoolAP01ValidateIdentity(identity KILAP01KILPoolAP01Identity) error {
	ids := []string{identity.ScalerID, identity.FitID, identity.CohortID, identity.CostID, identity.EvaluatorID}
	for _, id := range ids {
		if !KILAP01kilPoolAP01ValidID(id) {
			return fmt.Errorf("%w: identity field", KILAP01KILPoolAP01ErrInvalid)
		}
	}
	return nil
}

func KILAP01kilPoolAP01ValidID(id string) bool {
	if id == "" || len(id) > KILAP01KILPoolAP01MaxIDLength || strings.TrimSpace(id) != id {
		return false
	}
	for _, r := range id {
		if unicode.IsSpace(r) || unicode.IsControl(r) {
			return false
		}
	}
	return true
}

func KILAP01kilPoolAP01Digest(snapshot KILAP01KILPoolAP01Snapshot) string {
	h := sha256.New()
	_, _ = h.Write([]byte("kil-pool-ap01-snapshot-v0\x00"))
	KILAP01kilPoolAP01HashString(h, snapshot.schema)
	KILAP01kilPoolAP01HashUint64(h, uint64(snapshot.capacity))
	KILAP01kilPoolAP01HashUint64(h, uint64(snapshot.revision))
	KILAP01kilPoolAP01HashString(h, snapshot.identity.ScalerID)
	KILAP01kilPoolAP01HashString(h, snapshot.identity.FitID)
	KILAP01kilPoolAP01HashString(h, snapshot.identity.CohortID)
	KILAP01kilPoolAP01HashString(h, snapshot.identity.CostID)
	KILAP01kilPoolAP01HashString(h, snapshot.identity.EvaluatorID)
	KILAP01kilPoolAP01HashUint64(h, uint64(len(snapshot.factors)))
	for _, factor := range snapshot.factors {
		KILAP01kilPoolAP01HashString(h, factor.FactorID)
		KILAP01kilPoolAP01HashString(h, factor.Digest)
	}
	KILAP01kilPoolAP01HashUint64(h, uint64(len(snapshot.coefficients)))
	for _, coefficient := range snapshot.coefficients {
		KILAP01kilPoolAP01HashUint64(h, math.Float64bits(coefficient))
	}
	return hex.EncodeToString(h.Sum(nil))
}

func KILAP01kilPoolAP01HashString(h hash.Hash, value string) {
	KILAP01kilPoolAP01HashUint64(h, uint64(len(value)))
	_, _ = h.Write([]byte(value))
}

func KILAP01kilPoolAP01HashUint64(h hash.Hash, value uint64) {
	var buf [8]byte
	binary.BigEndian.PutUint64(buf[:], value)
	_, _ = h.Write(buf[:])
}
