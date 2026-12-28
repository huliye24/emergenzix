package strategy

import (
	"errors"
	"sync"
)

// KILFEApplicabilityGate provides deterministic classification of factor evidence applicability
// relative to caller supplied frozen market condition profiles.
// The gate stores pre‑registered factor specifications and serves stateful look‑ups.
// All identifiers are prefixed with KILFE to avoid collision with other strategy codes.

// KILFEResult represents the applicability verdict returned by the gate.
// The values are intentionally limited to a controlled set.
// IN_SCOPE   – factor evidence is applicable to the supplied profile.
// OUT_OF_SCOPE – factor evidence is known not to apply to the supplied profile.
// UNKNOWN   – factor or profile is unknown to the gate.
// These constants mirror the behaviour of the original architecture.

type KILFE15KILFEResult string

const (
	KILFE15KILFEResultInScope    KILFE15KILFEResult = "IN_SCOPE"
	KILFE15KILFEResultOutOfScope KILFE15KILFEResult = "OUT_OF_SCOPE"
	KILFE15KILFEResultUnknown    KILFE15KILFEResult = "UNKNOWN"
)

// KILFEFactorSpec encapsulates the registration data for a single factor.
// Only exact matches of factor id and version are considered valid.
// A set of supported profile hashes is stored for quick lookup.

type KILFE15KILFEFactorSpec struct {
	ID                string
	Version           int
	SchemaHash        string
	SupportedProfiles map[string]struct{}
}

// KILFEApplicabilityGate holds all registered factor specifications and
// performs look‑ups to determine applicability of evidence against a profile.

type KILFE15KILFEApplicabilityGate struct {
	mu    sync.RWMutex
	specs map[string]*KILFE15KILFEFactorSpec
}

// NewKILFEApplicabilityGate creates a blank gate ready for registrations.
func KILFE15NewKILFEApplicabilityGate() *KILFE15KILFEApplicabilityGate {
	return &KILFE15KILFEApplicabilityGate{specs: map[string]*KILFE15KILFEFactorSpec{}}
}

// KILFERegisterFactor registers a factor specification with the gate.
// The function validates that the id is non‑empty and that the version is > 0.
// The list of supported profile hashes may be empty – meaning the factor has
// no known support and all look‑ups will result in OUT_OF_SCOPE.
func (g *KILFE15KILFEApplicabilityGate) KILFERegisterFactor(id string, version int, schemaHash string, supported []string) error {
	if id == "" {
		return errors.New("factor id is empty")
	}
	if version <= 0 {
		return errors.New("factor version must be > 0")
	}
	key := id
	g.mu.Lock()
	defer g.mu.Unlock()
	if _, exists := g.specs[key]; exists {
		return errors.New("factor already registered")
	}
	spec := &KILFE15KILFEFactorSpec{ID: id, Version: version, SchemaHash: schemaHash, SupportedProfiles: map[string]struct{}{}}
	for _, h := range supported {
		spec.SupportedProfiles[h] = struct{}{}
	}
	g.specs[key] = spec
	return nil
}

// KILFECheckApplicability evaluates whether evidence for the supplied factor
// and profile is applicable.  The function returns one of the KILFEResult
// constants and an error if validation of the inputs fails.
//
// Parameters: factorID – identifier of the factor under investigation.
//
//	factorVersion – version number that must match the registered
//	version exactly.
//	profileHash – the hash of the caller supplied frozen profile.
func (g *KILFE15KILFEApplicabilityGate) KILFECheckApplicability(factorID string, factorVersion int, profileHash string) (KILFE15KILFEResult, error) {
	if factorID == "" {
		return KILFE15KILFEResultUnknown, errors.New("factor id is empty")
	}
	g.mu.RLock()
	spec, exists := g.specs[factorID]
	g.mu.RUnlock()
	if !exists {
		return KILFE15KILFEResultUnknown, nil
	}
	if spec.Version != factorVersion {
		return KILFE15KILFEResultOutOfScope, nil
	}
	if _, supported := spec.SupportedProfiles[profileHash]; supported {
		return KILFE15KILFEResultInScope, nil
	}
	return KILFE15KILFEResultOutOfScope, nil
}

// KILFEGetSpec retrieves a copy of a registered factor specification.
// The function returns nil if the factor is not registered.
func (g *KILFE15KILFEApplicabilityGate) KILFEGetSpec(id string) *KILFE15KILFEFactorSpec {
	g.mu.RLock()
	defer g.mu.RUnlock()
	spec, exists := g.specs[id]
	if !exists {
		return nil
	}
	return &KILFE15KILFEFactorSpec{ID: spec.ID, Version: spec.Version, SchemaHash: spec.SchemaHash, SupportedProfiles: spec.SupportedProfiles}
}
