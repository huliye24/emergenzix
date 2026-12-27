package historical

import (
	"strings"
	"testing"
)

func kraaoac315Contains(s, substr string) bool {
	return strings.Contains(s, substr)
}

func TestKRAAOAC315NewSourceMetadataComplete(t *testing.T) {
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
	sm := NewKRAAOAC315SourceMetadata(input)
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
	if !kraaoac315Contains(report, "Non-commercial research usage allowed") {
		t.Errorf("Report missing guidance: %s", report)
	}
}

func TestKRAAOAC315NewSourceMetadataPartial(t *testing.T) {
	input := map[string]string{
		"source": "https://example.com/alpha.txt",
	}
	sm := NewKRAAOAC315SourceMetadata(input)
	if sm.PublishTime != KRAAOAC315Unknown {
		t.Errorf("PublishTime: %s; expected KRAAOAC315Unknown", sm.PublishTime)
	}
	if sm.Size != 0 {
		t.Errorf("Size: %d; expected 0", sm.Size)
	}
	if sm.UsageRights != KRAAOAC315Unknown {
		t.Errorf("UsageRights: %s; expected KRAAOAC315Unknown", sm.UsageRights)
	}
	if err := sm.Validate(); err != nil {
		t.Fatalf("Validate error on partial: %v", err)
	}
	report := sm.GenerateProvenanceReport()
	if !kraaoac315Contains(report, "Usage rights unknown") {
		t.Errorf("Report missing unknown usage: %s", report)
	}
}

func TestKRAAOAC315ValidateInvalidHash(t *testing.T) {
	input := map[string]string{
		"source": "https://example.com/invalid.txt",
		"sha256": "1234",
	}
	sm := NewKRAAOAC315SourceMetadata(input)
	if err := sm.Validate(); err == nil {
		t.Fatalf("Expected validation error for short SHA-256")
	}
}
