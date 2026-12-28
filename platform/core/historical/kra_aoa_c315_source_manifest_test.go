package historical

import (
	"math"
	"reflect"
	"strings"
	"testing"
	"time"
)

func KRAAOAC315Fixture() (KRAAOAC315SourceMetadata, time.Time) {
	sm := KRAAOAC315SourceMetadata{
		Source: "https://example.com/synthetic-manifest", FileID: "synthetic-fixture", DataVersion: "v1",
		PublishTime: "2026-01-03T00:00:00Z", CollectTime: "2026-01-04T00:00:00Z",
		SHA256: strings.Repeat("a", 64), Size: 123, SizeKnown: true,
		TimeCoverage: "2026-01-01T00:00:00Z/2026-01-02T00:00:00Z", SchemaVersion: "s1",
		UsageRights: "public synthetic assertion", VerificationStatus: "caller text only",
	}
	makeEvidence := func(ref, digest string) KRAAOAC315Evidence {
		return KRAAOAC315Evidence{Status: KRAAOAC315VerifiedClaim, Reference: ref, SHA256: digest,
			ReviewedAt: "2026-01-05T00:00:00Z", Source: sm.Source, FileID: sm.FileID,
			DataVersion: sm.DataVersion, FileSHA256: sm.SHA256}
	}
	sm.ProvenanceEvidence = makeEvidence("synthetic-provenance-receipt", strings.Repeat("b", 64))
	sm.License = KRAAOAC315License{ID: "synthetic-license", Version: "r1",
		Observation: KRAAOAC315ObservationClaim, EffectiveFrom: "2026-01-03T00:00:00Z",
		EffectiveUntil: "2026-02-01T00:00:00Z", Evidence: makeEvidence("synthetic-rights-receipt", strings.Repeat("c", 64)),
		EvidenceLicenseID: "synthetic-license", EvidenceLicenseVersion: "r1", EvidenceObservation: KRAAOAC315ObservationClaim,
		EvidenceEffectiveFrom: "2026-01-03T00:00:00Z", EvidenceEffectiveUntil: "2026-02-01T00:00:00Z"}
	return sm, time.Date(2026, 1, 10, 0, 0, 0, 0, time.UTC)
}
func KRAAOAC315AssertDenied(t *testing.T, r KRAAOAC315UseReview) {
	t.Helper()
	for _, d := range []string{r.Training, r.AutomatedTrading, r.CommercialDerivative, r.DecisionImitation, r.RawStorage, r.Redistribution} {
		if d != KRAAOAC315Deny {
			t.Fatalf("prohibited use not denied: %+v", r)
		}
	}
	if r.ActualDataAdmission != KRAAOAC315Hold {
		t.Fatalf("actual admission not held: %+v", r)
	}
}
func KRAAOAC315Rebind(sm *KRAAOAC315SourceMetadata) {
	for _, e := range []*KRAAOAC315Evidence{&sm.ProvenanceEvidence, &sm.License.Evidence} {
		e.Source, e.FileID, e.DataVersion, e.FileSHA256 = sm.Source, sm.FileID, sm.DataVersion, sm.SHA256
	}
}

func TestKRAAOAC315ReviewNoTraining(t *testing.T) {
	for _, claim := range []string{"no training", "training allowed", "commercial use permitted", "automated trading", "research and TRAINING"} {
		sm := NewKRAAOAC315SourceMetadata(map[string]string{"usage_rights": claim})
		r := sm.GenerateProvenanceReport()
		if strings.Contains(r, "Training data usage permitted") || !strings.Contains(r, "Training/fine-tuning: DENY") ||
			!strings.Contains(r, "Automated trading: DENY") || !strings.Contains(r, "Commercial derivatives: DENY") {
			t.Fatalf("legacy claim affected deny policy: %q", r)
		}
	}
}
func TestKRAAOAC315ReviewNoResearch(t *testing.T) {
	for _, claim := range []string{"research prohibited", "research", "non-commercial research allowed", "verified"} {
		sm := NewKRAAOAC315SourceMetadata(map[string]string{"usage_rights": claim, "verif_status": "verified"})
		r := sm.GenerateProvenanceReport()
		if strings.Contains(r, "Non-commercial research usage allowed") || !strings.Contains(r, "Observation: HOLD") {
			t.Fatalf("free text promoted observation: %q", r)
		}
	}
}
func TestKRAAOAC315ReviewNegativeSize(t *testing.T) {
	for _, s := range []string{"-1", "NaN", "Inf", "9223372036854775808", "1.5"} {
		sm := NewKRAAOAC315SourceMetadata(map[string]string{"size": s})
		if sm.Validate() == nil {
			t.Fatalf("invalid size accepted: %q", s)
		}
	}
	zero := NewKRAAOAC315SourceMetadata(map[string]string{"size": "0"})
	missing := NewKRAAOAC315SourceMetadata(nil)
	if !zero.SizeKnown || missing.SizeKnown || zero.Validate() != nil || missing.Validate() != nil {
		t.Fatal("unknown vs explicit zero")
	}
	if !strings.Contains(missing.GenerateProvenanceReport(), "Size: UNKNOWN") {
		t.Fatal("unknown size converted to zero")
	}
}
func TestKRAAOAC315LegacyMapAndNoRawBytes(t *testing.T) {
	sm := NewKRAAOAC315SourceMetadata(map[string]string{
		"source": "https://example.com/fixture", "file_id": "synthetic", "data_version": "v1",
		"publish": "2026-01-03T00:00:00Z", "collect": "2026-01-04T00:00:00Z",
		"sha256": strings.Repeat("a", 64), "size": "42",
		"time_coverage": "2026-01-01T00:00:00Z/2026-01-02T00:00:00Z", "schema_version": "s1",
		"usage_rights": "research", "verif_status": "verified"})
	if sm.Validate() != nil || sm.Size != 42 || !sm.SizeKnown ||
		!strings.Contains(sm.GenerateProvenanceReport(), "Observation: HOLD") {
		t.Fatal(sm)
	}
	if KRAAOAC315ComputeSHA256([]byte("synthetic")) != KRAAOAC315Unknown {
		t.Fatal("legacy raw-byte helper unexpectedly processed data")
	}
	if NewKRAAOAC315SourceMetadata(map[string]string{"source": "x\nObservation: ALLOW"}).Validate() == nil {
		t.Fatal("control chars accepted")
	}
	if NewKRAAOAC315SourceMetadata(map[string]string{"sha256": "1234"}).Validate() == nil {
		t.Fatal("invalid digest accepted")
	}
}
func TestKRAAOAC315TypedEvidenceManualOnly(t *testing.T) {
	sm, cutoff := KRAAOAC315Fixture()
	// Even a fully structured, exact, in-window independent receipt about
	// observation is merely a caller-supplied claim, not data admission.
	r, e := KRAAOAC315AuditManifest([]KRAAOAC315SourceMetadata{sm}, cutoff)
	if e != nil || r.UniqueRows != 1 || r.ObservationReviewOnly != 1 || r.ProvenanceReviewOnly != 1 || r.ActualDataAdmission != KRAAOAC315Hold {
		t.Fatalf("%+v %v", r, e)
	}
	row := r.Rows[0].Review
	KRAAOAC315AssertDenied(t, row)
	if row.Observation != KRAAOAC315ReviewOnly || row.Provenance != KRAAOAC315ReviewOnly {
		t.Fatal(row)
	}
	if !strings.Contains(sm.GenerateProvenanceReport(), "Observation: HOLD") {
		t.Fatal("legacy text view without cutoff promoted claim")
	}
}
func TestKRAAOAC315ReviewDecisionReference(t *testing.T) {
	sm, cutoff := KRAAOAC315Fixture()
	// Independent decision table: explicit complete evidence + in-window
	// review => manual-review only; one missing/inactive field => HOLD;
	// explicit denial => DENY. Actual raw admission is never allowed.
	tests := []struct {
		name  string
		alter func(*KRAAOAC315SourceMetadata, *time.Time)
		want  string
	}{
		{"complete", func(_ *KRAAOAC315SourceMetadata, _ *time.Time) {}, KRAAOAC315ReviewOnly},
		{"unknown license", func(m *KRAAOAC315SourceMetadata, _ *time.Time) { m.License = KRAAOAC315License{} }, KRAAOAC315Hold},
		{"legacy rights verified", func(m *KRAAOAC315SourceMetadata, _ *time.Time) {
			m.License = KRAAOAC315License{}
			m.UsageRights = "research"
			m.VerificationStatus = "verified"
		}, KRAAOAC315Hold},
		{"missing manifest", func(m *KRAAOAC315SourceMetadata, _ *time.Time) { m.SchemaVersion = "" }, KRAAOAC315Hold},
		{"missing size", func(m *KRAAOAC315SourceMetadata, _ *time.Time) { m.Size = 0; m.SizeKnown = false }, KRAAOAC315Hold},
		{"explicit empty size", func(m *KRAAOAC315SourceMetadata, _ *time.Time) { m.Size = 0; m.SizeKnown = true }, KRAAOAC315ReviewOnly},
		{"unavailable source", func(m *KRAAOAC315SourceMetadata, _ *time.Time) { m.ProvenanceEvidence.Status = KRAAOAC315Unavailable }, KRAAOAC315Hold},
		{"missing provenance ref", func(m *KRAAOAC315SourceMetadata, _ *time.Time) { m.ProvenanceEvidence.Reference = "" }, KRAAOAC315Hold},
		{"missing rights digest", func(m *KRAAOAC315SourceMetadata, _ *time.Time) { m.License.Evidence.SHA256 = "" }, KRAAOAC315Hold},
		{"missing rights binding", func(m *KRAAOAC315SourceMetadata, _ *time.Time) { m.License.EvidenceLicenseVersion = "" }, KRAAOAC315Hold},
		{"missing rights scope", func(m *KRAAOAC315SourceMetadata, _ *time.Time) { m.License.EvidenceObservation = "" }, KRAAOAC315Hold},
		{"no license expiry", func(m *KRAAOAC315SourceMetadata, _ *time.Time) {
			m.License.EffectiveUntil = ""
			m.License.EvidenceEffectiveUntil = ""
		}, KRAAOAC315Hold},
		{"rights expired at cutoff", func(_ *KRAAOAC315SourceMetadata, t *time.Time) { *t = time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC) }, KRAAOAC315Hold},
		{"future evidence", func(_ *KRAAOAC315SourceMetadata, t *time.Time) { *t = time.Date(2026, 1, 4, 0, 0, 0, 0, time.UTC) }, KRAAOAC315Hold},
		{"future collection", func(_ *KRAAOAC315SourceMetadata, t *time.Time) { *t = time.Date(2026, 1, 3, 0, 0, 0, 0, time.UTC) }, KRAAOAC315Hold},
		{"explicit denied", func(m *KRAAOAC315SourceMetadata, _ *time.Time) {
			m.License.Observation = KRAAOAC315Deny
			m.License.EvidenceObservation = KRAAOAC315Deny
		}, KRAAOAC315Deny},
		{"rights rejected", func(m *KRAAOAC315SourceMetadata, _ *time.Time) { m.License.Evidence.Status = KRAAOAC315Rejected }, KRAAOAC315Deny},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m, c := sm, cutoff
			tt.alter(&m, &c)
			r, e := KRAAOAC315AuditManifest([]KRAAOAC315SourceMetadata{m}, c)
			if e != nil {
				t.Fatal(e)
			}
			d := r.Rows[0].Review
			KRAAOAC315AssertDenied(t, d)
			if d.Observation != tt.want {
				t.Fatalf("got %+v want %q", d, tt.want)
			}
			if r.ObservationDenied+r.ObservationHold+r.ObservationReviewOnly != r.UniqueRows {
				t.Fatal("denominator mismatch")
			}
		})
	}
}
func TestKRAAOAC315InvalidMetadata(t *testing.T) {
	sm, cutoff := KRAAOAC315Fixture()
	tests := []struct {
		name  string
		alter func(*KRAAOAC315SourceMetadata)
	}{
		{"negative length", func(m *KRAAOAC315SourceMetadata) { m.Size = -1 }},
		{"bad hash", func(m *KRAAOAC315SourceMetadata) { m.SHA256 = strings.Repeat("z", 64) }},
		{"source control", func(m *KRAAOAC315SourceMetadata) { m.Source = "x\ny" }},
		{"overlong text", func(m *KRAAOAC315SourceMetadata) { m.UsageRights = strings.Repeat("x", KRAAOAC315MaxFieldBytes+1) }},
		{"collection precedes publication", func(m *KRAAOAC315SourceMetadata) { m.CollectTime = "2026-01-02T00:00:00Z" }},
		{"coverage ends after publication", func(m *KRAAOAC315SourceMetadata) { m.TimeCoverage = "2026-01-01T00:00:00Z/2026-01-04T00:00:00Z" }},
		{"negative coverage", func(m *KRAAOAC315SourceMetadata) { m.TimeCoverage = "2026-01-02T00:00:00Z/2026-01-01T00:00:00Z" }},
		{"coverage date only", func(m *KRAAOAC315SourceMetadata) { m.TimeCoverage = "2026-01-01/2026-01-02" }},
		{"malformed time", func(m *KRAAOAC315SourceMetadata) { m.PublishTime = "NaN" }},
		{"review prior collection", func(m *KRAAOAC315SourceMetadata) { m.ProvenanceEvidence.ReviewedAt = "2026-01-03T00:00:00Z" }},
		{"wrong source", func(m *KRAAOAC315SourceMetadata) { m.ProvenanceEvidence.Source = "other" }},
		{"wrong version", func(m *KRAAOAC315SourceMetadata) { m.License.Evidence.DataVersion = "v9" }},
		{"wrong file digest", func(m *KRAAOAC315SourceMetadata) { m.ProvenanceEvidence.FileSHA256 = strings.Repeat("f", 64) }},
		{"arbitrary status", func(m *KRAAOAC315SourceMetadata) { m.ProvenanceEvidence.Status = "verified in marketing" }},
		{"wrong license version", func(m *KRAAOAC315SourceMetadata) { m.License.EvidenceLicenseVersion = "r78" }},
		{"wrong license scope", func(m *KRAAOAC315SourceMetadata) { m.License.EvidenceObservation = KRAAOAC315Deny }},
		{"wrong license interval", func(m *KRAAOAC315SourceMetadata) { m.License.EvidenceEffectiveUntil = "2026-03-01T00:00:00Z" }},
		{"forged typed permissions", func(m *KRAAOAC315SourceMetadata) { m.License.Observation = "TRAINING ALLOWED" }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := sm
			tt.alter(&m)
			r, e := KRAAOAC315AuditManifest([]KRAAOAC315SourceMetadata{m}, cutoff)
			if e == nil || r.UniqueRows != 0 || r.Rows != nil {
				t.Fatalf("invalid metadata accepted %+v %v", r, e)
			}
		})
	}
}
func TestKRAAOAC315DuplicatesRevisionsAndConflict(t *testing.T) {
	sm, cutoff := KRAAOAC315Fixture()
	// Normalized timezone and hex-case changes are exact duplicates.
	same := sm
	same.SHA256 = strings.ToUpper(same.SHA256)
	same.CollectTime = "2026-01-04T08:00:00+08:00"
	// A new distinct content version is preserved, not substituted.
	revised := sm
	revised.DataVersion = "v2"
	revised.SHA256 = strings.Repeat("d", 64)
	KRAAOAC315Rebind(&revised)
	// A separate source reporting the same content must not inherit rights.
	mirror := sm
	mirror.Source = "mirror-fixture"
	mirror.ProvenanceEvidence = KRAAOAC315Evidence{}
	mirror.License = KRAAOAC315License{}
	input := []KRAAOAC315SourceMetadata{sm, revised, mirror, same}
	before := append([]KRAAOAC315SourceMetadata(nil), input...)
	r, e := KRAAOAC315AuditManifest(input, cutoff)
	if e != nil || r.Expected != 4 || r.UniqueRows != 3 || r.ExactDuplicates != 1 || r.RepeatedContentRows != 1 ||
		r.ObservationReviewOnly != 2 || r.ObservationHold != 1 || !reflect.DeepEqual(input, before) {
		t.Fatalf("manifest %+v %v", r, e)
	}
	for _, row := range r.Rows {
		KRAAOAC315AssertDenied(t, row.Review)
	}
	reordered := []KRAAOAC315SourceMetadata{mirror, same, sm, revised}
	r2, e := KRAAOAC315AuditManifest(reordered, cutoff)
	if e != nil || !reflect.DeepEqual(r, r2) {
		t.Fatalf("report nondeterministic %+v %v", r2, e)
	}

	// Same identity/version conflicts in digest, schema, coverage or byte length.
	for _, mut := range []func(*KRAAOAC315SourceMetadata){
		func(m *KRAAOAC315SourceMetadata) { m.SHA256 = strings.Repeat("f", 64); KRAAOAC315Rebind(m) },
		func(m *KRAAOAC315SourceMetadata) { m.SchemaVersion = "other" },
		func(m *KRAAOAC315SourceMetadata) { m.TimeCoverage = "2026-01-01T01:00:00Z/2026-01-02T00:00:00Z" },
		func(m *KRAAOAC315SourceMetadata) { m.Size = 999 },
		func(m *KRAAOAC315SourceMetadata) { m.DataVersion = "v9"; KRAAOAC315Rebind(m) },
		func(m *KRAAOAC315SourceMetadata) {
			m.License.Observation = KRAAOAC315Deny
			m.License.EvidenceObservation = KRAAOAC315Deny
		},
	} {
		bad := sm
		mut(&bad)
		if _, e := KRAAOAC315AuditManifest([]KRAAOAC315SourceMetadata{sm, bad}, cutoff); e == nil {
			t.Fatal("conflicting revision accepted")
		}
	}
	// Same hash across separately named sources still cannot claim different length.
	badMirror := mirror
	badMirror.Size++
	if _, e := KRAAOAC315AuditManifest([]KRAAOAC315SourceMetadata{sm, badMirror}, cutoff); e == nil {
		t.Fatal("same content different byte size accepted")
	}
}
func TestKRAAOAC315MissingRowsNotMergedAndBounds(t *testing.T) {
	sm, cutoff := KRAAOAC315Fixture()
	a, b := sm, sm
	a.SchemaVersion = ""
	b.Size, b.SizeKnown = 0, false
	r, e := KRAAOAC315AuditManifest([]KRAAOAC315SourceMetadata{a, b}, cutoff)
	if e != nil || r.UniqueRows != 2 || r.ObservationHold != 2 {
		t.Fatalf("incomplete rows combined to fabricate completeness: %+v %v", r, e)
	}
	r, e = KRAAOAC315AuditManifest(nil, cutoff)
	if e != nil || r.ActualDataAdmission != KRAAOAC315Hold || r.Expected != 0 {
		t.Fatal(r, e)
	}
	if _, e := KRAAOAC315AuditManifest(nil, time.Time{}); e == nil {
		t.Fatal("zero cutoff accepted")
	}
	if _, e := KRAAOAC315AuditManifest(make([]KRAAOAC315SourceMetadata, KRAAOAC315MaxRows+1), cutoff); e == nil {
		t.Fatal("row budget ignored")
	}
	// int64 byte metadata may be extreme but proves neither authenticity nor
	// permission; no arithmetic on claimed lengths is performed.
	huge := sm
	huge.Size = math.MaxInt64
	huge.ProvenanceEvidence = KRAAOAC315Evidence{}
	r, e = KRAAOAC315AuditManifest([]KRAAOAC315SourceMetadata{huge}, cutoff)
	if e != nil || r.ObservationHold != 1 {
		t.Fatal(r, e)
	}
}

// Keep the independent review counterexamples as permanent regressions.
func TestKRAAOAC315ReviewerUnknownSizeBoundary(t *testing.T) {
	sm, cutoff := KRAAOAC315Fixture()
	sm.SizeKnown = false
	r, e := KRAAOAC315AuditManifest([]KRAAOAC315SourceMetadata{sm}, cutoff)
	if e == nil || r.ProvenanceReviewOnly != 0 || r.ObservationReviewOnly != 0 ||
		r.Rows != nil || r.ActualDataAdmission != KRAAOAC315Hold {
		t.Fatalf("contradictory unknown size accepted: %+v %v", r, e)
	}
	if !strings.Contains(sm.GenerateProvenanceReport(), "Metadata: INVALID") {
		t.Fatal("legacy report accepted contradictory size")
	}
	// An actually unknown size is HOLD; an explicitly known zero is valid
	// evidence metadata, but cannot confer actual data admission.
	sm.Size = 0
	r, e = KRAAOAC315AuditManifest([]KRAAOAC315SourceMetadata{sm}, cutoff)
	if e != nil || r.ObservationHold != 1 || r.Rows[0].Metadata.SizeKnown {
		t.Fatal(r, e)
	}
	sm.SizeKnown = true
	r, e = KRAAOAC315AuditManifest([]KRAAOAC315SourceMetadata{sm}, cutoff)
	if e != nil || r.ObservationReviewOnly != 1 || !r.Rows[0].Metadata.SizeKnown || r.ActualDataAdmission != KRAAOAC315Hold {
		t.Fatal(r, e)
	}
}

func TestKRAAOAC315ReviewerEvidenceStatusConflict(t *testing.T) {
	sm, cutoff := KRAAOAC315Fixture()
	for _, tc := range []struct {
		name string
		set  func(*KRAAOAC315SourceMetadata) *KRAAOAC315Evidence
	}{
		{"provenance", func(m *KRAAOAC315SourceMetadata) *KRAAOAC315Evidence { return &m.ProvenanceEvidence }},
		{"license", func(m *KRAAOAC315SourceMetadata) *KRAAOAC315Evidence { return &m.License.Evidence }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, state := range []string{KRAAOAC315Rejected, KRAAOAC315Unavailable, KRAAOAC315Unknown} {
				bad := sm
				ev := tc.set(&bad)
				ev.Status = state
				// Case-insensitive hashes and equivalent UTC instants are one
				// complete identity, not an escape from the conflict check.
				ev.SHA256 = strings.ToUpper(ev.SHA256)
				ev.FileSHA256 = strings.ToUpper(ev.FileSHA256)
				ev.ReviewedAt = "2026-01-05T08:00:00+08:00"
				for _, x := range [][]KRAAOAC315SourceMetadata{{sm, bad}, {bad, sm}} {
					before := append([]KRAAOAC315SourceMetadata(nil), x...)
					r, e := KRAAOAC315AuditManifest(x, cutoff)
					if e == nil || !strings.Contains(e.Error(), "conflicting review receipt status") ||
						r.ObservationReviewOnly != 0 || r.ProvenanceReviewOnly != 0 || r.Rows != nil ||
						r.ActualDataAdmission != KRAAOAC315Hold || !reflect.DeepEqual(x, before) {
						t.Fatalf("contradictory receipt accepted or input mutated: %s %+v %v", state, r, e)
					}
				}
			}
		})
	}
	// A distinctly timestamped later review is not the same receipt. Keep
	// both historical rows (actual admission is still HOLD).
	later := sm
	later.License.Evidence.Status = KRAAOAC315Rejected
	later.License.Evidence.ReviewedAt = "2026-01-06T00:00:00Z"
	r, e := KRAAOAC315AuditManifest([]KRAAOAC315SourceMetadata{later, sm, sm}, cutoff)
	if e != nil || r.UniqueRows != 2 || r.ExactDuplicates != 1 || r.ObservationReviewOnly != 1 ||
		r.ObservationDenied != 1 || r.ActualDataAdmission != KRAAOAC315Hold {
		t.Fatal(r, e)
	}
}

func TestKRAAOAC315CurrentVersionRevocation(t *testing.T) {
	sm, cutoff := KRAAOAC315Fixture()
	rejected := sm
	rejected.License.Evidence.Status = KRAAOAC315Rejected
	rejected.License.Evidence.ReviewedAt = "2026-01-06T00:00:00Z"
	r, e := KRAAOAC315AuditManifest([]KRAAOAC315SourceMetadata{sm, rejected}, cutoff)
	if e != nil || r.ObservationReviewOnly != 1 || r.ObservationDenied != 1 || r.CurrentReviewOnly != 0 || r.CurrentDenied != 1 || len(r.CurrentVersions) != 1 || r.CurrentVersions[0].Status != KRAAOAC315Deny {
		t.Fatal("stale positive evidence lacks current denial", r, e)
	}
}
func TestKRAAOAC315StrictTimestamp(t *testing.T) {
	sm, cutoff := KRAAOAC315Fixture()
	for _, stamp := range []string{"2026-01-04T00:00:00.0000000001Z", "2026-01-04T00:00:00,1Z", "2026-01-03T24:00:00Z", "2026-01-03T00:00:00+24:00"} {
		p := sm
		p.CollectTime = stamp
		if r, e := KRAAOAC315AuditManifest([]KRAAOAC315SourceMetadata{p}, cutoff); e == nil {
			t.Fatal("invalid timestamp accepted", stamp, r)
		}
	}
}

func TestKRAAOAC315CurrentCutoffAndUncertain(t *testing.T) {
	sm, cutoff := KRAAOAC315Fixture()
	future := sm
	future.License.Evidence.Status = KRAAOAC315Rejected
	future.License.Evidence.ReviewedAt = "2026-01-12T00:00:00Z"
	r, e := KRAAOAC315AuditManifest([]KRAAOAC315SourceMetadata{sm, future}, cutoff)
	if e != nil || r.FutureRows != 1 || r.CurrentReviewOnly != 1 || r.CurrentDenied != 0 || r.CurrentVersions[0].AvailableRows != 1 {
		t.Fatal("future rejection altered current scope", r, e)
	}
	unknown := sm
	unknown.CollectTime = ""
	unknown.License = KRAAOAC315License{}
	unknown.ProvenanceEvidence = KRAAOAC315Evidence{}
	r, e = KRAAOAC315AuditManifest([]KRAAOAC315SourceMetadata{sm, unknown}, cutoff)
	if e != nil || r.CurrentHold != 1 || r.CurrentReviewOnly != 0 || r.CurrentVersions[0].UncertainRows != 1 {
		t.Fatal("missing availability masked", r, e)
	}
	late := sm
	late.License.Evidence.Status = KRAAOAC315Rejected
	late.License.Evidence.ReviewedAt = "2026-01-06T00:00:00Z"
	latest := sm
	latest.License.Evidence.ReviewedAt = "2026-01-07T00:00:00Z"
	a := []KRAAOAC315SourceMetadata{latest, late, sm}
	r, e = KRAAOAC315AuditManifest(a, cutoff)
	if e != nil || r.CurrentDenied != 1 || r.CurrentReviewOnly != 0 || r.CurrentVersions[0].AvailableRows != 3 {
		t.Fatal("reassertion erased rejection", r, e)
	}
	r2, e := KRAAOAC315AuditManifest([]KRAAOAC315SourceMetadata{sm, latest, late}, cutoff)
	if e != nil || !reflect.DeepEqual(r, r2) {
		t.Fatal("order dependence", r2, e)
	}
	for _, row := range r.Rows {
		KRAAOAC315AssertDenied(t, row.Review)
	}
}

func TestKRAAOAC315IndependentRoleAvailability(t *testing.T) {
	sm, cutoff := KRAAOAC315Fixture()
	bad := sm
	bad.License.Evidence.Status = KRAAOAC315Rejected
	bad.License.Evidence.ReviewedAt = "2026-01-06T00:00:00Z"
	bad.ProvenanceEvidence.ReviewedAt = "2026-01-12T00:00:00Z"
	r, e := KRAAOAC315AuditManifest([]KRAAOAC315SourceMetadata{sm, bad}, cutoff)
	if e != nil || r.CurrentDenied != 1 || r.CurrentReviewOnly != 0 || r.FutureRows != 1 {
		t.Fatal("available rights denial skipped due to future provenance", r, e)
	}
}
func TestKRAAOAC315ZeroDigestSentinel(t *testing.T) {
	sm, cutoff := KRAAOAC315Fixture()
	for _, mut := range []func(*KRAAOAC315SourceMetadata){func(m *KRAAOAC315SourceMetadata) { m.SHA256 = strings.Repeat("0", 64); KRAAOAC315Rebind(m) }, func(m *KRAAOAC315SourceMetadata) { m.ProvenanceEvidence.SHA256 = strings.Repeat("0", 64) }, func(m *KRAAOAC315SourceMetadata) { m.License.Evidence.SHA256 = strings.Repeat("0", 64) }} {
		m := sm
		mut(&m)
		if r, e := KRAAOAC315AuditManifest([]KRAAOAC315SourceMetadata{m}, cutoff); e == nil {
			t.Fatal("zero digest sentinel accepted", r)
		}
	}
}

func TestKRAAOAC315NewReceiptSameLicense(t *testing.T) {
	sm, cutoff := KRAAOAC315Fixture()
	rejected := sm
	rejected.License.Evidence.Status = KRAAOAC315Rejected
	rejected.License.Evidence.ReviewedAt = "2026-01-06T00:00:00Z"
	rejected.License.Evidence.SHA256 = strings.Repeat("e", 64)
	r, e := KRAAOAC315AuditManifest([]KRAAOAC315SourceMetadata{sm, rejected}, cutoff)
	if e != nil || r.CurrentDenied != 1 || r.ObservationDenied != 1 || r.ObservationReviewOnly != 1 || r.CurrentReviewOnly != 0 {
		t.Fatal("distinct review receipt misinterpreted as license content conflict", r, e)
	}
}

func TestKRAAOAC315PartialRoleHoldAndFuture(t *testing.T) {
	sm, cutoff := KRAAOAC315Fixture()
	bad := sm
	bad.ProvenanceEvidence.Status = KRAAOAC315Unavailable
	bad.ProvenanceEvidence.ReviewedAt = "2026-01-06T00:00:00Z"
	bad.License.Evidence.ReviewedAt = "2026-01-12T00:00:00Z"
	r, e := KRAAOAC315AuditManifest([]KRAAOAC315SourceMetadata{sm, bad}, cutoff)
	if e != nil || r.CurrentHold != 1 || r.CurrentReviewOnly != 0 || r.FutureRows != 1 || r.CurrentVersions[0].PartialRows != 1 {
		t.Fatal(r, e)
	}
	future := sm
	future.License.Evidence.Status = KRAAOAC315Rejected
	future.License.Evidence.ReviewedAt = "2026-01-12T00:00:00Z"
	r, e = KRAAOAC315AuditManifest([]KRAAOAC315SourceMetadata{future}, cutoff)
	if e != nil || r.CurrentHold != 1 || r.CurrentDenied != 0 || r.ObservationDenied != 0 || r.CurrentVersions[0].AvailableRows != 0 {
		t.Fatal(r, e)
	}
}
