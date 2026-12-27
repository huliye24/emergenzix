package historical

import "testing"

func TestKRAAOAC321AuditCategories(t *testing.T) {
	// Create evidence: fill and order present.
	evidence := KRAAOAC321Evidence{Fill: true, Order: true}

	res := KRAAOAC321PerformAudit(evidence)

	if cat := res.Categories[KRAAOAC321LayerFill]; cat != KRAAOAC321Observed {
		t.Errorf("expected fill KRAAOAC321Observed, got %v", cat)
	}
	if cat := res.Categories[KRAAOAC321LayerOrder]; cat != DERIVED {
		t.Errorf("expected order DERIVED, got %v", cat)
	}
	// other layers should be UNKNOWN
	for _, l := range []KRAAOAC321Layer{KRAAOAC321LayerPosition, KRAAOAC321LayerWallet, KRAAOAC321LayerMarketContext, KRAAOAC321LayerUnfilled, KRAAOAC321LayerDecisionIntent} {
		if cat := res.Categories[l]; cat != UNKNOWN {
			t.Errorf("expected %s UNKNOWN, got %v", l, cat)
		}
	}

	// Count for fill should be 1
	if res.Count[KRAAOAC321LayerFill] != 1 {
		t.Errorf("expected fill count 1, got %d", res.Count[KRAAOAC321LayerFill])
	}

	// Coverage denominator should equal count for fill
	if res.CoverageDenominator[KRAAOAC321LayerFill] != res.Count[KRAAOAC321LayerFill] {
		t.Errorf("denominator mismatch for fill")
	}
}
