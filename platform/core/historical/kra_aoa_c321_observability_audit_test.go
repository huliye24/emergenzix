package historical

import "testing"

func TestAuditCategories(t *testing.T) {
	// Create evidence: fill and order present.
	evidence := Evidence{Fill: true, Order: true}

	res := KRAAOAC321PerformAudit(evidence)

	if cat := res.Categories[LayerFill]; cat != OBSERVED {
		t.Errorf("expected fill OBSERVED, got %v", cat)
	}
	if cat := res.Categories[LayerOrder]; cat != DERIVED {
		t.Errorf("expected order DERIVED, got %v", cat)
	}
	// other layers should be UNKNOWN
	for _, l := range []Layer{LayerPosition, LayerWallet, LayerMarketContext, LayerUnfilled, LayerDecisionIntent} {
		if cat := res.Categories[l]; cat != UNKNOWN {
			t.Errorf("expected %s UNKNOWN, got %v", l, cat)
		}
	}

	// Count for fill should be 1
	if res.Count[LayerFill] != 1 {
		t.Errorf("expected fill count 1, got %d", res.Count[LayerFill])
	}

	// Coverage denominator should equal count for fill
	if res.CoverageDenominator[LayerFill] != res.Count[LayerFill] {
		t.Errorf("denominator mismatch for fill")
	}
}
