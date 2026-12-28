package historical

import (
	"context"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestKILRDAPRD01SameImmutableReference(t *testing.T) {
	content := []byte("sample data for asset")
	cutoff := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	ref1, err := NewKILRDAPRD01AssetReferenceEnvelope("synthetic:fixture", "v1", content, KILRDAPRD01GradePositive, KILRDAPRD01AllowUseDA03Receipt, cutoff)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	ref2, err := NewKILRDAPRD01AssetReferenceEnvelope("synthetic:fixture", "v1", content, KILRDAPRD01GradePositive, KILRDAPRD01AllowUseDA03Receipt, cutoff)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !ref1.Equal(ref2) {
		t.Fatalf("references should be equal, got %v and %v", ref1, ref2)
	}
}

func TestKILRDAPRD01DifferentRevisionChangesDigest(t *testing.T) {
	content1 := []byte("sample data v1")
	content2 := []byte("sample data v2")
	cutoff := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	ref1, err := NewKILRDAPRD01AssetReferenceEnvelope("synthetic:fixture", "v1", content1, KILRDAPRD01GradePositive, KILRDAPRD01AllowUseDA03Receipt, cutoff)
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	ref2, err := NewKILRDAPRD01AssetReferenceEnvelope("synthetic:fixture", "v2", content2, KILRDAPRD01GradePositive, KILRDAPRD01AllowUseDA03Receipt, cutoff)
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	if ref1.KILRDAPRD01Digest == ref2.KILRDAPRD01Digest {
		t.Fatalf("expected different digests for different revisions")
	}
}

func TestKILRDAPRD01InvalidDigestValidation(t *testing.T) {
	content1 := []byte("original data")
	content2 := []byte("tampered data")
	cutoff := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	ref, err := NewKILRDAPRD01AssetReferenceEnvelope("synthetic:fixture", "v1", content1, KILRDAPRD01GradePositive, KILRDAPRD01AllowUseDA03Receipt, cutoff)
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	if err := ref.Validate(content2); err == nil {
		t.Fatalf("expected validation to fail for mismatched content")
	}
}

func TestKILRDAPRD01UnresolvedReference(t *testing.T) {
	content := []byte("some data")
	cutoff := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	ref, err := NewKILRDAPRD01AssetReferenceEnvelope("synthetic:fixture", "v1", content, KILRDAPRD01GradePositive, KILRDAPRD01AllowUseDA03Receipt, cutoff)
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	resolver := NewInMemoryKILRDAPRD01Resolver()
	// No store, so resolution should fail.
	_, err = resolver.Resolve(context.Background(), ref)
	if err == nil {
		t.Fatalf("expected error resolving unknown reference")
	}
}

func KILRDAPRD01Fixture() (KILRDAPRD01Spec, KILRDAPRD01Grant, KILRDAPRD01Request, []byte) {
	cut := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	s := KILRDAPRD01Spec{AssetID: "sample", Revision: "v1", Schema: "schema-v1", SourceID: "synthetic-src", SourceVersion: "s1", Partition: "SYNTHETIC", Grade: KILRDAPRD01GradePositive, AvailableAt: cut.Add(-time.Hour), Cutoff: cut}
	g := KILRDAPRD01Grant{SourceID: s.SourceID, SourceVersion: s.SourceVersion, ReceiptSHA: strings.Repeat("a", 64), Partition: "SYNTHETIC_METADATA", Status: "STRUCTURAL_METADATA_ONLY", Classification: "public", AvailableAt: cut.Add(-2 * time.Hour), ExpiresAt: cut.Add(time.Hour), AllowedOperations: []string{"ingest", "archive"}}
	q := KILRDAPRD01Request{AssetID: s.AssetID, Revision: s.Revision, Schema: s.Schema, Partition: s.Partition, Operation: "ingest", ModelContext: "model-A", Cutoff: cut}
	return s, g, q, []byte("synthetic bytes")
}
func TestKILRDAPRD01TypedCrossModelImmutableReference(t *testing.T) {
	s, g, q, content := KILRDAPRD01Fixture()
	e, err := KILRDAPRD01NewSyntheticReference(s, content, g)
	if err != nil {
		t.Fatal(err)
	}
	q.ReferenceSHA = e.ReferenceSHA
	before := append([]string(nil), g.AllowedOperations...)
	g2 := g
	g2.AllowedOperations = []string{"archive", "ingest"}
	other, err := KILRDAPRD01NewSyntheticReference(s, content, g2)
	if err != nil || !e.Equal(other) || !reflect.DeepEqual(g.AllowedOperations, before) {
		t.Fatal(e, other, err)
	}
	r := NewInMemoryKILRDAPRD01Resolver()
	if err := r.KILRDAPRD01AddSynthetic(e, content, g); err != nil {
		t.Fatal(err)
	}
	content[0] = 'X'
	x, err := r.KILRDAPRD01ResolveSynthetic(context.Background(), e, g, q)
	if err != nil || string(x) != "synthetic bytes" {
		t.Fatal(x, err)
	}
	x[0] = 'Y'
	q.ModelContext = "model-B"
	y, err := r.KILRDAPRD01ResolveSynthetic(context.Background(), other, g2, q)
	if err != nil || string(y) != "synthetic bytes" {
		t.Fatal(y, err)
	}
	if _, err := r.Resolve(context.Background(), e); err == nil {
		t.Fatal("legacy bypass")
	}
}
func TestKILRDAPRD01VersionConflictAndHistoricalReference(t *testing.T) {
	s, g, q, content := KILRDAPRD01Fixture()
	r := NewInMemoryKILRDAPRD01Resolver()
	e, err := KILRDAPRD01NewSyntheticReference(s, content, g)
	if err != nil {
		t.Fatal(err)
	}
	q.ReferenceSHA = e.ReferenceSHA
	if err := r.KILRDAPRD01AddSynthetic(e, content, g); err != nil {
		t.Fatal(err)
	}
	changed, err := KILRDAPRD01NewSyntheticReference(s, []byte("changed"), g)
	if err != nil {
		t.Fatal(err)
	}
	if r.KILRDAPRD01AddSynthetic(changed, []byte("changed"), g) == nil {
		t.Fatal("same revision conflict")
	}
	s.Revision = "v2"
	s.Grade = KILRDAPRD01GradeNegative
	changed, err = KILRDAPRD01NewSyntheticReference(s, []byte("changed"), g)
	if err != nil || changed.Equal(e) {
		t.Fatal(err)
	}
	if err := r.KILRDAPRD01AddSynthetic(changed, []byte("changed"), g); err != nil {
		t.Fatal(err)
	}
	old, err := r.KILRDAPRD01ResolveSynthetic(context.Background(), e, g, q)
	if err != nil || string(old) != "synthetic bytes" {
		t.Fatal(old, err)
	}
	q.Revision = "v2"
	q.ReferenceSHA = changed.ReferenceSHA
	v, err := r.KILRDAPRD01ResolveSynthetic(context.Background(), changed, g, q)
	if err != nil || string(v) != "changed" {
		t.Fatal(v, err)
	}
}
func TestKILRDAPRD01RejectStaleOrIncompatibleContext(t *testing.T) {
	s, g, q, content := KILRDAPRD01Fixture()
	e, err := KILRDAPRD01NewSyntheticReference(s, content, g)
	if err != nil {
		t.Fatal(err)
	}
	q.ReferenceSHA = e.ReferenceSHA
	r := NewInMemoryKILRDAPRD01Resolver()
	if err := r.KILRDAPRD01AddSynthetic(e, content, g); err != nil {
		t.Fatal(err)
	}
	for _, mut := range []func(*KILRDAPRD01Request){func(x *KILRDAPRD01Request) { x.Revision = "other" }, func(x *KILRDAPRD01Request) { x.Schema = "stale" }, func(x *KILRDAPRD01Request) { x.Cutoff = x.Cutoff.Add(time.Hour) }, func(x *KILRDAPRD01Request) { x.Cutoff = x.Cutoff.Add(-time.Hour) }, func(x *KILRDAPRD01Request) { x.Operation = "train" }, func(x *KILRDAPRD01Request) { x.Partition = "SEALED" }, func(x *KILRDAPRD01Request) { x.ReferenceSHA = strings.Repeat("b", 64) }} {
		bad := q
		mut(&bad)
		if got, err := r.KILRDAPRD01ResolveSynthetic(context.Background(), e, g, bad); err == nil || got != nil {
			t.Fatal("context bypass", bad, got)
		}
	}
	for _, mut := range []func(*KILRDAPRD01Grant){func(x *KILRDAPRD01Grant) { x.AllowedOperations = []string{"train", "ingest", "archive"} }, func(x *KILRDAPRD01Grant) { x.ReceiptSHA = strings.Repeat("b", 64) }, func(x *KILRDAPRD01Grant) { x.ExpiresAt = s.Cutoff }, func(x *KILRDAPRD01Grant) { x.SourceVersion = "other" }, func(x *KILRDAPRD01Grant) { x.Sensitive = true }, func(x *KILRDAPRD01Grant) { x.Classification = "private" }} {
		bad := g
		mut(&bad)
		if got, err := r.KILRDAPRD01ResolveSynthetic(context.Background(), e, bad, q); err == nil || got != nil {
			t.Fatal("grant bypass", got)
		}
	}
	bad := *e
	bad.Revision = "other"
	if got, err := r.KILRDAPRD01ResolveSynthetic(context.Background(), &bad, g, q); err == nil || got != nil {
		t.Fatal("mutable envelope bypass")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := r.KILRDAPRD01ResolveSynthetic(ctx, e, g, q); err == nil {
		t.Fatal("cancelled context")
	}
}
func TestKILRDAPRD01SyntheticAdmissionAndExplicitDenial(t *testing.T) {
	s, g, q, content := KILRDAPRD01Fixture()
	bad := s
	bad.AvailableAt = bad.Cutoff.Add(time.Nanosecond)
	if _, err := KILRDAPRD01NewSyntheticReference(bad, content, g); err == nil {
		t.Fatal("future evidence")
	}
	bad = s
	bad.AssetID = "not/an/id"
	if _, err := KILRDAPRD01NewSyntheticReference(bad, content, g); err == nil {
		t.Fatal("non-synthetic ID")
	}
	expired := g
	expired.ExpiresAt = s.Cutoff
	if _, err := KILRDAPRD01NewSyntheticReference(s, content, expired); err == nil {
		t.Fatal("expired grant")
	}
	g.DeniedOperations = []string{"ingest"}
	e, err := KILRDAPRD01NewSyntheticReference(s, content, g)
	if err != nil {
		t.Fatal(err)
	}
	r := NewInMemoryKILRDAPRD01Resolver()
	q.ReferenceSHA = e.ReferenceSHA
	if _, err := r.KILRDAPRD01ResolveSynthetic(context.Background(), e, g, q); err == nil {
		t.Fatal("unresolved")
	}
	if err := r.KILRDAPRD01AddSynthetic(e, []byte("wrong"), g); err == nil {
		t.Fatal("invalid content admitted")
	}
	if err := r.KILRDAPRD01AddSynthetic(e, content, g); err != nil {
		t.Fatal(err)
	}
	if got, err := r.KILRDAPRD01ResolveSynthetic(context.Background(), e, g, q); err == nil || got != nil {
		t.Fatal("explicit denied operation")
	}
	if _, err := KILRDAPRD01NewSyntheticReference(s, make([]byte, KILRDAPRD01MaxContent+1), g); err == nil {
		t.Fatal("content budget")
	}
}
