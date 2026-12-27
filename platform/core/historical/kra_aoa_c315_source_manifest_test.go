package historical

import (
	"strings"
	"testing"
)

func contains(s, substr string) bool {
	return strings.Contains(s, substr)
}

func TestNewSourceMetadataComplete(t *testing.T) {
	input := map[string]string{
		"source":         "https://example.com/data.csv",
		"publish":        "2026-01-01T00:00:00Z",
		"collect":        "2026-12-25T12:34:56Z",
		"sha256":         "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855",
		"size":           "12345",
		"time_coverage":  "2026-01-01/2026-12-25",
		"schema_version": "v1.0",
		"usage_rights":   "research",
		"verif_status":   "verified",
	}
	sm := NewSourceMetadata(input)
	if sm.Source != input["source"] {
		t.Errorf("Source: %s; expected %s", sm.Source, input["source"])
	}
	if sm.Size != 12345 {
		t.Errorf("Size: %d; expected 12345", sm.Size)
	}
	if err := sm.Validate(); err != nil {
		t.Fatalf("Validate error: %v", err)
	}
	report := sm.GenerateProvenanceReport()
	if !contains(report, "Non-commercial research usage allowed") {
		t.Errorf("Report missing guidance: %s", report)
	}
}

func TestNewSourceMetadataPartial(t *testing.T) {
	input := map[string]string{
		"source": "https://example.com/alpha.txt",
	}
	sm := NewSourceMetadata(input)
	if sm.PublishTime != Unknown {
		t.Errorf("PublishTime: %s; expected Unknown", sm.PublishTime)
	}
	if sm.Size != 0 {
		t.Errorf("Size: %d; expected 0", sm.Size)
	}
	if sm.UsageRights != Unknown {
		t.Errorf("UsageRights: %s; expected Unknown", sm.UsageRights)
	}
	if err := sm.Validate(); err != nil {
		t.Fatalf("Validate error on partial: %v", err)
	}
	report := sm.GenerateProvenanceReport()
	if !contains(report, "Usage rights unknown") {
		t.Errorf("Report missing unknown usage: %s", report)
	}
}

func TestValidateInvalidHash(t *testing.T) {
	input := map[string]string{
		"source": "https://example.com/invalid.txt",
		"sha256": "1234",
	}
	sm := NewSourceMetadata(input)
	if err := sm.Validate(); err == nil {
		t.Fatalf("Expected validation error for short SHA-256")
	}
}
