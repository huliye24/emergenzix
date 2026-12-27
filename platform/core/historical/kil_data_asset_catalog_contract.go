package historical

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"sort"
	"sync"
)

// AssetKind represents the type of a data asset. All constants are upper-case strings.
const (
	KILDA01AssetKindRawObservation    = "raw_market_observation"
	KILDA01AssetKindDerivedFeature    = "derived_feature"
	KILDA01AssetKindFormulaProgram    = "formula_program"
	KILDA01AssetKindExperimentAttempt = "experiment_attempt"
	KILDA01AssetKindNegativeEvidence  = "negative_evidence"
	KILDA01AssetKindModelParameter    = "model_parameter"
	KILDA01AssetKindVerifiedReport    = "verified_report"
	KILDA01AssetKindSourceMetadata    = "source_metadata"
)

// KILDA01Asset represents a research data asset.
// The struct is immutable once entered into a KILDA01Catalog.
// All string fields are required except ProvenanceVisibility.
// KILDA01Size is the length in bytes of the original content.
// Rights may be empty to denote unknown.
type KILDA01Asset struct {
	Name                 string `json:"name"`
	Version              string `json:"version"`
	Kind                 string `json:"kind"`
	ContentHash          string `json:"content_hash"`
	KILDA01Size          int64  `json:"size"`
	Schema               string `json:"schema"`
	Owner                string `json:"owner"`
	RetentionCategory    string `json:"retention_category"`
	ProvenanceVisibility *bool  `json:"provenance_visibility,omitempty"`
	Rights               string `json:"rights"`
}

// KILDA01Catalog holds assets indexed by name and version.
// It is safe for concurrent use.
type KILDA01Catalog struct {
	mu     sync.RWMutex
	assets map[string]map[string]KILDA01Asset
}

// NewKILDA01Catalog creates an empty catalog.
func NewKILDA01Catalog() *KILDA01Catalog {
	return &KILDA01Catalog{assets: make(map[string]map[string]KILDA01Asset)}
}

// Add inserts the asset into the catalog. It rejects conflicting definitions: same name and version with differing fields.
func (c *KILDA01Catalog) Add(a KILDA01Asset) error {
	if a.Name == "" || a.Version == "" || a.Kind == "" {
		return errors.New("missing required asset fields")
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.assets[a.Name] == nil {
		c.assets[a.Name] = make(map[string]KILDA01Asset)
	}
	existing, ok := c.assets[a.Name][a.Version]
	if ok {
		if !kilda01AssetsEqual(existing, a) {
			return errors.New("conflicting asset definition for name/version")
		}
		return nil
	}
	c.assets[a.Name][a.Version] = a
	return nil
}

// Get retrieves an asset by name and version. The boolean indicates presence.
func (c *KILDA01Catalog) Get(name, version string) (KILDA01Asset, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	vers, ok := c.assets[name]
	if !ok {
		return KILDA01Asset{}, false
	}
	a, ok := vers[version]
	return a, ok
}

// All returns all assets sorted deterministically by name and then version.
func (c *KILDA01Catalog) All() []KILDA01Asset {
	c.mu.RLock()
	defer c.mu.RUnlock()
	names := make([]string, 0, len(c.assets))
	for n := range c.assets {
		names = append(names, n)
	}
	sort.Strings(names)
	result := []KILDA01Asset{}
	for _, n := range names {
		vers := c.assets[n]
		vs := make([]string, 0, len(vers))
		for v := range vers {
			vs = append(vs, v)
		}
		sort.Strings(vs)
		for _, v := range vs {
			result = append(result, vers[v])
		}
	}
	return result
}

func kilda01AssetsEqual(a, b KILDA01Asset) bool {
	if a.Name != b.Name || a.Version != b.Version || a.Kind != b.Kind || a.ContentHash != b.ContentHash || a.KILDA01Size != b.KILDA01Size || a.Schema != b.Schema || a.Owner != b.Owner || a.RetentionCategory != b.RetentionCategory || a.Rights != b.Rights {
		return false
	}
	if a.ProvenanceVisibility == nil && b.ProvenanceVisibility == nil {
		return true
	}
	if a.ProvenanceVisibility == nil || b.ProvenanceVisibility == nil {
		return false
	}
	return *a.ProvenanceVisibility == *b.ProvenanceVisibility
}

// KILDA01ComputeHash returns the hex-encoded SHA256 of the supplied content.
func KILDA01ComputeHash(content []byte) string {
	h := sha256.Sum256(content)
	return hex.EncodeToString(h[:])
}

// KILDA01Size returns the length in bytes of the content slice.
func KILDA01Size(content []byte) int64 {
	return int64(len(content))
}
