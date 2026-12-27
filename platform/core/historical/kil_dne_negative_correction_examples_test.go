package historical

import (
	"testing"
)

// TestKILDNEDN18Examples verifies the basic properties of the fixture set.
func TestKILDNEDN18Examples(t *testing.T) {
	if len(KILDNEDN18Examples) == 0 {
		t.Fatalf("KILDNEDN18Examples slice is empty")
	}

	seen := map[string]struct{}{}
	for _, ex := range KILDNEDN18Examples {
		if ex.ID == "" {
			t.Fatalf("example has empty ID: %+v", ex)
		}
		if ex.Error == "" || ex.Correction == "" || ex.Evidence == "" {
			t.Fatalf("example %s missing required fields: %+v", ex.ID, ex)
		}
		if ex.ErrorCategory == "" {
			t.Fatalf("example %s missing ErrorCategory: %+v", ex.ID, ex)
		}
		if !ex.Verified {
			t.Fatalf("example %s not verified: %+v", ex.ID, ex)
		}
		if _, exists := seen[ex.ID]; exists {
			t.Fatalf("duplicate example ID %s", ex.ID)
		}
		seen[ex.ID] = struct{}{}
	}
}
