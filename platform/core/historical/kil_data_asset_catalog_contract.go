package historical

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"sort"
	"strings"
	"sync"
	"unicode"
	"unicode/utf8"
)

// AssetKind represents the type of a data asset. All constants are upper-case strings.
const (
	KILDA01AssetKindRawObservation    = "raw_market_observation"
	KILDA01AssetKindRawRevision       = "raw_market_revision"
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
	Source               string `json:"source"`
	EvidenceClass        string `json:"evidence_class"` // SYNTHETIC, EMPIRICAL_METADATA_UNVERIFIED, UNKNOWN
	ReceiptSHA           string `json:"receipt_sha,omitempty"`
}

// KILDA01Catalog holds assets indexed by name and version.
// It is safe for concurrent use.
type KILDA01Catalog struct {
	mu     sync.RWMutex
	assets map[string]map[string]KILDA01Asset
	count  int
}

// NewKILDA01Catalog creates an empty catalog.
func NewKILDA01Catalog() *KILDA01Catalog {
	return &KILDA01Catalog{assets: make(map[string]map[string]KILDA01Asset)}
}

const KILDA01MaxAssets = 4096
const KILDA01MaxAssetSize int64 = 1 << 40
const KILDA01MaxFieldBytes = 256

func KILDA01Field(s string) bool {
	return len(s) > 0 && len(s) <= KILDA01MaxFieldBytes && utf8.ValidString(s) && strings.TrimSpace(s) == s && strings.IndexFunc(s, unicode.IsControl) < 0
}
func KILDA01HashValid(s string) bool {
	if len(s) != 64 || s == strings.Repeat("0", 64) {
		return false
	}
	for _, c := range s {
		if !(c >= '0' && c <= '9' || c >= 'a' && c <= 'f') {
			return false
		}
	}
	return true
}
func KILDA01Clone(a KILDA01Asset) KILDA01Asset {
	if a.ProvenanceVisibility != nil {
		v := *a.ProvenanceVisibility
		a.ProvenanceVisibility = &v
	}
	return a
}

// MetadataStatus expresses missing evidence, not actual rights, data availability,
// or training authorization. A supplied receipt is only a caller assertion.
func (a KILDA01Asset) KILDA01MetadataStatus() string {
	if strings.EqualFold(a.Source, "UNKNOWN") || a.Source == "" || a.Rights == "" || strings.EqualFold(a.Rights, "unknown") || a.ProvenanceVisibility == nil || a.EvidenceClass == "UNKNOWN" || a.EvidenceClass == "" || a.ReceiptSHA == "" {
		return "UNKNOWN"
	}
	return "STRUCTURAL_METADATA_ONLY"
}
func KILDA01Validate(a KILDA01Asset) error {
	for _, v := range []string{a.Name, a.Version, a.Schema, a.Owner, a.RetentionCategory, a.Source, a.EvidenceClass} {
		if !KILDA01Field(v) {
			return errors.New("invalid catalog metadata field")
		}
	}
	switch a.Kind {
	case KILDA01AssetKindRawObservation, KILDA01AssetKindRawRevision, KILDA01AssetKindDerivedFeature, KILDA01AssetKindFormulaProgram, KILDA01AssetKindExperimentAttempt, KILDA01AssetKindNegativeEvidence, KILDA01AssetKindModelParameter, KILDA01AssetKindVerifiedReport, KILDA01AssetKindSourceMetadata:
	default:
		return errors.New("unknown asset kind")
	}
	if !KILDA01HashValid(a.ContentHash) || a.KILDA01Size < 0 || a.KILDA01Size > KILDA01MaxAssetSize || a.KILDA01Size == 0 && a.ContentHash != KILDA01ComputeHash(nil) {
		return errors.New("invalid hash or size")
	}
	if a.Rights != "" && !KILDA01Field(a.Rights) || a.ReceiptSHA != "" && !KILDA01HashValid(a.ReceiptSHA) {
		return errors.New("invalid rights or receipt metadata")
	}
	switch a.EvidenceClass {
	case "SYNTHETIC", "EMPIRICAL_METADATA_UNVERIFIED", "UNKNOWN":
	default:
		return errors.New("invalid evidence class")
	}
	return nil
}

// Add inserts the asset into the catalog. It rejects conflicting definitions: same name and version with differing fields.
func (c *KILDA01Catalog) Add(a KILDA01Asset) error {
	// Legacy missing source/class is explicitly UNKNOWN, not a source grant.
	if a.Source == "" || strings.EqualFold(a.Source, "UNKNOWN") {
		a.Source = "UNKNOWN"
	}
	if a.EvidenceClass == "" {
		a.EvidenceClass = "UNKNOWN"
	}
	if err := KILDA01Validate(a); err != nil {
		return err
	}
	a = KILDA01Clone(a)
	c.mu.Lock()
	defer c.mu.Unlock()

	existing, ok := c.assets[a.Name][a.Version]
	if ok {
		if !KILDA01AssetsEqual(existing, a) {
			return errors.New("conflicting asset definition for name/version")
		}
		return nil
	}
	if c.count >= KILDA01MaxAssets {
		return errors.New("catalog work budget exceeded")
	}
	if c.assets == nil {
		c.assets = make(map[string]map[string]KILDA01Asset)
	}
	if c.assets[a.Name] == nil {
		c.assets[a.Name] = make(map[string]KILDA01Asset)
	}
	c.assets[a.Name][a.Version] = a
	c.count++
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
	return KILDA01Clone(a), ok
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
			result = append(result, KILDA01Clone(vers[v]))
		}
	}
	return result
}

func KILDA01AssetsEqual(a, b KILDA01Asset) bool {
	if a.Name != b.Name || a.Version != b.Version || a.Kind != b.Kind || a.ContentHash != b.ContentHash || a.KILDA01Size != b.KILDA01Size || a.Schema != b.Schema || a.Owner != b.Owner || a.RetentionCategory != b.RetentionCategory || a.Rights != b.Rights || a.Source != b.Source || a.EvidenceClass != b.EvidenceClass || a.ReceiptSHA != b.ReceiptSHA {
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

// AddSyntheticContent verifies only bounded caller-supplied synthetic bytes;
// it never retains payload bytes or confers source permission.
func (c *KILDA01Catalog) KILDA01AddSyntheticContent(a KILDA01Asset, content []byte) error {
	if a.EvidenceClass != "SYNTHETIC" || len(content) > 1<<20 || KILDA01Size(content) != a.KILDA01Size || KILDA01ComputeHash(content) != a.ContentHash {
		return errors.New("synthetic content mismatch")
	}
	return c.Add(a)
}
