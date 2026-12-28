package historical

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"sort"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

const KILDA03MaxSources = 1024
const KILDA03MaxField = 256
const KILDA03MaxOperations = 4
const KILDA03Ingest = "ingest"
const KILDA03Train = "train"
const KILDA03Archive = "archive"
const KILDA03ExternalShare = "external_share"

type KILDA03RetentionState string

const (
	KILDA03RetentionNoArchive KILDA03RetentionState = "NO_ARCHIVE"
	KILDA03RetentionUntil     KILDA03RetentionState = "UNTIL"
)

type KILDA03DataSourceUsePolicyReceipt struct {
	RetentionState      KILDA03RetentionState `json:"retention_state"`
	RetentionUntil      time.Time             `json:"retention_until"`
	SourceType          string                `json:"source_type"`
	OriginVersion       string                `json:"origin_version"`
	PermissionScope     string                `json:"permission_scope"`
	LicenseRef          string                `json:"license_ref"`
	AllowedOperations   []string              `json:"allowed_operations"`
	Expiration          time.Time             `json:"expiration"`
	Classification      string                `json:"classification"`
	IsPII               bool                  `json:"is_pii"`
	CredentialFlag      bool                  `json:"credential_flag"`
	RetentionConstraint string                `json:"retention_constraint"`
	SourceID            string                `json:"source_id"`
	AvailableAt         time.Time             `json:"available_at"`
	DocumentSHA         string                `json:"document_sha"`
	DeniedOperations    []string              `json:"denied_operations"`
}
type KILDA03SourceKey struct{ SourceID, OriginVersion string }
type KILDA03Query struct {
	Partition, Operation string // SYNTHETIC_METADATA only; no actual permission granted
	Cutoff               time.Time
	Expected             []KILDA03SourceKey
}
type KILDA03Row struct {
	SourceKeySHA, ReceiptSHA, Status, Reason string
}
type KILDA03Report struct {
	Status, Scope, ReportSHA                 string
	ExpectedN, ObservedN, StructuralN, HoldN int
	Rows                                     []KILDA03Row
}

func KILDA03Field(s string) bool {
	return len(s) > 0 && len(s) <= KILDA03MaxField && utf8.ValidString(s) && strings.TrimSpace(s) == s && strings.IndexFunc(s, unicode.IsControl) < 0
}
func KILDA03SHA(s string) bool {
	if len(s) != 64 || strings.Trim(s, "0") == "" {
		return false
	}
	for _, c := range s {
		if !(c >= '0' && c <= '9' || c >= 'a' && c <= 'f') {
			return false
		}
	}
	return true
}
func KILDA03UTC(t time.Time) bool {
	return !t.IsZero() && t.Location() == time.UTC && t.Year() >= 1970 && t.Year() <= 9999
}
func KILDA03Operation(s string) bool {
	switch s {
	case KILDA03Ingest, KILDA03Train, KILDA03Archive, KILDA03ExternalShare:
		return true
	}
	return false
}
func KILDA03Hash(v any) string {
	b, e := json.Marshal(v)
	if e != nil {
		return ""
	}
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}
func KILDA03List(xs []string) bool {
	if len(xs) > KILDA03MaxOperations {
		return false
	}
	seen := map[string]bool{}
	for _, x := range xs {
		if !KILDA03Operation(x) || seen[x] {
			return false
		}
		seen[x] = true
	}
	return true
}
func KILDA03Has(xs []string, op string) bool {
	for _, x := range xs {
		if x == op {
			return true
		}
	}
	return false
}
func KILDA03KeyValid(k KILDA03SourceKey) bool {
	return KILDA03Field(k.SourceID) && KILDA03Field(k.OriginVersion) && !strings.EqualFold(k.SourceID, "unknown") && !strings.EqualFold(k.OriginVersion, "unknown")
}
func KILDA03Known(s string) bool { return s != "" && !strings.EqualFold(s, "unknown") }
func KILDA03Shape(r KILDA03DataSourceUsePolicyReceipt) bool {
	if !KILDA03KeyValid(KILDA03SourceKey{r.SourceID, r.OriginVersion}) || !KILDA03List(r.AllowedOperations) || !KILDA03List(r.DeniedOperations) {
		return false
	}
	for _, v := range []string{r.SourceType, r.PermissionScope, r.LicenseRef, r.Classification, r.RetentionConstraint, string(r.RetentionState)} {
		if v != "" && !KILDA03Field(v) {
			return false
		}
	}
	if r.DocumentSHA != "" && !KILDA03SHA(r.DocumentSHA) {
		return false
	}
	if !r.AvailableAt.IsZero() && !KILDA03UTC(r.AvailableAt) || !r.Expiration.IsZero() && !KILDA03UTC(r.Expiration) || !r.RetentionUntil.IsZero() && !KILDA03UTC(r.RetentionUntil) {
		return false
	}
	if !r.AvailableAt.IsZero() && !r.Expiration.IsZero() && !r.Expiration.After(r.AvailableAt) {
		return false
	}
	return true
}

// ValidatePolicyReceipt has no cutoff, request, or source census. It must not
// approximate an access decision using system time or a nonempty license ID.
func KILDA03ValidatePolicyReceipt(_ KILDA03DataSourceUsePolicyReceipt) error {
	return errors.New("HOLD: explicit frozen permission query required")
}

// ReceiptHash fingerprints exact metadata with canonical operation sets. It
// authenticates neither the document nor a real permission.
func KILDA03ReceiptHash(r KILDA03DataSourceUsePolicyReceipt) string {
	if !KILDA03Shape(r) {
		return ""
	}
	r.AllowedOperations = append([]string{}, r.AllowedOperations...)
	sort.Strings(r.AllowedOperations)
	r.DeniedOperations = append([]string{}, r.DeniedOperations...)
	sort.Strings(r.DeniedOperations)
	return KILDA03Hash(r)
}
func KILDA03Reason(r KILDA03DataSourceUsePolicyReceipt, q KILDA03Query) string {
	if r.CredentialFlag || r.IsPII {
		return "SENSITIVE_METADATA_HOLD"
	}
	switch strings.ToLower(r.PermissionScope) {
	case "allowed", "restricted":
	case "denied":
		return "EXPLICIT_DENIAL"
	default:
		return "UNKNOWN_SCOPE"
	}
	if !KILDA03Known(r.SourceType) || !KILDA03Known(r.LicenseRef) || !KILDA03Known(r.RetentionConstraint) || r.DocumentSHA == "" {
		return "MISSING_DOCUMENT_OR_RETENTION"
	}
	if r.AvailableAt.IsZero() || r.Expiration.IsZero() || r.AvailableAt.After(q.Cutoff) || !r.Expiration.After(q.Cutoff) {
		return "NOT_AVAILABLE_OR_EXPIRED"
	}
	switch r.Classification {
	case "public", "private", "restricted":
	default:
		return "UNKNOWN_CLASSIFICATION"
	}
	if KILDA03Has(r.DeniedOperations, q.Operation) {
		return "EXPLICIT_DENIAL"
	}
	if !KILDA03Has(r.AllowedOperations, q.Operation) {
		return "OPERATION_NOT_GRANTED"
	}
	// Free text cannot grant or override the separately typed retention state.
	// Require exact matching declared state; legacy arbitrary prose is HOLD.
	if string(r.RetentionState) != r.RetentionConstraint {
		return "RETENTION_UNKNOWN_OR_CONTRADICTION"
	}
	switch r.RetentionState {
	case KILDA03RetentionNoArchive:
		if !r.RetentionUntil.IsZero() {
			return "RETENTION_UNKNOWN_OR_CONTRADICTION"
		}
		if q.Operation == KILDA03Archive {
			return "RETENTION_NO_ARCHIVE"
		}
	case KILDA03RetentionUntil:
		if r.RetentionUntil.IsZero() || !r.RetentionUntil.After(r.AvailableAt) || r.RetentionUntil.After(r.Expiration) {
			return "RETENTION_UNKNOWN_OR_CONTRADICTION"
		}
		if !r.RetentionUntil.After(q.Cutoff) {
			return "RETENTION_EXPIRED"
		}
	default:
		return "RETENTION_UNKNOWN_OR_CONTRADICTION"
	}
	if q.Operation == KILDA03ExternalShare && r.Classification != "public" {
		return "NONPUBLIC_SHARE_HOLD"
	}
	return ""
}

// AuditPolicy consumes only bounded frozen synthetic metadata. Missing,
// incompatible, stale or sensitive evidence holds the complete request.
// Report rows expose hashed identities only, never document/source contents.
func KILDA03AuditPolicy(q KILDA03Query, receipts []KILDA03DataSourceUsePolicyReceipt) (KILDA03Report, error) {
	bad := KILDA03Report{Status: "INVALID", Scope: "SYNTHETIC_METADATA_ONLY"}
	fail := func() (KILDA03Report, error) { return bad, errors.New("invalid bounded policy metadata") }
	if q.Partition != "SYNTHETIC_METADATA" || !KILDA03Operation(q.Operation) || !KILDA03UTC(q.Cutoff) || len(q.Expected) == 0 || len(q.Expected) > KILDA03MaxSources || len(receipts) > KILDA03MaxSources {
		return fail()
	}
	expected := map[KILDA03SourceKey]bool{}
	for _, k := range q.Expected {
		if !KILDA03KeyValid(k) || expected[k] {
			return fail()
		}
		expected[k] = true
	}
	by := map[KILDA03SourceKey]KILDA03DataSourceUsePolicyReceipt{}
	for _, r := range receipts {
		k := KILDA03SourceKey{r.SourceID, r.OriginVersion}
		if !expected[k] || !KILDA03Shape(r) {
			return fail()
		}
		if _, dup := by[k]; dup {
			return fail()
		}
		by[k] = r
	}
	out := KILDA03Report{Status: "STRUCTURAL_METADATA_ONLY", Scope: bad.Scope, ExpectedN: len(expected), ObservedN: len(by)}
	keys := append([]KILDA03SourceKey(nil), q.Expected...)
	sort.Slice(keys, func(i, j int) bool {
		if keys[i].SourceID != keys[j].SourceID {
			return keys[i].SourceID < keys[j].SourceID
		}
		return keys[i].OriginVersion < keys[j].OriginVersion
	})
	for _, k := range keys {
		r, ok := by[k]
		row := KILDA03Row{SourceKeySHA: KILDA03Hash(k), Status: "HOLD"}
		if !ok {
			row.Reason = "MISSING_RECEIPT"
		} else {
			row.ReceiptSHA = KILDA03ReceiptHash(r)
			row.Reason = KILDA03Reason(r, q)
			if row.Reason == "" {
				row.Status = "STRUCTURAL_METADATA_ONLY"
			}
		}
		if row.Status == "HOLD" {
			out.HoldN++
			out.Status = "HOLD"
		} else {
			out.StructuralN++
		}
		out.Rows = append(out.Rows, row)
	}
	q.Expected = keys
	out.ReportSHA = KILDA03Hash(struct {
		Query  KILDA03Query
		Report KILDA03Report
	}{q, out})
	return out, nil
}
