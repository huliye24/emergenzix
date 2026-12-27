package strategy

import "testing"

func TestKILFE24KILFEContextValid(t *testing.T) {
	ctx, err := KILFE24NewKILFEContext([]string{"idA", "idB"}, []string{"rr1"}, []string{"neg1"}, "full", "v1", 10, 200)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expectedJSON := "{\"factor_pool_ids\":[\"idA\",\"idB\"],\"known_coverage\":\"full\",\"grammar_version\":\"v1\",\"max_record_size\":10,\"max_utf8_bytes\":200,\"negative_results\":[\"neg1\"],\"residual_regimes\":[\"rr1\"]}"
	if got := ctx.JSON(); got != expectedJSON {
		t.Fatalf("JSON mismatch\nexpected: %s\nactual: %s", expectedJSON, got)
	}
	if _, err := KILFE24NewKILFEContext([]string{""}, nil, nil, "full", "v1", 10, 200); err == nil {
		t.Fatalf("expected error for empty factor pool ID")
	}
	if _, err := KILFE24NewKILFEContext([]string{"idA", "idA"}, nil, nil, "full", "v1", 10, 200); err == nil {
		t.Fatalf("expected error for duplicate factor pool ID")
	}
	if _, err := KILFE24NewKILFEContext([]string{"idA"}, nil, nil, "", "v1", 10, 200); err == nil {
		t.Fatalf("expected error for missing coverage")
	}
	if _, err := KILFE24NewKILFEContext([]string{"idA"}, nil, nil, "full", "", 10, 200); err == nil {
		t.Fatalf("expected error for missing grammar version")
	}
	if _, err := KILFE24NewKILFEContext([]string{"id secret"}, nil, nil, "full", "v1", 10, 200); err == nil {
		t.Fatalf("expected error for secret in factor pool ID")
	}
	// Test deterministic ordering regardless of input order
	ctx1, _ := KILFE24NewKILFEContext([]string{"b", "a"}, []string{"rr2", "rr1"}, []string{"neg2", "neg1"}, "cov", "v1", 5, 200)
	ctx2, _ := KILFE24NewKILFEContext([]string{"a", "b"}, []string{"rr1", "rr2"}, []string{"neg1", "neg2"}, "cov", "v1", 5, 200)
	if ctx1.JSON() != ctx2.JSON() {
		t.Fatalf("JSON not deterministic across order: %s vs %s", ctx1.JSON(), ctx2.JSON())
	}
}
