package historical

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strconv"
	"strings"
)

const Unknown = "UNKNOWN"

// SourceMetadata represents metadata for a single external data file.
// Missing or empty fields are represented by Unknown.
// Size is zero if not provided or invalid.

type SourceMetadata struct {
	Source             string
	PublishTime        string
	CollectTime        string
	SHA256             string
	Size               int64
	TimeCoverage       string
	SchemaVersion      string
	UsageRights        string
	VerificationStatus string
}

// NewSourceMetadata builds a SourceMetadata from a map.
func NewSourceMetadata(input map[string]string) *SourceMetadata {
	sm := &SourceMetadata{}
	sm.Source = valOrUnknown(input, "source")
	sm.PublishTime = valOrUnknown(input, "publish")
	sm.CollectTime = valOrUnknown(input, "collect")
	sm.SHA256 = valOrUnknown(input, "sha256")
	sm.TimeCoverage = valOrUnknown(input, "time_coverage")
	sm.SchemaVersion = valOrUnknown(input, "schema_version")
	sm.UsageRights = valOrUnknown(input, "usage_rights")
	sm.VerificationStatus = valOrUnknown(input, "verif_status")

	if szStr, ok := input["size"]; ok {
		if sz, err := strconv.ParseInt(strings.TrimSpace(szStr), 10, 64); err == nil {
			sm.Size = sz
		}
	}
	return sm
}

func valOrUnknown(m map[string]string, key string) string {
	if v, ok := m[key]; ok && strings.TrimSpace(v) != "" {
		return strings.TrimSpace(v)
	}
	return Unknown
}

// Validate ensures basic integrity of the metadata.
func (sm *SourceMetadata) Validate() error {
	if sm.SHA256 != Unknown {
		if len(sm.SHA256) != 64 {
			return fmt.Errorf("invalid SHA-256 length: %s", sm.SHA256)
		}
		if _, err := hex.DecodeString(sm.SHA256); err != nil {
			return fmt.Errorf("SHA-256 is not hex: %s", sm.SHA256)
		}
	}
	return nil
}

// GenerateProvenanceReport creates a readable report of the provenance, including usage guidance.
func (sm *SourceMetadata) GenerateProvenanceReport() string {
	var sb strings.Builder
	sb.WriteString("--- Provenance Report ---\n")
	sb.WriteString(fmt.Sprintf("Source: %s\n", sm.Source))
	sb.WriteString(fmt.Sprintf("Publish Time: %s\n", sm.PublishTime))
	sb.WriteString(fmt.Sprintf("Collect Time: %s\n", sm.CollectTime))
	sb.WriteString(fmt.Sprintf("SHA-256: %s\n", sm.SHA256))
	sb.WriteString(fmt.Sprintf("Size: %d bytes\n", sm.Size))
	sb.WriteString(fmt.Sprintf("Time Coverage: %s\n", sm.TimeCoverage))
	sb.WriteString(fmt.Sprintf("Schema Version: %s\n", sm.SchemaVersion))
	sb.WriteString(fmt.Sprintf("Usage Rights: %s\n", sm.UsageRights))
	sb.WriteString(fmt.Sprintf("Verification Status: %s\n", sm.VerificationStatus))

	sb.WriteString("--- Usability Guidance ---\n")
	ru := strings.ToLower(sm.UsageRights)
	switch {
	case strings.Contains(ru, "commercial"):
		sb.WriteString("WARNING: Commercial use not allowed.\n")
	case strings.Contains(ru, "automation"):
		sb.WriteString("NOTE: Automated trading prohibited.\n")
	case strings.Contains(ru, "training"):
		sb.WriteString("NOTE: Training data usage permitted under research terms.\n")
	case strings.Contains(ru, "research"):
		sb.WriteString("INFO: Non-commercial research usage allowed.\n")
	default:
		sb.WriteString("INFO: Usage rights unknown; treat data with caution.\n")
	}

	sb.WriteString("--- End ---\n")
	return sb.String()
}

func ComputeSHA256(data []byte) string {
	h := sha256.Sum256(data)
	return hex.EncodeToString(h[:])
}
