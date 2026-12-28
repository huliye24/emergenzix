package historical

import (
	"fmt"
	"reflect"
	"strings"
	"testing"
	"time"
)

func KILDA03Fixture() (KILDA03Query, KILDA03DataSourceUsePolicyReceipt) {
	cut := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	r := KILDA03DataSourceUsePolicyReceipt{SourceID: "fixture", SourceType: "synthetic dataset", OriginVersion: "v1", PermissionScope: "restricted", LicenseRef: "fixture-license", AllowedOperations: []string{"ingest", "train"}, AvailableAt: cut.Add(-time.Hour), Expiration: cut.Add(time.Hour), Classification: "public", RetentionConstraint: "NO_ARCHIVE", RetentionState: KILDA03RetentionNoArchive, DocumentSHA: strings.Repeat("a", 64)}
	return KILDA03Query{Partition: "SYNTHETIC_METADATA", Operation: "train", Cutoff: cut, Expected: []KILDA03SourceKey{{r.SourceID, r.OriginVersion}}}, r
}
func TestKILDA03ValidPublicRestricted(t *testing.T) {
	q, r := KILDA03Fixture()
	got, e := KILDA03AuditPolicy(q, []KILDA03DataSourceUsePolicyReceipt{r})
	if e != nil || got.Status != "STRUCTURAL_METADATA_ONLY" || got.StructuralN != 1 || got.ReportSHA == "" {
		t.Fatal(got, e)
	}
	for _, op := range []string{"archive", "external_share"} {
		q.Operation = op
		got, e = KILDA03AuditPolicy(q, []KILDA03DataSourceUsePolicyReceipt{r})
		if e != nil || got.Status != "HOLD" || got.Rows[0].Reason != "OPERATION_NOT_GRANTED" {
			t.Fatal(got, e)
		}
	}
}
func TestKILDA03ValidTrainingOnly(t *testing.T) {
	q, r := KILDA03Fixture()
	r.AllowedOperations = []string{"train"}
	r.Classification = "private"
	got, e := KILDA03AuditPolicy(q, []KILDA03DataSourceUsePolicyReceipt{r})
	if e != nil || got.Status != "STRUCTURAL_METADATA_ONLY" {
		t.Fatal(got, e)
	}
	q.Operation = "external_share"
	r.AllowedOperations = append(r.AllowedOperations, "external_share")
	got, e = KILDA03AuditPolicy(q, []KILDA03DataSourceUsePolicyReceipt{r})
	if e != nil || got.Status != "HOLD" || got.Rows[0].Reason != "NONPUBLIC_SHARE_HOLD" {
		t.Fatal(got, e)
	}
}
func TestKILDA03DeniedUnknownAndTiming(t *testing.T) {
	for _, tc := range []struct {
		name, reason string
		mut          func(*KILDA03DataSourceUsePolicyReceipt)
	}{
		{"denied", "EXPLICIT_DENIAL", func(r *KILDA03DataSourceUsePolicyReceipt) { r.PermissionScope = "DENIED" }},
		{"operation denied", "EXPLICIT_DENIAL", func(r *KILDA03DataSourceUsePolicyReceipt) { r.DeniedOperations = []string{"train"} }},
		{"credential", "SENSITIVE_METADATA_HOLD", func(r *KILDA03DataSourceUsePolicyReceipt) { r.CredentialFlag = true }},
		{"PII", "SENSITIVE_METADATA_HOLD", func(r *KILDA03DataSourceUsePolicyReceipt) { r.IsPII = true }},
		{"missing document", "MISSING_DOCUMENT_OR_RETENTION", func(r *KILDA03DataSourceUsePolicyReceipt) { r.LicenseRef = "" }},
		{"missing receipt", "MISSING_DOCUMENT_OR_RETENTION", func(r *KILDA03DataSourceUsePolicyReceipt) { r.DocumentSHA = "" }},
		{"expired", "NOT_AVAILABLE_OR_EXPIRED", func(r *KILDA03DataSourceUsePolicyReceipt) { r.Expiration = r.AvailableAt.Add(time.Hour) }},
		{"late", "NOT_AVAILABLE_OR_EXPIRED", func(r *KILDA03DataSourceUsePolicyReceipt) { r.AvailableAt = r.Expiration.Add(-time.Nanosecond) }},
		{"scope unknown", "UNKNOWN_SCOPE", func(r *KILDA03DataSourceUsePolicyReceipt) { r.PermissionScope = "UNKNOWN" }},
		{"empty ops", "OPERATION_NOT_GRANTED", func(r *KILDA03DataSourceUsePolicyReceipt) { r.AllowedOperations = nil }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			q, r := KILDA03Fixture()
			tc.mut(&r)
			got, e := KILDA03AuditPolicy(q, []KILDA03DataSourceUsePolicyReceipt{r})
			if e != nil || got.Status != "HOLD" || got.Rows[0].Reason != tc.reason {
				t.Fatal(got, e)
			}
		})
	}
}
func TestKILDA03MixedSourcesAndImmutability(t *testing.T) {
	q, a := KILDA03Fixture()
	b := a
	b.SourceID = "other"
	b.PermissionScope = "unknown"
	q.Expected = append(q.Expected, KILDA03SourceKey{b.SourceID, b.OriginVersion})
	x := []KILDA03DataSourceUsePolicyReceipt{a, b}
	r, e := KILDA03AuditPolicy(q, x)
	if e != nil || r.StructuralN != 1 || r.HoldN != 1 || r.Status != "HOLD" {
		t.Fatal(r, e)
	}
	x[0], x[1] = x[1], x[0]
	q.Expected[0], q.Expected[1] = q.Expected[1], q.Expected[0]
	x[1].AllowedOperations = []string{"train", "ingest"}
	r2, e := KILDA03AuditPolicy(q, x)
	if e != nil || !reflect.DeepEqual(r, r2) || x[1].AllowedOperations[0] != "train" || q.Expected[0].SourceID != "other" {
		t.Fatal(r, r2, e)
	}
	r, e = KILDA03AuditPolicy(q, x[:1])
	if e != nil || r.Status != "HOLD" || r.ObservedN != 1 || r.HoldN != 2 {
		t.Fatal(r, e)
	}
}
func TestKILDA03InvalidNoPartialAndLegacy(t *testing.T) {
	q, r := KILDA03Fixture()
	if KILDA03ValidatePolicyReceipt(r) == nil {
		t.Fatal("legacy implicitly authorized")
	}
	for _, mut := range []func(*KILDA03DataSourceUsePolicyReceipt){func(x *KILDA03DataSourceUsePolicyReceipt) { x.AllowedOperations = []string{"train", "train"} }, func(x *KILDA03DataSourceUsePolicyReceipt) { x.DocumentSHA = strings.Repeat("0", 64) }, func(x *KILDA03DataSourceUsePolicyReceipt) { x.Expiration = x.AvailableAt }, func(x *KILDA03DataSourceUsePolicyReceipt) { x.SourceID = "other" }, func(x *KILDA03DataSourceUsePolicyReceipt) { x.AllowedOperations = []string{"TRAIN"} }, func(x *KILDA03DataSourceUsePolicyReceipt) { x.Classification = " private" }} {
		b := r
		mut(&b)
		got, e := KILDA03AuditPolicy(q, []KILDA03DataSourceUsePolicyReceipt{b})
		if e == nil || got.Status != "INVALID" || len(got.Rows) != 0 {
			t.Fatal(got, e)
		}
	}
	if got, e := KILDA03AuditPolicy(q, []KILDA03DataSourceUsePolicyReceipt{r, r}); e == nil || got.Status != "INVALID" {
		t.Fatal(got, e)
	}
	q.Expected = nil
	for i := 0; i < KILDA03MaxSources+1; i++ {
		q.Expected = append(q.Expected, KILDA03SourceKey{fmt.Sprint(i), "v1"})
	}
	if got, e := KILDA03AuditPolicy(q, nil); e == nil || got.Status != "INVALID" {
		t.Fatal(got, e)
	}
}

func TestKILDA03RetentionConstraintRegression(t *testing.T) {
	q, r := KILDA03Fixture()
	q.Operation = "archive"
	r.AllowedOperations = []string{"archive"}
	r.RetentionConstraint = "NO_ARCHIVE"
	got, e := KILDA03AuditPolicy(q, []KILDA03DataSourceUsePolicyReceipt{r})
	if e != nil || got.Status != "HOLD" {
		t.Errorf("explicit no archive accepted: %+v %v", got, e)
	}
	r.RetentionConstraint = "retention expired"
	got, e = KILDA03AuditPolicy(q, []KILDA03DataSourceUsePolicyReceipt{r})
	if e != nil || got.Status != "HOLD" {
		t.Errorf("unknown free-text retention accepted: %+v %v", got, e)
	}
}

func TestKILDA03TypedRetentionExpiryAndContradictions(t *testing.T) {
	q, r := KILDA03Fixture()
	q.Operation = "archive"
	r.AllowedOperations = []string{"archive"}
	r.RetentionState = KILDA03RetentionUntil
	r.RetentionConstraint = "UNTIL"
	r.RetentionUntil = q.Cutoff.Add(time.Minute)
	got, e := KILDA03AuditPolicy(q, []KILDA03DataSourceUsePolicyReceipt{r})
	if e != nil || got.Status != "STRUCTURAL_METADATA_ONLY" {
		t.Fatal(got, e)
	}
	for _, tc := range []struct {
		reason string
		mut    func(*KILDA03DataSourceUsePolicyReceipt)
	}{
		{"RETENTION_EXPIRED", func(x *KILDA03DataSourceUsePolicyReceipt) { x.RetentionUntil = q.Cutoff }},
		{"RETENTION_UNKNOWN_OR_CONTRADICTION", func(x *KILDA03DataSourceUsePolicyReceipt) { x.RetentionUntil = time.Time{} }},
		{"RETENTION_UNKNOWN_OR_CONTRADICTION", func(x *KILDA03DataSourceUsePolicyReceipt) { x.RetentionUntil = x.Expiration.Add(time.Nanosecond) }},
		{"RETENTION_UNKNOWN_OR_CONTRADICTION", func(x *KILDA03DataSourceUsePolicyReceipt) { x.RetentionConstraint = "NO_ARCHIVE" }},
		{"RETENTION_UNKNOWN_OR_CONTRADICTION", func(x *KILDA03DataSourceUsePolicyReceipt) { x.RetentionState = "UNKNOWN" }},
		{"RETENTION_NO_ARCHIVE", func(x *KILDA03DataSourceUsePolicyReceipt) {
			x.RetentionState = KILDA03RetentionNoArchive
			x.RetentionConstraint = "NO_ARCHIVE"
			x.RetentionUntil = time.Time{}
		}},
	} {
		bad := r
		tc.mut(&bad)
		got, e := KILDA03AuditPolicy(q, []KILDA03DataSourceUsePolicyReceipt{bad})
		if e != nil || got.Status != "HOLD" || got.Rows[0].Reason != tc.reason {
			t.Fatalf("%s %+v %v", tc.reason, got, e)
		}
	}
}
