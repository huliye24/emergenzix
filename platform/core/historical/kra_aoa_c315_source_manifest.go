package historical

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

const (
	KRAAOAC315Unknown          = "UNKNOWN"
	KRAAOAC315Hold             = "HOLD"
	KRAAOAC315Deny             = "DENY"
	KRAAOAC315ReviewOnly       = "EVIDENCE_REPORTED_MANUAL_REVIEW_ONLY"
	KRAAOAC315VerifiedClaim    = "INDEPENDENTLY_VERIFIED"
	KRAAOAC315Unavailable      = "UNAVAILABLE"
	KRAAOAC315Rejected         = "REJECTED"
	KRAAOAC315ObservationClaim = "ALLOW_NONCOMMERCIAL_OBSERVATION"
	KRAAOAC315MaxRows          = 10000
	KRAAOAC315MaxFieldBytes    = 512
	KRAAOAC315MaxManifestBytes = 8 * 1024 * 1024
)

// KRAAOAC315Evidence is caller-supplied metadata about an independent review,
// not proof that the review or referenced content exists. Bind the evidence to
// the exact source, logical file, version and content digest. No lookup occurs.
type KRAAOAC315Evidence struct {
	Status, Reference, SHA256, ReviewedAt   string
	Source, FileID, DataVersion, FileSHA256 string
}

// KRAAOAC315License is an explicit assertion about noncommercial observation
// only. EffectiveFrom/EffectiveUntil are a half-open RFC3339 interval.
// No caller field can authorize training/fine-tuning, imitation, automated
// trading, redistribution, storage of raw AOA files, or commercial derivatives.
type KRAAOAC315License struct {
	ID, Version, Observation, EffectiveFrom, EffectiveUntil string
	Evidence                                                KRAAOAC315Evidence
	// Explicit rights scope in the reviewed assertion, bound separately from
	// a generic file provenance review.
	EvidenceLicenseID, EvidenceLicenseVersion, EvidenceObservation string
	EvidenceEffectiveFrom, EvidenceEffectiveUntil                  string
}

// KRAAOAC315SourceMetadata describes one observation of a file manifest. Time
// coverage uses RFC3339 start/end (half-open), size uses bytes and may be zero
// when explicitly supplied. A nonzero size with SizeKnown=false is invalid.
// Empty/UNKNOWN means missing; missing information
// must never be inferred from file length, claimed record count or public URL.
// UsageRights and VerificationStatus are retained as untrusted legacy claims
// and NEVER interpreted as authorization or independent evidence.
type KRAAOAC315SourceMetadata struct {
	Source, FileID, DataVersion                                  string
	PublishTime, CollectTime, SHA256                             string
	Size                                                         int64
	SizeKnown                                                    bool
	TimeCoverage, SchemaVersion, UsageRights, VerificationStatus string
	ProvenanceEvidence                                           KRAAOAC315Evidence
	License                                                      KRAAOAC315License
	invalidLegacyInput                                           bool
}

// NewKRAAOAC315SourceMetadata accepts the legacy unstructured map. A caller
// must explicitly supply typed evidence in a SourceMetadata and use
// AuditManifest with an explicit cutoff for even manual observation review.
func NewKRAAOAC315SourceMetadata(input map[string]string) *KRAAOAC315SourceMetadata {
	sm := &KRAAOAC315SourceMetadata{}
	if len(input) > 64 {
		sm.invalidLegacyInput = true
		return sm
	}
	value := func(key string) string {
		raw := input[key]
		if len(raw) > KRAAOAC315MaxFieldBytes || !utf8.ValidString(raw) {
			sm.invalidLegacyInput = true
			return KRAAOAC315Unknown
		}
		if strings.IndexFunc(raw, unicode.IsControl) >= 0 {
			sm.invalidLegacyInput = true
			return KRAAOAC315Unknown
		}
		if strings.TrimSpace(raw) == "" {
			return KRAAOAC315Unknown
		}
		return strings.TrimSpace(raw)
	}
	sm.Source, sm.FileID, sm.DataVersion = value("source"), value("file_id"), value("data_version")
	sm.PublishTime, sm.CollectTime, sm.SHA256 = value("publish"), value("collect"), value("sha256")
	sm.TimeCoverage, sm.SchemaVersion = value("time_coverage"), value("schema_version")
	sm.UsageRights, sm.VerificationStatus = value("usage_rights"), value("verif_status")
	if raw := value("size"); raw != KRAAOAC315Unknown {
		size, err := strconv.ParseInt(raw, 10, 64)
		if err != nil || size < 0 {
			sm.invalidLegacyInput = true
		} else {
			sm.Size, sm.SizeKnown = size, true
		}
	}
	return sm
}

func kraaoac315Missing(s string) bool { return s == "" || s == KRAAOAC315Unknown }

func kraaoac315FieldOK(s string) bool {
	return len(s) <= KRAAOAC315MaxFieldBytes && utf8.ValidString(s) &&
		strings.TrimSpace(s) == s && strings.IndexFunc(s, unicode.IsControl) < 0
}
func kraaoac315HashOK(s string) bool {
	if kraaoac315Missing(s) {
		return true
	}
	if len(s) != 64 || s == strings.Repeat("0", 64) {
		return false
	}
	_, err := hex.DecodeString(s)
	return err == nil
}

// Explicit nanosecond precision, no parser-normalized malformed time or
// out-of-range zone offset. Equivalent supported offsets still normalize.
var kraaoac315TimestampRE = regexp.MustCompile(`^[0-9]{4}-[0-9]{2}-[0-9]{2}T([01][0-9]|2[0-3]):[0-5][0-9]:[0-5][0-9](\.[0-9]{1,9})?(Z|[+-]([01][0-9]|2[0-3]):[0-5][0-9])$`)

func kraaoac315ParseTime(s string) (time.Time, error) {
	if kraaoac315Missing(s) {
		return time.Time{}, nil
	}
	if !kraaoac315TimestampRE.MatchString(s) {
		return time.Time{}, fmt.Errorf("invalid strict RFC3339 nanosecond timestamp")
	}
	t, e := time.Parse(time.RFC3339Nano, s)
	if e != nil || t.IsZero() || t.UTC().Year() < 1 || t.UTC().Year() > 9999 {
		return time.Time{}, fmt.Errorf("invalid nonzero RFC3339 time")
	}
	return t.UTC(), nil
}
func kraaoac315Coverage(s string) (time.Time, time.Time, error) {
	if kraaoac315Missing(s) {
		return time.Time{}, time.Time{}, nil
	}
	parts := strings.Split(s, "/")
	if len(parts) != 2 {
		return time.Time{}, time.Time{}, fmt.Errorf("coverage must be start/end RFC3339")
	}
	start, e1 := kraaoac315ParseTime(parts[0])
	end, e2 := kraaoac315ParseTime(parts[1])
	if e1 != nil || e2 != nil || start.IsZero() || !end.After(start) {
		return time.Time{}, time.Time{}, fmt.Errorf("invalid coverage interval")
	}
	return start, end, nil
}
func kraaoac315EvidenceFields(e *KRAAOAC315Evidence) []*string {
	return []*string{&e.Status, &e.Reference, &e.SHA256, &e.ReviewedAt, &e.Source, &e.FileID, &e.DataVersion, &e.FileSHA256}
}
func kraaoac315MetadataFields(sm *KRAAOAC315SourceMetadata) []*string {
	fields := []*string{&sm.Source, &sm.FileID, &sm.DataVersion, &sm.PublishTime, &sm.CollectTime, &sm.SHA256,
		&sm.TimeCoverage, &sm.SchemaVersion, &sm.UsageRights, &sm.VerificationStatus,
		&sm.License.ID, &sm.License.Version, &sm.License.Observation, &sm.License.EffectiveFrom, &sm.License.EffectiveUntil,
		&sm.License.EvidenceLicenseID, &sm.License.EvidenceLicenseVersion, &sm.License.EvidenceObservation,
		&sm.License.EvidenceEffectiveFrom, &sm.License.EvidenceEffectiveUntil}
	fields = append(fields, kraaoac315EvidenceFields(&sm.ProvenanceEvidence)...)
	return append(fields, kraaoac315EvidenceFields(&sm.License.Evidence)...)
}
func kraaoac315BothKnownDifferent(a, b string) bool {
	return !kraaoac315Missing(a) && !kraaoac315Missing(b) && a != b
}

func kraaoac315ValidateEvidence(sm KRAAOAC315SourceMetadata, e KRAAOAC315Evidence, collect time.Time) error {
	switch e.Status {
	case "", KRAAOAC315Unknown, KRAAOAC315VerifiedClaim, KRAAOAC315Unavailable, KRAAOAC315Rejected:
	default:
		return fmt.Errorf("invalid typed evidence status")
	}
	if !kraaoac315HashOK(e.SHA256) || !kraaoac315HashOK(e.FileSHA256) {
		return fmt.Errorf("invalid evidence hash")
	}
	at, err := kraaoac315ParseTime(e.ReviewedAt)
	if err != nil || (!at.IsZero() && !collect.IsZero() && at.Before(collect)) {
		return fmt.Errorf("evidence review precedes collection or has invalid time")
	}
	if kraaoac315BothKnownDifferent(e.Source, sm.Source) || kraaoac315BothKnownDifferent(e.FileID, sm.FileID) ||
		kraaoac315BothKnownDifferent(e.DataVersion, sm.DataVersion) ||
		(!kraaoac315Missing(e.FileSHA256) && !kraaoac315Missing(sm.SHA256) && !strings.EqualFold(e.FileSHA256, sm.SHA256)) {
		return fmt.Errorf("evidence binding conflicts with manifest")
	}
	return nil
}

// Validate checks syntax, units, chronological consistency and explicit
// metadata contradictions. A nil error does NOT mean completeness,
// authenticity, verified license or authorization. Missing fields remain UNKNOWN.
func (sm *KRAAOAC315SourceMetadata) Validate() error {
	if sm == nil || sm.invalidLegacyInput || sm.Size < 0 || (!sm.SizeKnown && sm.Size != 0) {
		return fmt.Errorf("invalid source metadata or byte length")
	}
	for _, field := range kraaoac315MetadataFields(sm) {
		if !kraaoac315FieldOK(*field) {
			return fmt.Errorf("invalid or oversized metadata field")
		}
	}
	if !kraaoac315HashOK(sm.SHA256) {
		return fmt.Errorf("invalid file SHA-256")
	}
	pub, e1 := kraaoac315ParseTime(sm.PublishTime)
	collect, e2 := kraaoac315ParseTime(sm.CollectTime)
	_, end, e3 := kraaoac315Coverage(sm.TimeCoverage)
	if e1 != nil || e2 != nil || e3 != nil ||
		(!pub.IsZero() && !collect.IsZero() && collect.Before(pub)) ||
		(!end.IsZero() && ((!pub.IsZero() && end.After(pub)) || (!collect.IsZero() && end.After(collect)))) {
		return fmt.Errorf("invalid publication, collection or coverage chronology")
	}
	from, e1 := kraaoac315ParseTime(sm.License.EffectiveFrom)
	until, e2 := kraaoac315ParseTime(sm.License.EffectiveUntil)
	evFrom, e3 := kraaoac315ParseTime(sm.License.EvidenceEffectiveFrom)
	evUntil, e4 := kraaoac315ParseTime(sm.License.EvidenceEffectiveUntil)
	if e1 != nil || e2 != nil || e3 != nil || e4 != nil ||
		(!from.IsZero() && !until.IsZero() && !until.After(from)) ||
		(!evFrom.IsZero() && !evUntil.IsZero() && !evUntil.After(evFrom)) {
		return fmt.Errorf("invalid license interval")
	}
	switch sm.License.Observation {
	case "", KRAAOAC315Unknown, KRAAOAC315ObservationClaim, KRAAOAC315Deny:
	default:
		return fmt.Errorf("invalid typed observation-right claim")
	}
	switch sm.License.EvidenceObservation {
	case "", KRAAOAC315Unknown, KRAAOAC315ObservationClaim, KRAAOAC315Deny:
	default:
		return fmt.Errorf("invalid typed reviewed observation-right claim")
	}
	if kraaoac315BothKnownDifferent(sm.License.ID, sm.License.EvidenceLicenseID) ||
		kraaoac315BothKnownDifferent(sm.License.Version, sm.License.EvidenceLicenseVersion) ||
		kraaoac315BothKnownDifferent(sm.License.Observation, sm.License.EvidenceObservation) ||
		(!from.IsZero() && !evFrom.IsZero() && !from.Equal(evFrom)) ||
		(!until.IsZero() && !evUntil.IsZero() && !until.Equal(evUntil)) {
		return fmt.Errorf("license evidence scope/version conflicts with claim")
	}
	if err := kraaoac315ValidateEvidence(*sm, sm.ProvenanceEvidence, collect); err != nil {
		return err
	}
	return kraaoac315ValidateEvidence(*sm, sm.License.Evidence, collect)
}

// KRAAOAC315UseReview deliberately has no ALLOW decision. Even fully bound,
// independently reviewed claims merely support a separate manual admission
// decision. The actual AOA restrictions always dominate all caller claims.
type KRAAOAC315UseReview struct {
	Provenance, Observation, Training, AutomatedTrading, CommercialDerivative string
	DecisionImitation, RawStorage, Redistribution, ActualDataAdmission        string
	Reasons                                                                   []string
}

func kraaoac315DeniedDefaults() KRAAOAC315UseReview {
	return KRAAOAC315UseReview{
		Provenance: KRAAOAC315Unknown, Observation: KRAAOAC315Hold,
		Training: KRAAOAC315Deny, AutomatedTrading: KRAAOAC315Deny, CommercialDerivative: KRAAOAC315Deny,
		DecisionImitation: KRAAOAC315Deny, RawStorage: KRAAOAC315Deny, Redistribution: KRAAOAC315Deny,
		ActualDataAdmission: KRAAOAC315Hold,
	}
}
func kraaoac315EvidenceReady(sm KRAAOAC315SourceMetadata, e KRAAOAC315Evidence, cutoff time.Time) bool {
	for _, x := range []string{sm.Source, sm.FileID, sm.DataVersion, sm.SHA256, sm.CollectTime,
		e.Reference, e.SHA256, e.ReviewedAt, e.Source, e.FileID, e.DataVersion, e.FileSHA256} {
		if kraaoac315Missing(x) {
			return false
		}
	}
	at, _ := kraaoac315ParseTime(e.ReviewedAt)
	return e.Status == KRAAOAC315VerifiedClaim && !at.After(cutoff) &&
		e.Source == sm.Source && e.FileID == sm.FileID &&
		e.DataVersion == sm.DataVersion && strings.EqualFold(e.FileSHA256, sm.SHA256)
}

// Review receipt and source collection availability are evaluated separately.
// A future rights receipt cannot create an as-of denial or positive candidate.
func kraaoac315RightsDenied(sm KRAAOAC315SourceMetadata, cutoff time.Time) bool {
	collect, _ := kraaoac315ParseTime(sm.CollectTime)
	at, _ := kraaoac315ParseTime(sm.License.Evidence.ReviewedAt)
	if collect.IsZero() || collect.After(cutoff) || at.After(cutoff) {
		return false
	}
	return sm.License.Observation == KRAAOAC315Deny || (sm.License.Evidence.Status == KRAAOAC315Rejected && !at.IsZero())
}
func kraaoac315RightsReady(sm KRAAOAC315SourceMetadata, cutoff time.Time) (bool, bool) {
	collect, _ := kraaoac315ParseTime(sm.CollectTime)
	from, _ := kraaoac315ParseTime(sm.License.EffectiveFrom)
	until, _ := kraaoac315ParseTime(sm.License.EffectiveUntil)
	licenseCurrent := !from.IsZero() && !until.IsZero() && !collect.IsZero() &&
		!collect.Before(from) && collect.Before(until) && !cutoff.Before(from) && cutoff.Before(until)
	licenseReady := sm.License.Observation == KRAAOAC315ObservationClaim &&
		!kraaoac315Missing(sm.License.ID) && !kraaoac315Missing(sm.License.Version) &&
		licenseCurrent && sm.License.ID == sm.License.EvidenceLicenseID &&
		sm.License.Version == sm.License.EvidenceLicenseVersion && sm.License.Observation == sm.License.EvidenceObservation &&
		sm.License.EffectiveFrom == sm.License.EvidenceEffectiveFrom &&
		sm.License.EffectiveUntil == sm.License.EvidenceEffectiveUntil &&
		kraaoac315EvidenceReady(sm, sm.License.Evidence, cutoff)
	return licenseCurrent, licenseReady
}
func kraaoac315Review(sm KRAAOAC315SourceMetadata, cutoff time.Time) KRAAOAC315UseReview {
	r := kraaoac315DeniedDefaults()
	missing := false
	for _, x := range []string{sm.Source, sm.FileID, sm.DataVersion, sm.SHA256, sm.PublishTime, sm.CollectTime, sm.TimeCoverage, sm.SchemaVersion} {
		if kraaoac315Missing(x) {
			missing = true
		}
	}
	collect, _ := kraaoac315ParseTime(sm.CollectTime)
	complete := !missing && sm.SizeKnown && !collect.After(cutoff)
	provenanceReady := complete && kraaoac315EvidenceReady(sm, sm.ProvenanceEvidence, cutoff)
	if missing || !sm.SizeKnown {
		r.Reasons = append(r.Reasons, "MISSING_MANIFEST_FIELDS")
	}
	if collect.After(cutoff) {
		r.Reasons = append(r.Reasons, "COLLECTED_AFTER_CUTOFF")
	}
	if sm.ProvenanceEvidence.Status == KRAAOAC315Unavailable {
		r.Reasons = append(r.Reasons, "SOURCE_UNAVAILABLE")
	}
	if sm.ProvenanceEvidence.Status == KRAAOAC315Rejected {
		r.Reasons = append(r.Reasons, "PROVENANCE_REJECTED")
	}
	if provenanceReady {
		r.Provenance = KRAAOAC315ReviewOnly
	} else {
		r.Reasons = append(r.Reasons, "PROVENANCE_NOT_REVIEWED_OR_INCOMPLETE")
	}
	if kraaoac315RightsDenied(sm, cutoff) {
		r.Observation = KRAAOAC315Deny
		r.Reasons = append(r.Reasons, "OBSERVATION_DENIED_OR_RIGHTS_REJECTED")
		return r
	}
	licenseCurrent, licenseReady := kraaoac315RightsReady(sm, cutoff)
	if !licenseCurrent {
		r.Reasons = append(r.Reasons, "LICENSE_INTERVAL_UNKNOWN_OR_INACTIVE")
	}
	if !licenseReady {
		r.Reasons = append(r.Reasons, "OBSERVATION_RIGHT_NOT_REVIEWED_OR_INCOMPLETE")
	}
	if provenanceReady && licenseReady {
		r.Observation = KRAAOAC315ReviewOnly
		r.Reasons = append(r.Reasons, "ACTUAL_ADMISSION_REQUIRES_SEPARATE_MANUAL_VERIFICATION")
	}
	return r
}

// KRAAOAC315ManifestReport preserves normalized historical metadata rows and
// their individually evaluated rights; duplicates are counted explicitly, not
// used to combine fragments into a seemingly complete claim.
type KRAAOAC315ManifestRow struct {
	Metadata KRAAOAC315SourceMetadata
	Review   KRAAOAC315UseReview
}

// CurrentVersion is a conservative as-of-cutoff metadata summary, NOT an
// authorization. Historical row counts are not current usable candidates.
// Unresolved negative or incomplete evidence dominates positive assertions.
type KRAAOAC315CurrentVersion struct {
	Source, FileID, DataVersion string
	Status                      string // manual-review evidence only, HOLD or DENY
	AvailableRows               int
	UncertainRows               int
	PartialRows                 int // one or more future receipts, independently available negative evidence retained
}
type KRAAOAC315ManifestReport struct {
	CurrentVersions                                                                 []KRAAOAC315CurrentVersion
	CurrentReviewOnly, CurrentHold, CurrentDenied, CurrentUnboundRows, FutureRows   int
	Cutoff                                                                          time.Time
	Expected, UniqueRows, ExactDuplicates, RepeatedContentRows                      int
	ProvenanceReviewOnly, ObservationReviewOnly, ObservationHold, ObservationDenied int
	Rows                                                                            []KRAAOAC315ManifestRow
	ActualDataAdmission                                                             string
}

func kraaoac315Normalize(sm KRAAOAC315SourceMetadata) KRAAOAC315SourceMetadata {
	for _, p := range kraaoac315MetadataFields(&sm) {
		if *p == "" {
			*p = KRAAOAC315Unknown
		}
	}
	hashes := []*string{&sm.SHA256, &sm.ProvenanceEvidence.SHA256, &sm.ProvenanceEvidence.FileSHA256, &sm.License.Evidence.SHA256, &sm.License.Evidence.FileSHA256}
	for _, p := range hashes {
		if !kraaoac315Missing(*p) {
			*p = strings.ToLower(*p)
		}
	}
	times := []*string{&sm.PublishTime, &sm.CollectTime, &sm.License.EffectiveFrom, &sm.License.EffectiveUntil, &sm.License.EvidenceEffectiveFrom, &sm.License.EvidenceEffectiveUntil, &sm.ProvenanceEvidence.ReviewedAt, &sm.License.Evidence.ReviewedAt}
	for _, p := range times {
		if !kraaoac315Missing(*p) {
			t, _ := kraaoac315ParseTime(*p)
			*p = t.Format(time.RFC3339Nano)
		}
	}
	if !kraaoac315Missing(sm.TimeCoverage) {
		a, b, _ := kraaoac315Coverage(sm.TimeCoverage)
		sm.TimeCoverage = a.Format(time.RFC3339Nano) + "/" + b.Format(time.RFC3339Nano)
	}
	return sm
}

// A review receipt identity is exact after normalization. Scope-independent
// status consistency prevents one receipt from being both accepted as claimed
// evidence and rejected in another row or review role. A later review time is
// a different historical receipt and remains visible separately.
type kraaoac315EvidenceKey struct {
	Reference, SHA256, ReviewedAt, Source, FileID, DataVersion, FileSHA256 string
}

func kraaoac315EvidenceIdentity(e KRAAOAC315Evidence) (kraaoac315EvidenceKey, bool) {
	k := kraaoac315EvidenceKey{e.Reference, e.SHA256, e.ReviewedAt, e.Source, e.FileID, e.DataVersion, e.FileSHA256}
	for _, v := range []string{k.Reference, k.SHA256, k.ReviewedAt, k.Source, k.FileID, k.DataVersion, k.FileSHA256} {
		if kraaoac315Missing(v) {
			return kraaoac315EvidenceKey{}, false
		}
	}
	return k, true
}

type kraaoac315VersionKey struct{ Source, FileID, DataVersion string }
type kraaoac315HashKey struct{ Source, FileID, SHA256 string }
type kraaoac315LicenseKey struct {
	File        kraaoac315VersionKey
	ID, Version string
}
type kraaoac315VersionFacts struct {
	Hash, Schema, Published, Coverage string
	SizeKnown                         bool
	Size                              int64
}

// Review receipt hashes identify reviews, not immutable license terms.
type kraaoac315LicenseFacts struct{ Observation, From, Until string }

func kraaoac315MergeFact(old *string, next string) bool {
	if kraaoac315BothKnownDifferent(*old, next) {
		return false
	}
	if kraaoac315Missing(*old) {
		*old = next
	}
	return true
}

// KRAAOAC315AuditManifest performs in-memory validation and collision-free
// consistency indexing. Same logical file+version cannot have conflicting
// content/hash/schema/coverage/size. A changed version may have new content;
// identical content under conflicting versions of the same logical file is
// rejected without an explicit alias policy. Separate sources retain separate
// rights even when the content hash is equal. Contradictory statuses for the
// same full normalized review-receipt identity reject the entire report;
// no verified row is counted before conflicts are ruled out. No bytes of
// the files are read.
func KRAAOAC315AuditManifest(records []KRAAOAC315SourceMetadata, cutoff time.Time) (KRAAOAC315ManifestReport, error) {
	zero := KRAAOAC315ManifestReport{ActualDataAdmission: KRAAOAC315Hold}
	if cutoff.IsZero() || cutoff.UTC().Year() < 1 || cutoff.UTC().Year() > 9999 || len(records) > KRAAOAC315MaxRows {
		return zero, fmt.Errorf("invalid manifest cutoff or row budget")
	}
	r := KRAAOAC315ManifestReport{Cutoff: cutoff.UTC(), Expected: len(records), ActualDataAdmission: KRAAOAC315Hold}
	type row struct {
		key string
		sm  KRAAOAC315SourceMetadata
	}
	rows := make([]row, 0, len(records))
	versions := make(map[kraaoac315VersionKey]kraaoac315VersionFacts)
	versionForHash := make(map[kraaoac315HashKey]string)
	sizeForHash := make(map[string]int64)
	licenses := make(map[kraaoac315LicenseKey]kraaoac315LicenseFacts)
	evidenceStatus := make(map[kraaoac315EvidenceKey]string)
	totalBytes := 0
	for i, raw := range records {
		if err := raw.Validate(); err != nil {
			return zero, fmt.Errorf("manifest row %d: %w", i, err)
		}
		sm := kraaoac315Normalize(raw)
		for _, field := range kraaoac315MetadataFields(&sm) {
			totalBytes += len(*field)
		}
		if totalBytes > KRAAOAC315MaxManifestBytes {
			return zero, fmt.Errorf("manifest text byte budget exceeded")
		}
		for _, ev := range []KRAAOAC315Evidence{sm.ProvenanceEvidence, sm.License.Evidence} {
			if key, complete := kraaoac315EvidenceIdentity(ev); complete {
				if previous, exists := evidenceStatus[key]; exists && previous != ev.Status {
					return zero, fmt.Errorf("conflicting review receipt status at row %d", i)
				}
				evidenceStatus[key] = ev.Status
			}
		}
		vkey := kraaoac315VersionKey{sm.Source, sm.FileID, sm.DataVersion}
		if !kraaoac315Missing(sm.Source) && !kraaoac315Missing(sm.FileID) && !kraaoac315Missing(sm.DataVersion) {
			v := versions[vkey]
			if !kraaoac315MergeFact(&v.Hash, sm.SHA256) || !kraaoac315MergeFact(&v.Schema, sm.SchemaVersion) ||
				!kraaoac315MergeFact(&v.Published, sm.PublishTime) || !kraaoac315MergeFact(&v.Coverage, sm.TimeCoverage) ||
				(v.SizeKnown && sm.SizeKnown && v.Size != sm.Size) {
				return zero, fmt.Errorf("conflicting file version metadata at row %d", i)
			}
			if sm.SizeKnown {
				v.SizeKnown, v.Size = true, sm.Size
			}
			versions[vkey] = v
			if !kraaoac315Missing(sm.SHA256) {
				hkey := kraaoac315HashKey{sm.Source, sm.FileID, sm.SHA256}
				if old, ok := versionForHash[hkey]; ok && old != sm.DataVersion {
					return zero, fmt.Errorf("content/version conflict at row %d", i)
				}
				versionForHash[hkey] = sm.DataVersion
			}
			if !kraaoac315Missing(sm.License.ID) && !kraaoac315Missing(sm.License.Version) {
				lkey := kraaoac315LicenseKey{vkey, sm.License.ID, sm.License.Version}
				l := licenses[lkey]
				if !kraaoac315MergeFact(&l.Observation, sm.License.Observation) || !kraaoac315MergeFact(&l.From, sm.License.EffectiveFrom) ||
					!kraaoac315MergeFact(&l.Until, sm.License.EffectiveUntil) {
					return zero, fmt.Errorf("conflicting license version metadata at row %d", i)
				}
				licenses[lkey] = l
			}
		}
		if !kraaoac315Missing(sm.SHA256) && sm.SizeKnown {
			if old, ok := sizeForHash[sm.SHA256]; ok && old != sm.Size {
				return zero, fmt.Errorf("same content claims different sizes at row %d", i)
			}
			sizeForHash[sm.SHA256] = sm.Size
		}
		// Canonical typed JSON keys give deterministic output and collision-free
		// exact duplicate matching without interpolating external values.
		encoded, err := json.Marshal(sm)
		if err != nil {
			return zero, fmt.Errorf("cannot encode metadata")
		}
		rows = append(rows, row{string(encoded), sm})
	}
	sort.Slice(rows, func(i, j int) bool { return rows[i].key < rows[j].key })
	seenContent := make(map[string]bool)
	current := map[kraaoac315VersionKey]KRAAOAC315CurrentVersion{}
	for i, e := range rows {
		if i > 0 && e.key == rows[i-1].key {
			r.ExactDuplicates++
			continue
		}
		if !kraaoac315Missing(e.sm.SHA256) {
			if seenContent[e.sm.SHA256] {
				r.RepeatedContentRows++
			}
			seenContent[e.sm.SHA256] = true
		}
		review := kraaoac315Review(e.sm, r.Cutoff)
		r.Rows = append(r.Rows, KRAAOAC315ManifestRow{e.sm, review})
		r.UniqueRows++
		// Keep historical row-level reports untouched. Current summary is a
		// conservative per-version view of only evidence available by cutoff;
		// no asserted rejection or incomplete proof can be overwritten by an old
		// or later positive assertion. A human must resolve conflicting history.
		collect, _ := kraaoac315ParseTime(e.sm.CollectTime)
		provenanceAt, _ := kraaoac315ParseTime(e.sm.ProvenanceEvidence.ReviewedAt)
		licenseAt, _ := kraaoac315ParseTime(e.sm.License.Evidence.ReviewedAt)
		futureCollect, futureProv, futureRights := collect.After(r.Cutoff), provenanceAt.After(r.Cutoff), licenseAt.After(r.Cutoff)
		if futureCollect || futureProv || futureRights {
			r.FutureRows++
		}
		if !futureCollect {
			if kraaoac315Missing(e.sm.Source) || kraaoac315Missing(e.sm.FileID) || kraaoac315Missing(e.sm.DataVersion) {
				r.CurrentUnboundRows++
			} else {
				key := kraaoac315VersionKey{e.sm.Source, e.sm.FileID, e.sm.DataVersion}
				v, exists := current[key]
				if !exists {
					v = KRAAOAC315CurrentVersion{Source: key.Source, FileID: key.FileID, DataVersion: key.DataVersion, Status: KRAAOAC315ReviewOnly}
				}
				status := "" // no available conclusion from future-only partial evidence
				if collect.IsZero() {
					v.UncertainRows++
					status = KRAAOAC315Hold
				} else if futureProv || futureRights {
					v.PartialRows++
					// A current negative for either role remains visible even when the
					// unrelated role is future. Positive partial receipts cannot combine
					// across rows into a complete reviewed candidate.
					if kraaoac315RightsDenied(e.sm, r.Cutoff) {
						status = KRAAOAC315Deny
					} else if !futureProv && review.Provenance != KRAAOAC315ReviewOnly {
						status = KRAAOAC315Hold
					} else if !futureRights {
						_, ready := kraaoac315RightsReady(e.sm, r.Cutoff)
						if !ready {
							status = KRAAOAC315Hold
						}
					}
				} else {
					v.AvailableRows++
					status = review.Observation
				}
				if status == KRAAOAC315Deny || v.Status == KRAAOAC315Deny {
					v.Status = KRAAOAC315Deny
				} else if status == KRAAOAC315Hold || v.Status == KRAAOAC315Hold {
					v.Status = KRAAOAC315Hold
				}
				current[key] = v
			}
		}
		if review.Provenance == KRAAOAC315ReviewOnly {
			r.ProvenanceReviewOnly++
		}
		switch review.Observation {
		case KRAAOAC315ReviewOnly:
			r.ObservationReviewOnly++
		case KRAAOAC315Deny:
			r.ObservationDenied++
		default:
			r.ObservationHold++
		}
	}
	for _, v := range current {
		if v.Status == KRAAOAC315ReviewOnly && v.AvailableRows == 0 {
			v.Status = KRAAOAC315Hold
		}
		r.CurrentVersions = append(r.CurrentVersions, v)
		switch v.Status {
		case KRAAOAC315ReviewOnly:
			r.CurrentReviewOnly++
		case KRAAOAC315Deny:
			r.CurrentDenied++
		default:
			r.CurrentHold++
		}
	}
	sort.Slice(r.CurrentVersions, func(i, j int) bool {
		a, b := r.CurrentVersions[i], r.CurrentVersions[j]
		if a.Source != b.Source {
			return a.Source < b.Source
		}
		if a.FileID != b.FileID {
			return a.FileID < b.FileID
		}
		return a.DataVersion < b.DataVersion
	})
	return r, nil
}

// GenerateProvenanceReport is a conservative legacy text view. It has no
// explicit review cutoff, so cannot promote any observation-right claim. It
// does not parse or echo untrusted usage-right text as advice.
func (sm *KRAAOAC315SourceMetadata) GenerateProvenanceReport() string {
	var sb strings.Builder
	sb.WriteString("--- Provenance Report ---\nActual data admission: HOLD\n")
	sb.WriteString("Training/fine-tuning: DENY\nAutomated trading: DENY\nCommercial derivatives: DENY\nDecision imitation/raw storage/redistribution: DENY\n")
	if sm.Validate() != nil {
		sb.WriteString("Metadata: INVALID; Observation: HOLD\n")
		return sb.String()
	}
	n := kraaoac315Normalize(*sm)
	fmt.Fprintf(&sb, "Source: %q\nFile ID: %q\nData version: %q\nPublish: %q\nCollect: %q\nSHA-256: %q\nCoverage: %q\nSchema: %q\n", n.Source, n.FileID, n.DataVersion, n.PublishTime, n.CollectTime, n.SHA256, n.TimeCoverage, n.SchemaVersion)
	if n.SizeKnown {
		fmt.Fprintf(&sb, "Size: %d bytes\n", n.Size)
	} else {
		sb.WriteString("Size: UNKNOWN\n")
	}
	if n.License.Observation == KRAAOAC315Deny || n.License.Evidence.Status == KRAAOAC315Rejected {
		sb.WriteString("Observation: DENY\n")
	} else {
		sb.WriteString("Observation: HOLD; Usage rights unknown without explicit bound evidence and review cutoff.\n")
	}
	sb.WriteString("Public visibility, byte length and record counts do not prove authenticity. Legacy free-text claims are not permission.\n")
	return sb.String()
}

// KRAAOAC315ComputeSHA256 is retained only for source compatibility. The task
// is a metadata-only audit; do not hash data bytes here. Supply an independently
// obtained digest in SourceMetadata instead. Deprecated: always UNKNOWN.
func KRAAOAC315ComputeSHA256(_ []byte) string { return KRAAOAC315Unknown }
