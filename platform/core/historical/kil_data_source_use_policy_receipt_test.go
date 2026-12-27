package historical

import (
	"testing"
	"time"
)

func kilda03TestReceipt(expiration time.Time, ops []string, classification string) KILDA03DataSourceUsePolicyReceipt {
	return KILDA03DataSourceUsePolicyReceipt{
		SourceType:          "public dataset",
		OriginVersion:       "v1.0",
		PermissionScope:     "restricted",
		LicenseRef:          "license-xyz",
		AllowedOperations:   ops,
		Expiration:          expiration,
		Classification:      classification,
		IsPII:               false,
		CredentialFlag:      false,
		RetentionConstraint: "30 days",
	}
}

func TestKILDA03ValidPublicRestricted(t *testing.T) {
	rec := kilda03TestReceipt(time.Now().Add(24*time.Hour), []string{"ingest", "train"}, "public")
	if err := KILDA03ValidatePolicyReceipt(rec); err != nil {
		t.Fatalf("expected VALID receipt, got error: %v", err)
	}
}

func TestKILDA03ValidTrainingOnly(t *testing.T) {
	rec := kilda03TestReceipt(time.Now().Add(24*time.Hour), []string{"train"}, "private")
	if err := KILDA03ValidatePolicyReceipt(rec); err != nil {
		t.Fatalf("expected VALID receipt, got error: %v", err)
	}
}

func TestKILDA03ErrExpired(t *testing.T) {
	rec := kilda03TestReceipt(time.Now().Add(-1*time.Hour), []string{"ingest"}, "public")
	if err := KILDA03ValidatePolicyReceipt(rec); err == nil {
		t.Fatal("expected error for expired policy, got nil")
	}
}

func TestKILDA03ErrMissingLicense(t *testing.T) {
	rec := kilda03TestReceipt(time.Now().Add(24*time.Hour), []string{"ingest"}, "public")
	rec.LicenseRef = ""
	if err := KILDA03ValidatePolicyReceipt(rec); err == nil {
		t.Fatal("expected error for missing license, got nil")
	}
}

func TestKILDA03ErrEmptyAllowed(t *testing.T) {
	rec := kilda03TestReceipt(time.Now().Add(24*time.Hour), []string{}, "public")
	if err := KILDA03ValidatePolicyReceipt(rec); err == nil {
		t.Fatal("expected error for empty allowed operations, got nil")
	}
}

func TestKILDA03ReceiptHashDeterministic(t *testing.T) {
	rec := kilda03TestReceipt(time.Now().Add(24*time.Hour), []string{"ingest", "train"}, "public")
	h1 := KILDA03ReceiptHash(rec)
	h2 := KILDA03ReceiptHash(rec)
	if h1 != h2 {
		t.Fatalf("hashes differ: %s vs %s", h1, h2)
	}
}
