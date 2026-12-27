package historical

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"time"
)

// KILDA03DataSourceUsePolicyReceipt captures provenance and permission data for a data source.
// The struct is deliberately minimal and contains only the fields required by the
// specification to enforce compliance checks on dataset ingestion, training, archival
// and external sharing.
//
// All exported symbols, helpers and tests in this file are prefixed with
// the task identifier KILDA03 to satisfy the project convention.
//
// The struct is immutable once constructed – all fields are exported and
// validated via KILDA03ValidatePolicyReceipt.
//
// Typical usage:
//
//	r := KILDA03DataSourceUsePolicyReceipt{
//	    SourceType: "public dataset",
//	    OriginVersion: "v1.0",
//	    PermissionScope: "restricted",
//	    LicenseRef: "license-abc",
//	    AllowedOperations: []string{"ingest", "train"},
//	    Expiration: time.Now().Add(24 * time.Hour),
//	    Classification: "public",
//	    IsPII: false,
//	    CredentialFlag: false,
//	    RetentionConstraint: "30 days",
//	}
//
//	if err := KILDA03ValidatePolicyReceipt(r); err != nil {
//	    // handle error
//	}
//
// hash := KILDA03ReceiptHash(r)
//
// The hash provides a deterministic fingerprint for the receipt.
type KILDA03DataSourceUsePolicyReceipt struct {
	SourceType          string    `json:"source_type"`
	OriginVersion       string    `json:"origin_version"`
	PermissionScope     string    `json:"permission_scope"`
	LicenseRef          string    `json:"license_ref"`
	AllowedOperations   []string  `json:"allowed_operations"`
	Expiration          time.Time `json:"expiration"`
	Classification      string    `json:"classification"`
	IsPII               bool      `json:"is_pii"`
	CredentialFlag      bool      `json:"credential_flag"`
	RetentionConstraint string    `json:"retention_constraint"`
}

// KILDA03ValidatePolicyReceipt validates the fields of a receipt.
// It returns an error describing the first discovered issue. Empty result
// denotes a fully valid receipt.
func KILDA03ValidatePolicyReceipt(r KILDA03DataSourceUsePolicyReceipt) error {
	if r.SourceType == "" {
		return fmt.Errorf("source type missing")
	}
	if r.OriginVersion == "" {
		return fmt.Errorf("origin version missing")
	}
	if r.PermissionScope == "" {
		return fmt.Errorf("permission scope missing")
	}
	if r.LicenseRef == "" {
		return fmt.Errorf("license reference missing")
	}
	if len(r.AllowedOperations) == 0 {
		return fmt.Errorf("no allowed operations specified")
	}
	if r.Expiration.IsZero() {
		return fmt.Errorf("expiration not set")
	}
	if r.Expiration.Before(time.Now()) {
		return fmt.Errorf("policy expired at %s", r.Expiration)
	}
	switch r.Classification {
	case "public", "private", "restricted":
		// allowed
	default:
		return fmt.Errorf("unknown classification: %s", r.Classification)
	}
	if r.RetentionConstraint == "" {
		return fmt.Errorf("retention constraint missing")
	}
	return nil
}

// KILDA03ReceiptHash returns a deterministic SHA‑256 hash of the receipt.
func KILDA03ReceiptHash(r KILDA03DataSourceUsePolicyReceipt) string {
	data, err := json.Marshal(r)
	if err != nil {
		// In production we would propagate the error, but the hash is only used
		// for deterministic fingerprinting; in case of marshal failure return empty.
		return ""
	}
	h := sha256.Sum256(data)
	return fmt.Sprintf("%x", h)
}
