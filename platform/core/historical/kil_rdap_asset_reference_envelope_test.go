package historical

import (
	"context"
	"testing"
	"time"
)

func TestKILRDAPRD01SameImmutableReference(t *testing.T) {
	content := []byte("sample data for asset")
	cutoff := time.Now().Add(24 * time.Hour)
	ref1, err := NewKILRDAPRD01AssetReferenceEnvelope("https://example.org/asset1", "v1", content, KILRDAPRD01GradePositive, KILRDAPRD01AllowUseDA03Receipt, cutoff)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	ref2, err := NewKILRDAPRD01AssetReferenceEnvelope("https://example.org/asset1", "v1", content, KILRDAPRD01GradePositive, KILRDAPRD01AllowUseDA03Receipt, cutoff)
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
	cutoff := time.Now().Add(24 * time.Hour)
	ref1, err := NewKILRDAPRD01AssetReferenceEnvelope("https://example.org/asset1", "v1", content1, KILRDAPRD01GradePositive, KILRDAPRD01AllowUseDA03Receipt, cutoff)
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	ref2, err := NewKILRDAPRD01AssetReferenceEnvelope("https://example.org/asset1", "v2", content2, KILRDAPRD01GradePositive, KILRDAPRD01AllowUseDA03Receipt, cutoff)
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
	cutoff := time.Now().Add(24 * time.Hour)
	ref, err := NewKILRDAPRD01AssetReferenceEnvelope("https://example.org/asset1", "v1", content1, KILRDAPRD01GradePositive, KILRDAPRD01AllowUseDA03Receipt, cutoff)
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	if err := ref.Validate(content2); err == nil {
		t.Fatalf("expected validation to fail for mismatched content")
	}
}

func TestKILRDAPRD01UnresolvedReference(t *testing.T) {
	content := []byte("some data")
	cutoff := time.Now().Add(24 * time.Hour)
	ref, err := NewKILRDAPRD01AssetReferenceEnvelope("https://example.org/asset1", "v1", content, KILRDAPRD01GradePositive, KILRDAPRD01AllowUseDA03Receipt, cutoff)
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
