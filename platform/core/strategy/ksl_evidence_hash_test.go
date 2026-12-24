package strategy

import (
	"strings"
	"testing"
)

var nightHash = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"

func TestKSLEvidenceHashOrderIndependence(t *testing.T) {
	evidence1 := map[string]interface{}{
		"id":      "state64",
		"version": 1,
		"hash":    nightHash,
		"extra":   "value",
	}
	evidence2 := map[string]interface{}{
		"hash":    nightHash,
		"id":      "state64",
		"extra":   "value",
		"version": 1,
	}
	h1, err1 := KSLEvidenceHash(evidence1)
	h2, err2 := KSLEvidenceHash(evidence2)
	if err1 != nil || err2 != nil {
		t.Fatalf("hash errors: %v, %v", err1, err2)
	}
	if h1 != h2 {
		t.Fatalf("hash differs for same data: %s vs %s", h1, h2)
	}
}

func TestKSLEvidenceHashMissingRequired(t *testing.T) {
	evidence := map[string]interface{}{
		"id": "state64",
	}
	if _, err := KSLEvidenceHash(evidence); err == nil {
		t.Fatalf("expected error for missing required fields")
	}
}

func TestKSLEvidenceHashContentChange(t *testing.T) {
	evidence1 := map[string]interface{}{
		"id":      "state64",
		"version": 1,
		"hash":    nightHash,
	}
	evidence2 := map[string]interface{}{
		"id":      "state64",
		"version": 2,
		"hash":    nightHash,
	}
	h1, _ := KSLEvidenceHash(evidence1)
	h2, _ := KSLEvidenceHash(evidence2)
	if h1 == h2 {
		t.Fatalf("hash should differ when version changes")
	}
}

func TestKSLEvidenceHashNestedOrder(t *testing.T) {
	nested1 := map[string]interface{}{"b": 2, "a": 1}
	nested2 := map[string]interface{}{"a": 1, "b": 2}
	evidence1 := map[string]interface{}{
		"id":      "state64",
		"version": 1,
		"hash":    nightHash,
		"nested":  nested1,
	}
	evidence2 := map[string]interface{}{
		"id":      "state64",
		"version": 1,
		"hash":    nightHash,
		"nested":  nested2,
	}
	h1, _ := KSLEvidenceHash(evidence1)
	h2, _ := KSLEvidenceHash(evidence2)
	if h1 != h2 {
		t.Fatalf("hash differs for same nested order, got %s and %s", h1, h2)
	}
}

func TestKSLEvidenceHashSliceOrder(t *testing.T) {
	evidence1 := map[string]interface{}{
		"id":      "state64",
		"version": 1,
		"hash":    nightHash,
		"items":   []interface{}{1, 2, 3},
	}
	evidence2 := map[string]interface{}{
		"id":      "state64",
		"version": 1,
		"hash":    nightHash,
		"items":   []interface{}{3, 2, 1},
	}
	h1, _ := KSLEvidenceHash(evidence1)
	h2, _ := KSLEvidenceHash(evidence2)
	if h1 == h2 {
		t.Fatalf("hash should differ when slice order changes")
	}
}

func TestKSLEvidenceHashUnsupportedValue(t *testing.T) {
	evidence := map[string]interface{}{
		"id":      "state64",
		"version": 1,
		"hash":    nightHash,
		"ch":      make(chan int),
	}
	if _, err := KSLEvidenceHash(evidence); err == nil {
		t.Fatalf("expected error for unsupported type")
	}
}

func TestKSLEvidenceHashNilInput(t *testing.T) {
	if _, err := KSLEvidenceHash(nil); err == nil {
		t.Fatalf("expected error for nil input")
	}
}

// New tests for invalid identity and hash
func TestKSLEvidenceHashInvalidIDEmpty(t *testing.T) {
	evidence := map[string]interface{}{
		"id":      "",
		"version": 1,
		"hash":    nightHash,
	}
	if _, err := KSLEvidenceHash(evidence); err == nil {
		t.Fatalf("expected error for empty id")
	}
}

func TestKSLEvidenceHashInvalidIDWhitespace(t *testing.T) {
	evidence := map[string]interface{}{
		"id":      "   ",
		"version": 1,
		"hash":    nightHash,
	}
	if _, err := KSLEvidenceHash(evidence); err == nil {
		t.Fatalf("expected error for whitespace-only id")
	}
}

func TestKSLEvidenceHashInvalidHashNonHex(t *testing.T) {
	nonHex := strings.Repeat("g", 64)
	evidence := map[string]interface{}{
		"id":      "state64",
		"version": 1,
		"hash":    nonHex,
	}
	if _, err := KSLEvidenceHash(evidence); err == nil {
		t.Fatalf("expected error for non-hex hash")
	}
}
