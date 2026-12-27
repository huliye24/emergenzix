package historical

import (
	"testing"
	"time"
)

func TestKILDNEDN14Examples(t *testing.T) {
	examples := KILDNEDN14Examples()
	if len(examples) != 2 {
		t.Fatalf("expected 2 examples, got %d", len(examples))
	}
	expectedCutoff := time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC)
	for i, ex := range examples {
		if ex.AssertionID == "" {
			t.Errorf("example %d has empty AssertionID", i)
		}
		if err := ex.Validate(); err != nil {
			t.Errorf("example %d failed validation: %v", i, err)
		}
		if ex.QueryCutoff != expectedCutoff {
			t.Errorf("example %d has unexpected cutoff %v", i, ex.QueryCutoff)
		}
	}
	// check that the second example is marked UNKNOWN
	if examples[1].AnswerSupport != "UNKNOWN" {
		t.Errorf("second example answer support should be UNKNOWN, got %s", examples[1].AnswerSupport)
	}
}
